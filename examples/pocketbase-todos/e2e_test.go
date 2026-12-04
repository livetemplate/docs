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

	"github.com/chromedp/cdproto/network"
	"github.com/chromedp/cdproto/runtime"
	"github.com/chromedp/chromedp"
	e2etest "github.com/livetemplate/lvt/testing"
)

const (
	alice    = "alice@example.com"
	alicePw  = "alice-password"
	bob      = "bob@example.com"
	bobPw    = "bob-password1"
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

// startServer runs the example against a fresh data dir.
func startServer(t *testing.T, env ...string) *server {
	t.Helper()
	port, err := e2etest.GetFreePort()
	if err != nil {
		t.Fatal(err)
	}
	s := &server{port: port, log: e2etest.NewSafeBuffer()}

	cmd := exec.Command(appBinary)
	cmd.Env = append(os.Environ(),
		fmt.Sprintf("PORT=%d", port),
		"PB_DATA="+t.TempDir(),
		"LVT_DEV_MODE=true",
		"SEED_USERS="+alice+":"+alicePw+","+bob+":"+bobPw,
		"SEED_SUPERUSER="+admin+":"+adminPw,
	)
	cmd.Env = append(cmd.Env, env...)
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
	deadline := time.Now().Add(30 * time.Second)
	for time.Now().Before(deadline) {
		if resp, err := client.Get(s.url("/")); err == nil {
			resp.Body.Close()
			if resp.StatusCode == http.StatusOK {
				return s
			}
		}
		time.Sleep(250 * time.Millisecond)
	}
	t.Fatalf("server did not start on port %d", port)
	return nil
}

// browser is one isolated browser profile (its own cookies), with console
// output and WebSocket frames recorded for every tab opened from it.
type browser struct {
	t      *testing.T
	ctx    context.Context
	mu     sync.Mutex
	recv   map[string]int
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
	b := &browser{t: t, ctx: ctx, recv: map[string]int{}}
	b.listen(ctx, "tab1")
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

// newTab opens a second tab in the same profile, so it shares cookies.
func (b *browser) newTab(name string) context.Context {
	ctx, cancel := chromedp.NewContext(b.ctx)
	b.t.Cleanup(cancel)
	b.listen(ctx, name)
	if err := chromedp.Run(ctx, network.Enable()); err != nil {
		b.t.Fatal(err)
	}
	return ctx
}

func (b *browser) listen(ctx context.Context, tab string) {
	chromedp.ListenTarget(ctx, func(ev interface{}) {
		b.mu.Lock()
		defer b.mu.Unlock()
		switch e := ev.(type) {
		case *runtime.EventConsoleAPICalled:
			var parts []string
			for _, a := range e.Args {
				parts = append(parts, string(a.Value))
			}
			b.events = append(b.events, fmt.Sprintf("[%s console.%s] %s", tab, e.Type, strings.Join(parts, " ")))
		case *network.EventWebSocketFrameReceived:
			b.recv[tab]++
			b.events = append(b.events, fmt.Sprintf("[%s ws recv] %s", tab, e.Response.PayloadData))
		case *network.EventWebSocketFrameSent:
			b.events = append(b.events, fmt.Sprintf("[%s ws sent] %s", tab, e.Response.PayloadData))
		}
	})
}

func (b *browser) framesReceived(tab string) int {
	b.mu.Lock()
	defer b.mu.Unlock()
	return b.recv[tab]
}

func waitReady() chromedp.Action {
	return e2etest.WaitForWebSocketReady(15 * time.Second)
}

func login(ctx context.Context, s *server, email, password string) error {
	return chromedp.Run(ctx,
		chromedp.Navigate(chromeURL(s, "/")),
		chromedp.WaitVisible(`#login-email`, chromedp.ByQuery),
		waitReady(),
		chromedp.SendKeys(`#login-email`, email, chromedp.ByQuery),
		chromedp.SendKeys(`#password`, password, chromedp.ByQuery),
		chromedp.Click(`button[name="login"]`, chromedp.ByQuery),
		chromedp.WaitVisible(`#email`, chromedp.ByQuery),
		waitReady(),
	)
}

func addTodo(ctx context.Context, title string) error {
	return chromedp.Run(ctx,
		chromedp.SendKeys(`#title`, title, chromedp.ByQuery),
		chromedp.Click(`form[name="add"] button[type="submit"]`, chromedp.ByQuery),
		e2etest.WaitForText(`#todos`, title, 10*time.Second),
	)
}

func chromeURL(s *server, path string) string {
	return strings.TrimSuffix(e2etest.GetChromeTestURL(s.port), "/") + path
}

func bodyHTML(t *testing.T, ctx context.Context) string {
	t.Helper()
	var html string
	if err := chromedp.Run(ctx, chromedp.OuterHTML(`body`, &html, chromedp.ByQuery)); err != nil {
		t.Fatal(err)
	}
	return html
}

// TestPocketBase_WSUpgradeThroughRouter checks that livetemplate's WebSocket
// upgrade works through PocketBase's router and default middlewares, with
// and without PocketBase's gzip middleware on the route (A1).
func TestPocketBase_WSUpgradeThroughRouter(t *testing.T) {
	if testing.Short() {
		t.Skip("e2e")
	}
	alloc := startChrome(t)
	for _, gzip := range []string{"false", "true"} {
		t.Run("gzip="+gzip, func(t *testing.T) {
			s := startServer(t, "PB_GZIP="+gzip)
			b := newBrowser(t, alloc)
			if err := login(b.ctx, s, alice, alicePw); err != nil {
				t.Fatalf("login: %v", err)
			}
			if err := addTodo(b.ctx, "through the router"); err != nil {
				t.Fatalf("add over WebSocket: %v\n%s", err, bodyHTML(t, b.ctx))
			}
			if n := b.framesReceived("tab1"); n == 0 {
				t.Fatal("no WebSocket frames received")
			}
			log := s.log.String()
			for _, bad := range []string{hintText, "WebSocket upgrade failed"} {
				if strings.Contains(log, bad) {
					t.Errorf("server log contains %q", bad)
				}
			}
		})
	}
}

// TestPocketBase_CookieLogin checks that the pb_auth cookie identifies the
// user and that each user sees only their own todos.
func TestPocketBase_CookieLogin(t *testing.T) {
	if testing.Short() {
		t.Skip("e2e")
	}
	alloc := startChrome(t)
	s := startServer(t)

	a := newBrowser(t, alloc)
	if err := login(a.ctx, s, alice, alicePw); err != nil {
		t.Fatalf("alice login: %v", err)
	}
	if err := addTodo(a.ctx, "alice only"); err != nil {
		t.Fatalf("alice add: %v", err)
	}

	b := newBrowser(t, alloc)
	if err := login(b.ctx, s, bob, bobPw); err != nil {
		t.Fatalf("bob login: %v", err)
	}
	if html := bodyHTML(t, b.ctx); strings.Contains(html, "alice only") {
		t.Error("bob sees alice's todo")
	}

	var cookies []*network.Cookie
	if err := chromedp.Run(a.ctx, chromedp.ActionFunc(func(ctx context.Context) error {
		var err error
		cookies, err = network.GetCookies().Do(ctx)
		return err
	})); err != nil {
		t.Fatal(err)
	}
	found := false
	for _, c := range cookies {
		if c.Name == "pb_auth" {
			found = true
			if !c.HTTPOnly {
				t.Error("pb_auth cookie is not HttpOnly")
			}
		}
	}
	if !found {
		t.Error("pb_auth cookie not set")
	}

	if err := chromedp.Run(a.ctx,
		chromedp.Click(`button[name="logout"]`, chromedp.ByQuery),
		chromedp.WaitVisible(`#login-email`, chromedp.ByQuery),
	); err != nil {
		t.Fatalf("logout: %v", err)
	}
	if html := bodyHTML(t, a.ctx); strings.Contains(html, "alice only") {
		t.Error("signed-out page still shows alice's todo")
	}
}

// TestPocketBase_TokenExpiresWhileConnected records what happens when the
// PocketBase token expires while the WebSocket stays open: identity is
// checked on connect, so the open page keeps working; a reload signs out.
func TestPocketBase_TokenExpiresWhileConnected(t *testing.T) {
	if testing.Short() {
		t.Skip("e2e")
	}
	alloc := startChrome(t)
	s := startServer(t, "PB_TOKEN_DURATION=10")
	b := newBrowser(t, alloc)
	if err := login(b.ctx, s, alice, alicePw); err != nil {
		t.Fatalf("login: %v", err)
	}
	time.Sleep(12 * time.Second)

	if err := addTodo(b.ctx, "after expiry"); err != nil {
		t.Fatalf("open page stopped working after token expiry: %v", err)
	}
	if err := chromedp.Run(b.ctx,
		chromedp.Reload(),
		chromedp.WaitVisible(`#login-email`, chromedp.ByQuery),
	); err != nil {
		t.Fatalf("reload with an expired token should show sign-in: %v", err)
	}
}

// TestPocketBase_AdminEditPushesUpdate changes a record through PocketBase's
// REST API as a superuser, which is what the admin dashboard calls, and
// checks the open page updates without a reload (A3).
func TestPocketBase_AdminEditPushesUpdate(t *testing.T) {
	if testing.Short() {
		t.Skip("e2e")
	}
	alloc := startChrome(t)
	s := startServer(t)
	b := newBrowser(t, alloc)
	if err := login(b.ctx, s, alice, alicePw); err != nil {
		t.Fatalf("login: %v", err)
	}
	if err := addTodo(b.ctx, "from the browser"); err != nil {
		t.Fatalf("add: %v", err)
	}

	token := superuserToken(t, s)
	var list struct {
		Items []struct {
			ID string `json:"id"`
		} `json:"items"`
	}
	filter := url.QueryEscape(`title="from the browser"`)
	apiJSON(t, http.MethodGet, s.url("/api/collections/todos/records?filter="+filter), token, nil, &list)
	if len(list.Items) != 1 {
		t.Fatalf("want 1 record, got %d", len(list.Items))
	}
	apiJSON(t, http.MethodPatch, s.url("/api/collections/todos/records/"+list.Items[0].ID), token,
		map[string]any{"title": "edited by admin"}, nil)

	if err := chromedp.Run(b.ctx, e2etest.WaitForText(`#todos`, "edited by admin", 10*time.Second)); err != nil {
		t.Fatalf("admin edit did not reach the open page: %v\n%s", err, bodyHTML(t, b.ctx))
	}
}

// TestPocketBase_NoPublishLoop checks that an action which saves a record
// remounts each connection once and then stops (A4, R2). Mount only reads,
// so the remount cannot fire another hook.
func TestPocketBase_NoPublishLoop(t *testing.T) {
	if testing.Short() {
		t.Skip("e2e")
	}
	alloc := startChrome(t)
	s := startServer(t)
	b := newBrowser(t, alloc)
	if err := login(b.ctx, s, alice, alicePw); err != nil {
		t.Fatalf("login: %v", err)
	}
	tab2 := b.newTab("tab2")
	if err := chromedp.Run(tab2, chromedp.Navigate(chromeURL(s, "/")), chromedp.WaitVisible(`#email`, chromedp.ByQuery), waitReady()); err != nil {
		t.Fatalf("tab2: %v", err)
	}

	tab2Before := b.framesReceived("tab2")
	tab1Before := b.framesReceived("tab1")
	if err := addTodo(b.ctx, "one save"); err != nil {
		t.Fatalf("add: %v", err)
	}
	if err := chromedp.Run(tab2, e2etest.WaitForText(`#todos`, "one save", 10*time.Second)); err != nil {
		t.Fatalf("second tab did not update: %v", err)
	}
	time.Sleep(time.Second)

	if got := b.framesReceived("tab2") - tab2Before; got != 1 {
		t.Errorf("second tab received %d frames for one add, want 1 remount", got)
	}
	t.Logf("originating tab received %d frames for one add", b.framesReceived("tab1")-tab1Before)
}

// TestPocketBase_SaveErrorShowsFieldError adds a todo whose title is only
// spaces. Add returns the error from app.Save as it is, and livetemplate
// shows PocketBase's validation error for "title" under the title input.
func TestPocketBase_SaveErrorShowsFieldError(t *testing.T) {
	if testing.Short() {
		t.Skip("e2e")
	}
	alloc := startChrome(t)
	s := startServer(t)
	b := newBrowser(t, alloc)
	if err := login(b.ctx, s, alice, alicePw); err != nil {
		t.Fatalf("login: %v", err)
	}
	if err := chromedp.Run(b.ctx,
		chromedp.SendKeys(`#title`, "   ", chromedp.ByQuery),
		chromedp.Click(`form[name="add"] button[type="submit"]`, chromedp.ByQuery),
		e2etest.WaitFor(`document.querySelector('#title')?.getAttribute('aria-invalid') === 'true'`, 10*time.Second),
	); err != nil {
		t.Fatalf("no field error for a blank title: %v\n%s", err, bodyHTML(t, b.ctx))
	}
	html := bodyHTML(t, b.ctx)
	if !strings.Contains(strings.ToLower(html), "cannot be blank") {
		t.Errorf("PocketBase's message is missing under the title input:\n%s", html)
	}
	if strings.Contains(html, "<li") {
		t.Errorf("a blank todo was saved:\n%s", html)
	}
}

func superuserToken(t *testing.T, s *server) string {
	t.Helper()
	var out struct {
		Token string `json:"token"`
	}
	apiJSON(t, http.MethodPost, s.url("/api/collections/_superusers/auth-with-password"), "",
		map[string]any{"identity": admin, "password": adminPw}, &out)
	return out.Token
}

func apiJSON(t *testing.T, method, u, token string, body, out any) {
	t.Helper()
	var r io.Reader
	if body != nil {
		data, _ := json.Marshal(body)
		r = bytes.NewReader(data)
	}
	req, err := http.NewRequest(method, u, r)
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
	data, _ := io.ReadAll(resp.Body)
	if resp.StatusCode >= 300 {
		t.Fatalf("%s %s: %d %s", method, u, resp.StatusCode, data)
	}
	if out != nil {
		if err := json.Unmarshal(data, out); err != nil {
			t.Fatalf("decode %s: %v", data, err)
		}
	}
}

// TestPocketBase_CheckboxAndDeleteIcon ticks a todo's checkbox, then deletes
// it with the row's icon button.
func TestPocketBase_CheckboxAndDeleteIcon(t *testing.T) {
	if testing.Short() {
		t.Skip("e2e")
	}
	alloc := startChrome(t)
	s := startServer(t)
	b := newBrowser(t, alloc)
	if err := login(b.ctx, s, alice, alicePw); err != nil {
		t.Fatalf("login: %v", err)
	}
	if err := addTodo(b.ctx, "tick me"); err != nil {
		t.Fatalf("add: %v", err)
	}
	if err := chromedp.Run(b.ctx,
		chromedp.Click(`#todos li input[type="checkbox"]`, chromedp.ByQuery),
		e2etest.WaitFor(`document.querySelector('#todos li')?.dataset.done === 'true'`, 10*time.Second),
	); err != nil {
		t.Fatalf("checkbox did not mark the todo done: %v\n%s", err, bodyHTML(t, b.ctx))
	}
	if err := chromedp.Run(b.ctx,
		chromedp.Click(`#todos li button[name="delete"]`, chromedp.ByQuery),
		e2etest.WaitFor(`document.querySelectorAll('#todos li').length === 0`, 10*time.Second),
	); err != nil {
		t.Fatalf("delete icon did not remove the todo: %v\n%s", err, bodyHTML(t, b.ctx))
	}
}

// TestPocketBase_WrongPasswordShowsError submits a wrong password and checks
// the sign-in page comes back with the error and the email still filled in.
func TestPocketBase_WrongPasswordShowsError(t *testing.T) {
	if testing.Short() {
		t.Skip("e2e")
	}
	alloc := startChrome(t)
	s := startServer(t)
	b := newBrowser(t, alloc)
	if err := chromedp.Run(b.ctx,
		chromedp.Navigate(chromeURL(s, "/")),
		chromedp.WaitVisible(`#login-email`, chromedp.ByQuery),
		waitReady(),
		chromedp.SendKeys(`#login-email`, alice, chromedp.ByQuery),
		chromedp.SendKeys(`#password`, "not-the-password", chromedp.ByQuery),
		chromedp.Click(`button[name="login"]`, chromedp.ByQuery),
		e2etest.WaitForText(`main`, "Wrong email or password", 10*time.Second),
		waitReady(),
		chromedp.Sleep(time.Second),
	); err != nil {
		t.Fatalf("no error after a wrong password: %v\n%s", err, bodyHTML(t, b.ctx))
	}
	if html := bodyHTML(t, b.ctx); !strings.Contains(html, "Wrong email or password") {
		t.Errorf("error gone once the WebSocket connected:\n%s", html)
	}
	var email string
	if err := chromedp.Run(b.ctx, chromedp.Value(`#login-email`, &email, chromedp.ByQuery)); err != nil {
		t.Fatal(err)
	}
	if email != alice {
		t.Errorf("email field = %q after the error, want %q kept", email, alice)
	}
}
