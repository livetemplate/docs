package e2e

import (
	"bufio"
	"bytes"
	"context"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"maps"
	"net"
	"net/http"
	"net/url"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/chromedp/cdproto/cdp"
	"github.com/chromedp/cdproto/fetch"
	"github.com/chromedp/cdproto/runtime"
	"github.com/chromedp/chromedp"
)

// verdictLine is one line of LVT_INSPECT=json: what one update did.
type verdictLine struct {
	Number           uint64
	Template, Action string
	Bytes, Unchanged int
	Verdict, Note    string
	Differences      []struct{ Path, Kind string }
}

// verdictSite is cmd/site with the log of each update.
type verdictSite struct {
	url string

	mu     sync.Mutex
	lines  []verdictLine
	server bytes.Buffer // the other lines
}

func startVerdictSite(t *testing.T) *verdictSite {
	t.Helper()
	bin := filepath.Join(t.TempDir(), "site")
	if out, err := exec.Command("go", "build", "-o", bin, "../cmd/site").CombinedOutput(); err != nil {
		t.Fatalf("go build: %v\n%s", err, out)
	}
	ln, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	port := ln.Addr().(*net.TCPAddr).Port
	_ = ln.Close()
	s := &verdictSite{url: fmt.Sprintf("http://localhost:%d", port)}
	cmd := exec.Command(bin)
	cmd.Dir = t.TempDir() // the databases of the examples go here
	cmd.Env = append(os.Environ(), fmt.Sprintf("RECIPES_PORT=%d", port), "EXTRA_ALLOWED_ORIGINS="+s.url, "LVT_INSPECT=json")
	stderr, err := cmd.StderrPipe()
	if err != nil {
		t.Fatal(err)
	}
	if err := cmd.Start(); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = cmd.Process.Kill(); _ = cmd.Wait() })
	go func() {
		sc := bufio.NewScanner(stderr)
		sc.Buffer(nil, 16<<20)
		for sc.Scan() {
			var l verdictLine
			isLine := json.Unmarshal(sc.Bytes(), &l) == nil && l.Number > 0
			s.mu.Lock()
			if isLine {
				s.lines = append(s.lines, l)
			} else {
				s.server.Write(append(sc.Bytes(), '\n'))
			}
			s.mu.Unlock()
		}
	}()
	for range 100 {
		if resp, err := http.Get(s.url + "/apps/counter/"); err == nil {
			_ = resp.Body.Close()
			return s
		}
		time.Sleep(100 * time.Millisecond)
	}
	t.Fatalf("the site did not start:\n%s", s.log())
	return nil
}

func (s *verdictSite) since(mark int) []verdictLine {
	s.mu.Lock()
	defer s.mu.Unlock()
	return slices.Clone(s.lines[mark:])
}

func (s *verdictSite) log() string {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.server.String()
}

// serveLocalClient gives the pages the client file in LVT_CLIENT_BUNDLE, when
// it is set. The released client can be older than the core of the site.
func serveLocalClient(ctx context.Context, t *testing.T) chromedp.Action {
	path := os.Getenv("LVT_CLIENT_BUNDLE")
	if path == "" {
		return chromedp.ActionFunc(func(context.Context) error { return nil })
	}
	bundle, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	chromedp.ListenTarget(ctx, func(ev any) {
		if e, ok := ev.(*fetch.EventRequestPaused); ok {
			go func() {
				_ = fetch.FulfillRequest(e.RequestID, 200).
					WithResponseHeaders([]*fetch.HeaderEntry{{Name: "Content-Type", Value: "text/javascript"}, {Name: "Access-Control-Allow-Origin", Value: "*"}}).
					WithBody(base64.StdEncoding.EncodeToString(bundle)).
					Do(cdp.WithExecutor(ctx, chromedp.FromContext(ctx).Target))
			}()
		}
	})
	return fetch.Enable().WithPatterns([]*fetch.RequestPattern{{URLPattern: "*livetemplate-client.browser.js*"}})
}

// useThePage clicks and types at random, always in the same sequence.
const useThePage = `(async (steps, seed) => {
  let s = seed; const rnd = (n) => (s = (s * 1103515245 + 12345) & 0x7fffffff) %% n;
  const wait = (ms) => new Promise(r => setTimeout(r, ms));
  window.confirm = () => true; window.alert = () => {}; window.prompt = () => "x";
  const start = location.pathname;
  for (let i = 0; i < steps && location.pathname === start; i++) {
    const w = document.querySelector("[data-lvt-id]"); if (!w) break;
    const els = [...w.querySelectorAll("button,input:not([type=file]),select,textarea,summary,[lvt-on\\:click],[tabindex],a[href^='?']")].filter(e => !e.disabled && e.getClientRects().length > 0);
    if (!els.length) break;
    const e = els[rnd(els.length)];
    e.focus?.();
    if (e.tagName === "SELECT") { e.selectedIndex = rnd(e.options.length); e.dispatchEvent(new Event("change", { bubbles: true })); }
    else if (e.tagName === "TEXTAREA" || (e.tagName === "INPUT" && !["checkbox", "radio", "submit", "button"].includes(e.type))) {
      e.value = e.type === "number" ? "7" : e.type === "email" ? "a" + i + "@b.co" : e.type === "date" ? "2026-12-22" : e.type === "color" ? "#112233" : "va <b>& \"q\" " + i;
      e.dispatchEvent(new Event("input", { bubbles: true })); e.dispatchEvent(new Event("change", { bubbles: true }));
      if (rnd(3) === 0 && e.form) e.form.requestSubmit();
    } else e.click();
    await wait(rnd(4) === 0 ? 30 : 160);
  }
  await wait(300);
})(%d, %d)`

// TestInspectVerdicts opens each app of the site and uses it, with the log of
// each update on. The page in the browser must always be the page that
// html/template makes. A wrong page is a bug of LiveTemplate, or a script of
// the app that changes an element without lvt-ignore.
func TestInspectVerdicts(t *testing.T) {
	site := startVerdictSite(t)
	source, err := os.ReadFile("../cmd/site/main.go")
	if err != nil {
		t.Fatal(err)
	}
	var paths []string
	for _, m := range regexp.MustCompile(`mux\.Handle\("(/apps/[^"]+)"`).FindAllStringSubmatch(string(source), -1) {
		if m[1] != "/apps/ui-patterns/" {
			paths = append(paths, m[1])
		}
	}
	data, err := os.ReadFile("../examples/patterns/data.go")
	if err != nil {
		t.Fatal(err)
	}
	for _, m := range regexp.MustCompile(`Path: +"/patterns(/[^"]+)"`).FindAllStringSubmatch(string(data), -1) {
		paths = append(paths, "/apps/ui-patterns"+m[1])
	}
	if len(paths) < 50 {
		t.Fatalf("only %d pages: %v", len(paths), paths)
	}

	allocOpts := append(chromedp.DefaultExecAllocatorOptions[:], chromedp.Flag("no-sandbox", true), chromedp.WSURLReadTimeout(45*time.Second))
	allocCtx, cancelAlloc := chromedp.NewExecAllocator(context.Background(), allocOpts...)
	defer cancelAlloc()
	// Things that a random click does not do, or that need time.
	click := func(name string, wait time.Duration) chromedp.Tasks {
		return chromedp.Tasks{chromedp.Click(`[data-lvt-id] button[name="`+name+`"]`, chromedp.ByQuery), chromedp.Sleep(wait)}
	}
	const patterns = "/apps/ui-patterns/"
	do := map[string][]chromedp.Action{
		patterns + "forms/pay-once":      {click("pay", 1500*time.Millisecond)},
		patterns + "lists/click-to-load": {click("loadMore", 300*time.Millisecond), click("loadMore", 300*time.Millisecond)},
		patterns + "lists/infinite-scroll": {
			chromedp.Evaluate(`scrollTo(0, document.body.scrollHeight)`, nil), chromedp.Sleep(500 * time.Millisecond),
			chromedp.Evaluate(`scrollTo(0, document.body.scrollHeight)`, nil), chromedp.Sleep(500 * time.Millisecond),
		},
		patterns + "loading/lazy-loading":     {chromedp.Sleep(2500 * time.Millisecond), click("reload", 2500*time.Millisecond)},
		patterns + "loading/progress-bar":     {click("start", 4*time.Second)},
		patterns + "loading/async-operations": {chromedp.Click(`[data-lvt-id] form button`, chromedp.ByQuery), chromedp.Sleep(3 * time.Second)},
		patterns + "feedback/animations":      {click("add", 300*time.Millisecond), click("add", 300*time.Millisecond)},
		patterns + "feedback/loading-states":  {click("slowSave", 2500*time.Millisecond)},
		patterns + "realtime/server-push":     {click("startTimer", 3500*time.Millisecond)},
		"/apps/live-dashboard/":               {chromedp.Sleep(2500 * time.Millisecond)},
		"/apps/stream-ticker/":                {chromedp.Sleep(2500 * time.Millisecond)},
		"/apps/slow-page/":                    {chromedp.Sleep(3500 * time.Millisecond)},
		"/apps/login/": {
			chromedp.SendKeys("#username", "ann", chromedp.ByQuery), chromedp.SendKeys("#password", "wrong", chromedp.ByQuery), chromedp.Click(`button[type="submit"]`, chromedp.ByQuery), chromedp.Sleep(500 * time.Millisecond),
			chromedp.SetValue("#username", "ann", chromedp.ByQuery), chromedp.SetValue("#password", "secret", chromedp.ByQuery), chromedp.Click(`button[type="submit"]`, chromedp.ByQuery), chromedp.Sleep(1500 * time.Millisecond),
		},
		"/apps/todos/": {
			chromedp.SendKeys(`input[name="text"]`, "first", chromedp.ByQuery), chromedp.Click(`button[name="add"]`, chromedp.ByQuery), chromedp.Sleep(400 * time.Millisecond),
			chromedp.SendKeys(`input[name="text"]`, "second", chromedp.ByQuery), chromedp.Click(`button[name="add"]`, chromedp.ByQuery), chromedp.Sleep(400 * time.Millisecond),
		},
		"/apps/remount-board/": {chromedp.ActionFunc(func(context.Context) error {
			for _, status := range []string{"down", "up", "degraded"} {
				for _, service := range remountServices(t, site.url) {
					resp, err := http.PostForm(site.url+"/apps/remount-board/admin", url.Values{"service": {service}, "status": {status}})
					if err != nil {
						return err
					}
					_ = resp.Body.Close()
				}
				time.Sleep(200 * time.Millisecond)
			}
			return nil
		})},
	}
	verdicts, notCompared := map[string]int{}, map[string]int{}
	for i, path := range paths {
		t.Run(path, func(t *testing.T) {
			ctx, cancel := chromedp.NewContext(allocCtx)
			defer cancel()
			ctx, cancelTime := context.WithTimeout(ctx, 60*time.Second)
			defer cancelTime()
			console := captureConsoleErrors(ctx)
			frames := recordWSFrames(ctx)
			mark := len(site.since(0))
			page := site.url + path
			if path == "/apps/todos/" {
				page = strings.Replace(page, "http://", "http://alice:password@", 1)
			}
			awaitPromise := func(p *runtime.EvaluateParams) *runtime.EvaluateParams { return p.WithAwaitPromise(true) }
			acts := append([]chromedp.Action{serveLocalClient(ctx, t), chromedp.Navigate(page), chromedp.Sleep(500 * time.Millisecond)}, do[path]...)
			acts = append(acts, chromedp.Evaluate(fmt.Sprintf(useThePage, 25, 7+i), nil, awaitPromise))
			if err := chromedp.Run(ctx, acts...); err != nil && !strings.Contains(err.Error(), "Inspected target navigated") {
				t.Errorf("%v", err)
			}
			lines := site.since(mark)
			compared := 0
			for _, l := range lines {
				if l.Verdict == "" {
					notCompared[l.Note]++
					continue
				}
				compared++
				verdicts[l.Verdict]++
				if l.Verdict == "wrong" {
					t.Errorf("update %d, %s of %s: the page is wrong at %+v", l.Number, l.Action, l.Template, l.Differences)
				}
			}
			if compared < 2 {
				t.Error("fewer than 2 updates: this page needs an action in the test")
			}
			t.Logf("%d updates, %d compared", len(lines), compared)
			if t.Failed() {
				var html string
				_ = chromedp.Run(ctx, chromedp.OuterHTML("html", &html, chromedp.ByQuery))
				t.Logf("console:\n%s\nWebSocket:\n%s\nserver:\n%s\nHTML:\n%.20000s", strings.Join(console(), "\n"), frames.dump(), site.log(), html)
			}
		})
	}
	all := 0
	for _, v := range slices.Sorted(maps.Keys(verdicts)) {
		all += verdicts[v]
		t.Logf("%-10s %d", v, verdicts[v])
	}
	for _, note := range slices.Sorted(maps.Keys(notCompared)) {
		t.Logf("%5d not compared: %s", notCompared[note], note)
	}
	if all < 400 {
		t.Errorf("only %d updates were compared. A client that is older than the core of the site sends no page back: set LVT_CLIENT_BUNDLE to a newer one", all)
	}
}

func remountServices(t *testing.T, site string) []string {
	t.Helper()
	resp, err := http.Get(site + "/apps/remount-board/admin")
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = resp.Body.Close() }()
	var b bytes.Buffer
	_, _ = b.ReadFrom(resp.Body)
	services, _, _ := strings.Cut(b.String(), `id="status"`)
	var out []string
	for _, m := range regexp.MustCompile(`<option value="([^"]+)"`).FindAllStringSubmatch(services, -1) {
		out = append(out, m[1])
	}
	return out
}
