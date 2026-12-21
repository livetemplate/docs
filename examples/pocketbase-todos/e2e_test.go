package main_test

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/chromedp/cdproto/emulation"
	"github.com/chromedp/cdproto/network"
	"github.com/chromedp/cdproto/runtime"
	"github.com/chromedp/chromedp"
	e2etest "github.com/livetemplate/lvt/testing"
)

const (
	admin    = "admin@example.com"
	adminPw  = "admin-password"
	hintText = "does not implement http.Hijacker"
)

// appBinary is the example, built once so each test starts in under a second.
var appBinary string

func TestMain(m *testing.M) {
	dir, err := os.MkdirTemp("", "pocketbase-todos-bin-*")
	if err != nil {
		panic(err)
	}
	appBinary = filepath.Join(dir, "app")
	build := exec.Command("go", "build", "-o", appBinary, ".")
	build.Env = append(os.Environ(), "GOWORK=off")
	if out, err := build.CombinedOutput(); err != nil {
		fmt.Fprintf(os.Stderr, "build example: %v\n%s", err, out)
		os.Exit(1)
	}
	e2etest.CleanupChromeContainers()
	code := m.Run()
	e2etest.CleanupChromeContainers()
	os.RemoveAll(dir)
	os.Exit(code)
}

type server struct {
	port int
	log  *e2etest.SafeBuffer
}

func (s *server) url(path string) string {
	return fmt.Sprintf("http://localhost:%d%s", s.port, path)
}

// startServer runs the built app as a user would: a superuser made with
// `superuser upsert`, then `serve`, against a fresh data dir.
func startServer(t *testing.T) *server {
	t.Helper()
	data := t.TempDir()
	if out, err := exec.Command(appBinary, "superuser", "upsert", admin, adminPw, "--dir="+data).CombinedOutput(); err != nil {
		t.Fatalf("superuser upsert: %v\n%s", err, out)
	}
	port, err := e2etest.GetFreePort()
	if err != nil {
		t.Fatal(err)
	}
	s := &server{port: port, log: e2etest.NewSafeBuffer()}
	cmd := exec.Command(appBinary, "serve", fmt.Sprintf("--http=0.0.0.0:%d", port), "--dir="+data)
	cmd.Env = append(os.Environ(), "LVT_DEV_MODE=true")
	// A built binary in a temp dir looks like `go run` to PocketBase, which
	// then writes a migration for each collection change into its working
	// dir. A test's changes stay out of the example's pb_migrations/.
	cmd.Dir = t.TempDir()
	cmd.Stdout, cmd.Stderr = s.log, s.log
	cmd.WaitDelay = 2 * time.Second
	if err := cmd.Start(); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		_ = cmd.Process.Kill()
		_ = cmd.Wait()
		if t.Failed() {
			t.Logf("--- server log ---\n%s\n--- end server log ---", s.log.String())
		}
	})
	client := &http.Client{Timeout: time.Second}
	for deadline := time.Now().Add(30 * time.Second); time.Now().Before(deadline); time.Sleep(250 * time.Millisecond) {
		if resp, err := client.Get(s.url("/signin")); err == nil {
			resp.Body.Close()
			if resp.StatusCode == http.StatusOK {
				return s
			}
		}
	}
	t.Fatalf("server did not start on port %d", port)
	return nil
}

// browser is one isolated browser profile (its own cookies), with console
// output and WebSocket frames recorded.
type browser struct {
	t      *testing.T
	ctx    context.Context
	mu     sync.Mutex
	recv   []string
	events []string
}

func startChrome(t *testing.T) context.Context {
	t.Helper()
	debugPort, err := e2etest.GetFreePort()
	if err != nil {
		t.Fatal(err)
	}
	_ = e2etest.StartDockerChrome(t, debugPort)
	t.Cleanup(func() { e2etest.StopDockerChrome(t, debugPort) })
	alloc, cancel := chromedp.NewRemoteAllocator(context.Background(), fmt.Sprintf("http://localhost:%d", debugPort))
	t.Cleanup(cancel)
	return alloc
}

func newBrowser(t *testing.T, alloc context.Context) *browser {
	t.Helper()
	ctx, cancel := chromedp.NewContext(alloc, chromedp.WithNewBrowserContext())
	t.Cleanup(cancel)
	ctx, cancelT := context.WithTimeout(ctx, 90*time.Second)
	t.Cleanup(cancelT)
	b := &browser{t: t, ctx: ctx}
	chromedp.ListenTarget(ctx, func(ev interface{}) {
		b.mu.Lock()
		defer b.mu.Unlock()
		switch e := ev.(type) {
		case *runtime.EventConsoleAPICalled:
			var parts []string
			for _, a := range e.Args {
				parts = append(parts, string(a.Value))
			}
			b.events = append(b.events, fmt.Sprintf("[console.%s] %s", e.Type, strings.Join(parts, " ")))
		case *network.EventWebSocketFrameReceived:
			b.recv = append(b.recv, e.Response.PayloadData)
			b.events = append(b.events, "[ws recv] "+e.Response.PayloadData)
		case *network.EventWebSocketFrameSent:
			b.events = append(b.events, "[ws sent] "+e.Response.PayloadData)
		}
	})
	if err := chromedp.Run(ctx, network.Enable()); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		if t.Failed() {
			b.mu.Lock()
			t.Logf("--- browser events ---\n%s\n--- end browser events ---", strings.Join(b.events, "\n"))
			b.mu.Unlock()
		}
	})
	return b
}

// assertNoFrame fails if any WebSocket frame the browser received contains needle.
func (b *browser) assertNoFrame(needle string) {
	b.t.Helper()
	b.mu.Lock()
	defer b.mu.Unlock()
	for _, f := range b.recv {
		if strings.Contains(f, needle) {
			b.t.Errorf("a frame carries %q: %s", needle, f)
		}
	}
}

func (b *browser) frames() int {
	b.mu.Lock()
	defer b.mu.Unlock()
	return len(b.recv)
}

func chromeURL(s *server, path string) string {
	return strings.TrimSuffix(e2etest.GetChromeTestURL(s.port), "/") + path
}

func waitReady() chromedp.Action {
	return e2etest.WaitForWebSocketReady(15 * time.Second)
}

// signUp creates an account on the built-in /signup page; it signs the browser in.
func signUp(s *server, email string) chromedp.Tasks {
	return chromedp.Tasks{
		chromedp.Navigate(chromeURL(s, "/signup")),
		waitReady(),
		chromedp.SendKeys(`input[name="email"]`, email, chromedp.ByQuery),
		chromedp.SendKeys(`input[name="password"]`, "password-123", chromedp.ByQuery),
		chromedp.SendKeys(`input[name="passwordConfirm"]`, "password-123", chromedp.ByQuery),
		chromedp.Click(`button[name="sign-up"]`, chromedp.ByQuery),
		chromedp.WaitVisible(`[data-testid="auth-email"]`, chromedp.ByQuery),
	}
}

// openTasks opens /tasks and waits for the live connection.
func openTasks(s *server) chromedp.Tasks {
	return chromedp.Tasks{
		chromedp.Navigate(chromeURL(s, "/tasks")),
		chromedp.WaitVisible(`#tasks`, chromedp.ByQuery),
		waitReady(),
	}
}

// addTask fills the add form of the generated page and waits for the row.
func addTask(title string) chromedp.Tasks {
	return chromedp.Tasks{
		chromedp.SendKeys(`#add input[name="title"]`, title, chromedp.ByQuery),
		chromedp.Click(`#add button[name="create"]`, chromedp.ByQuery),
		chromedp.WaitVisible(fmt.Sprintf(`#tasks input[value=%q]`, title), chromedp.ByQuery),
	}
}

func bodyHTML(t *testing.T, ctx context.Context) string {
	t.Helper()
	var html string
	if err := chromedp.Run(ctx, chromedp.OuterHTML(`body`, &html, chromedp.ByQuery)); err != nil {
		t.Fatal(err)
	}
	return html
}

// api calls PocketBase's REST API, as the dashboard does, and returns the
// status and the decoded body.
func (s *server) api(t *testing.T, method, path, token string, body any) (int, map[string]any) {
	t.Helper()
	var r io.Reader
	if body != nil {
		data, _ := json.Marshal(body)
		r = bytes.NewReader(data)
	}
	req, err := http.NewRequest(method, s.url(path), r)
	if err != nil {
		t.Fatal(err)
	}
	req.Header.Set("Content-Type", "application/json")
	if token != "" {
		req.Header.Set("Authorization", token)
	}
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		t.Fatal(err)
	}
	defer resp.Body.Close()
	var out map[string]any
	_ = json.NewDecoder(resp.Body).Decode(&out)
	return resp.StatusCode, out
}

func (s *server) token(t *testing.T, collection, email, password string) (token, id string) {
	t.Helper()
	code, res := s.api(t, http.MethodPost, "/api/collections/"+collection+"/auth-with-password", "",
		map[string]any{"identity": email, "password": password})
	if code != http.StatusOK {
		t.Fatalf("sign in %s: %d %v", email, code, res)
	}
	return res["token"].(string), res["record"].(map[string]any)["id"].(string)
}

// tasks lists the tasks that match filter, as a superuser.
func (s *server) tasks(t *testing.T, filter string) []any {
	t.Helper()
	tok, _ := s.token(t, "_superusers", admin, adminPw)
	code, res := s.api(t, http.MethodGet, "/api/collections/tasks/records?filter="+url.QueryEscape(filter), tok, nil)
	if code != http.StatusOK {
		t.Fatalf("list tasks: %d %v", code, res)
	}
	items, _ := res["items"].([]any)
	return items
}

// refused reports whether a REST write came back as a client error.
func refused(code int) bool { return code >= 400 && code < 500 }

// TestTasks_SignUpAndAdd: a new user signs up on the built-in page and adds a
// task on the generated page. The WebSocket upgrade works through
// PocketBase's router, and the server logs no lvtpb warning (S1, S3, S4).
func TestTasks_SignUpAndAdd(t *testing.T) {
	s := startServer(t)
	b := newBrowser(t, startChrome(t))
	if err := chromedp.Run(b.ctx, signUp(s, "ann@example.com"), openTasks(s), addTask("buy milk")); err != nil {
		t.Fatalf("%v\n%s", err, bodyHTML(t, b.ctx))
	}
	if b.frames() == 0 {
		t.Error("no WebSocket frame arrived")
	}
	if got := s.tasks(t, "title = 'buy milk'"); len(got) != 1 {
		t.Errorf("tasks saved: %v", got)
	}
	log := s.log.String()
	for _, bad := range []string{"lvtpb:", hintText} {
		if strings.Contains(log, bad) {
			t.Errorf("the server log has %q:\n%s", bad, log)
		}
	}
}

// TestTasks_EachUserSeesOnlyTheirOwn: the list rule scopes each live page to
// its user, on load and in every WebSocket frame (S5).
func TestTasks_EachUserSeesOnlyTheirOwn(t *testing.T) {
	s := startServer(t)
	alloc := startChrome(t)
	ann, ben := newBrowser(t, alloc), newBrowser(t, alloc)
	if err := chromedp.Run(ann.ctx, signUp(s, "ann@example.com"), openTasks(s), addTask("ann-task")); err != nil {
		t.Fatal(err)
	}
	if err := chromedp.Run(ben.ctx, signUp(s, "ben@example.com"), openTasks(s), addTask("ben-task")); err != nil {
		t.Fatal(err)
	}
	if err := chromedp.Run(ann.ctx, addTask("ann-later")); err != nil {
		t.Fatal(err)
	}
	if html := bodyHTML(t, ann.ctx); strings.Contains(html, "ben-task") {
		t.Errorf("ann's page shows ben's task:\n%s", html)
	}
	if html := bodyHTML(t, ben.ctx); strings.Contains(html, "ann-") {
		t.Errorf("ben's page shows ann's tasks:\n%s", html)
	}
	ben.assertNoFrame("ann-")
}

// TestTasks_DashboardEditPushes: a change through PocketBase's REST API as a
// superuser, which is what the dashboard calls, reaches the open page (S6).
func TestTasks_DashboardEditPushes(t *testing.T) {
	s := startServer(t)
	b := newBrowser(t, startChrome(t))
	if err := chromedp.Run(b.ctx, signUp(s, "ann@example.com"), openTasks(s), addTask("draft")); err != nil {
		t.Fatal(err)
	}
	id := s.tasks(t, "title = 'draft'")[0].(map[string]any)["id"].(string)
	tok, _ := s.token(t, "_superusers", admin, adminPw)
	if code, res := s.api(t, http.MethodPatch, "/api/collections/tasks/records/"+id, tok, map[string]any{"title": "edited in the dashboard"}); code != http.StatusOK {
		t.Fatalf("PATCH: %d %v", code, res)
	}
	if err := chromedp.Run(b.ctx,
		chromedp.WaitVisible(`#tasks input[value="edited in the dashboard"]`, chromedp.ByQuery),
	); err != nil {
		t.Fatalf("%v\n%s", err, bodyHTML(t, b.ctx))
	}
}

// TestTasks_RulesRefuseWrites: the write rules apply to every writer. An
// owner cannot give a task away, and another user cannot change it (S7).
func TestTasks_RulesRefuseWrites(t *testing.T) {
	s := startServer(t)
	b := newBrowser(t, startChrome(t))
	if err := chromedp.Run(b.ctx, signUp(s, "ann@example.com"), openTasks(s), addTask("mine")); err != nil {
		t.Fatal(err)
	}
	if code, res := s.api(t, http.MethodPost, "/api/collections/users/records", "",
		map[string]any{"email": "ben@example.com", "password": "password-123", "passwordConfirm": "password-123"}); code != http.StatusOK {
		t.Fatalf("create ben: %d %v", code, res)
	}
	annTok, _ := s.token(t, "users", "ann@example.com", "password-123")
	benTok, benID := s.token(t, "users", "ben@example.com", "password-123")
	id := s.tasks(t, "title = 'mine'")[0].(map[string]any)["id"].(string)
	path := "/api/collections/tasks/records/" + id

	if code, _ := s.api(t, http.MethodPatch, path, annTok, map[string]any{"owner": benID}); !refused(code) {
		t.Errorf("ann gave her task away: status %d", code)
	}
	if code, _ := s.api(t, http.MethodPatch, path, benTok, map[string]any{"title": "ben was here"}); !refused(code) {
		t.Errorf("ben changed ann's task: status %d", code)
	}
	if code, _ := s.api(t, http.MethodDelete, path, benTok, nil); !refused(code) {
		t.Errorf("ben deleted ann's task: status %d", code)
	}
	if got := s.tasks(t, "title = 'mine'"); len(got) != 1 || got[0].(map[string]any)["owner"] == benID {
		t.Errorf("ann's task after the refused writes: %v", got)
	}
}

// TestTasks_FieldErrorWithJavaScriptOff: with scripts disabled, the form
// posts to its page, and PocketBase's field error shows beside the field.
func TestTasks_FieldErrorWithJavaScriptOff(t *testing.T) {
	s := startServer(t)
	b := newBrowser(t, startChrome(t))
	if err := chromedp.Run(b.ctx, signUp(s, "ann@example.com")); err != nil {
		t.Fatal(err)
	}
	if err := chromedp.Run(b.ctx,
		emulation.SetScriptExecutionDisabled(true),
		chromedp.Navigate(chromeURL(s, "/tasks")),
		chromedp.WaitVisible(`#add`, chromedp.ByQuery),
		// The generated input is required; remove that so the browser posts the blank title.
		chromedp.Evaluate(`document.querySelector('#add input[name="title"]').removeAttribute('required')`, nil),
		chromedp.Click(`#add button[name="create"]`, chromedp.ByQuery),
		e2etest.WaitForText(`#add`, "Cannot be blank.", 10*time.Second),
	); err != nil {
		t.Fatalf("%v\n%s", err, bodyHTML(t, b.ctx))
	}
	if got := s.tasks(t, "title = ''"); len(got) != 0 {
		t.Errorf("a blank task was saved: %v", got)
	}
}

// TestTasks_ClearDone: ticking a box saves it, and the Go action deletes the
// user's done tasks only, under the delete rule.
func TestTasks_ClearDone(t *testing.T) {
	s := startServer(t)
	b := newBrowser(t, startChrome(t))
	if err := chromedp.Run(b.ctx, signUp(s, "ann@example.com"), openTasks(s), addTask("done one"), addTask("still open")); err != nil {
		t.Fatal(err)
	}
	if err := chromedp.Run(b.ctx,
		chromedp.Click(`//li[.//input[@value="done one"]]//input[@type="checkbox"]`, chromedp.BySearch),
	); err != nil {
		t.Fatal(err)
	}
	for deadline := time.Now().Add(10 * time.Second); len(s.tasks(t, "done = true")) != 1; time.Sleep(200 * time.Millisecond) {
		if time.Now().After(deadline) {
			t.Fatalf("the ticked box was not saved\n%s", bodyHTML(t, b.ctx))
		}
	}
	if err := chromedp.Run(b.ctx,
		chromedp.Click(`button[name="clear-done"]`, chromedp.ByQuery),
		e2etest.WaitForText(`body`, "Cleared 1 tasks", 10*time.Second),
	); err != nil {
		t.Fatalf("%v\n%s", err, bodyHTML(t, b.ctx))
	}
	if html := bodyHTML(t, b.ctx); strings.Contains(html, `value="done one"`) || !strings.Contains(html, `value="still open"`) {
		t.Errorf("after Clear done:\n%s", html)
	}
}

// TestTasks_BoardShowsOwner: the board's named query expands each task's
// owner, so a row shows its owner's name, and a rename reaches the open
// page.
func TestTasks_BoardShowsOwner(t *testing.T) {
	s := startServer(t)
	b := newBrowser(t, startChrome(t))
	if err := chromedp.Run(b.ctx, signUp(s, "ann@example.com"), openTasks(s), addTask("water plants")); err != nil {
		t.Fatal(err)
	}
	tok, _ := s.token(t, "_superusers", admin, adminPw)
	owner := s.tasks(t, "title = 'water plants'")[0].(map[string]any)["owner"].(string)
	rename := func(name string) {
		t.Helper()
		if code, res := s.api(t, http.MethodPatch, "/api/collections/users/records/"+owner, tok, map[string]any{"name": name}); code != http.StatusOK {
			t.Fatalf("PATCH user: %d %v", code, res)
		}
	}
	rename("Ann Lee")
	if err := chromedp.Run(b.ctx,
		chromedp.Navigate(chromeURL(s, "/board")),
		waitReady(),
		e2etest.WaitForText(`#board`, "water plants · Ann Lee", 10*time.Second),
	); err != nil {
		t.Fatalf("%v\n%s", err, bodyHTML(t, b.ctx))
	}
	rename("Ann Park")
	if err := chromedp.Run(b.ctx, e2etest.WaitForText(`#board`, "water plants · Ann Park", 10*time.Second)); err != nil {
		t.Fatalf("%v\n%s", err, bodyHTML(t, b.ctx))
	}
}

// TestTasks_BoardShowsMore: the board shows 10 of 12 tasks, and "Show
// more" shows the other 2 and removes the button.
func TestTasks_BoardShowsMore(t *testing.T) {
	s := startServer(t)
	b := newBrowser(t, startChrome(t))
	if err := chromedp.Run(b.ctx, signUp(s, "ann@example.com")); err != nil {
		t.Fatal(err)
	}
	tok, id := s.token(t, "users", "ann@example.com", "password-123")
	for i := 1; i <= 12; i++ {
		if code, res := s.api(t, http.MethodPost, "/api/collections/tasks/records", tok,
			map[string]any{"title": fmt.Sprintf("task %02d", i), "owner": id}); code != http.StatusOK {
			t.Fatalf("create: %d %v", code, res)
		}
	}
	count := func(n int) chromedp.Action {
		return chromedp.Poll(fmt.Sprintf(`document.querySelectorAll("#board li").length === %d`, n), nil, chromedp.WithPollingTimeout(10*time.Second))
	}
	if err := chromedp.Run(b.ctx,
		chromedp.Navigate(chromeURL(s, "/board")),
		waitReady(),
		count(10),
		chromedp.Click(`button[name="show-more"]`, chromedp.ByQuery),
		count(12),
		chromedp.Poll(`!document.querySelector('button[name="show-more"]')`, nil, chromedp.WithPollingTimeout(10*time.Second)),
	); err != nil {
		t.Fatalf("%v\n%s", err, bodyHTML(t, b.ctx))
	}
}

// TestTasks_BoardShowsMoreWithJavaScriptOff: with JavaScript off, "Show
// more" is a plain form post, and the page it lands on shows all 12 tasks,
// as does a reload.
func TestTasks_BoardShowsMoreWithJavaScriptOff(t *testing.T) {
	s := startServer(t)
	b := newBrowser(t, startChrome(t))
	if err := chromedp.Run(b.ctx, signUp(s, "ann@example.com")); err != nil {
		t.Fatal(err)
	}
	tok, id := s.token(t, "users", "ann@example.com", "password-123")
	for i := 1; i <= 12; i++ {
		if code, res := s.api(t, http.MethodPost, "/api/collections/tasks/records", tok,
			map[string]any{"title": fmt.Sprintf("task %02d", i), "owner": id}); code != http.StatusOK {
			t.Fatalf("create: %d %v", code, res)
		}
	}
	count := func(n int) chromedp.Action {
		return chromedp.Poll(fmt.Sprintf(`document.querySelectorAll("#board li").length === %d`, n), nil, chromedp.WithPollingTimeout(10*time.Second))
	}
	if err := chromedp.Run(b.ctx,
		emulation.SetScriptExecutionDisabled(true),
		chromedp.Navigate(chromeURL(s, "/board")),
		count(10),
		// The post navigates, so wait for the row rather than poll mid-load.
		chromedp.Click(`button[name="show-more"]`, chromedp.ByQuery),
		chromedp.WaitVisible(`#board li:nth-child(12)`, chromedp.ByQuery),
		count(12),
		// A fresh load, as a reload: Navigate waits for it, so the count
		// never runs on the old page or mid-navigation.
		chromedp.Navigate(chromeURL(s, "/board")),
		count(12),
	); err != nil {
		t.Fatalf("%v\n%s", err, bodyHTML(t, b.ctx))
	}
}
