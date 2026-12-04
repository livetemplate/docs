package remountboard

import (
	"context"
	"fmt"
	"log"
	"net/http"
	"os"
	"strings"
	"testing"
	"time"

	"github.com/chromedp/chromedp"
	"github.com/livetemplate/livetemplate"
	e2etest "github.com/livetemplate/lvt/testing"
)

func TestMain(m *testing.M) {
	e2etest.CleanupChromeContainers()
	code := m.Run()
	e2etest.CleanupChromeContainers()
	os.Exit(code)
}

// page is one browser profile, with its console and WebSocket frames recorded.
type page struct {
	name    string
	ctx     context.Context
	console *e2etest.ConsoleLogger
	ws      *e2etest.WSMessageLogger
}

func newPage(t *testing.T, alloc context.Context, name string) *page {
	t.Helper()
	ctx, cancel := chromedp.NewContext(alloc, chromedp.WithNewBrowserContext())
	t.Cleanup(cancel)
	ctx, cancelT := context.WithTimeout(ctx, 60*time.Second)
	t.Cleanup(cancelT)
	p := &page{name: name, ctx: ctx, console: e2etest.NewConsoleLogger()}
	p.console.Start(ctx)
	p.ws = e2etest.RecordWSFrames(ctx)
	return p
}

func (p *page) dump(t *testing.T) {
	t.Helper()
	for _, l := range p.console.GetLogs() {
		t.Logf("%s console [%s]: %s", p.name, l.Type, l.Message)
	}
	for _, m := range p.ws.GetMessages() {
		t.Logf("%s ws %s: %s", p.name, m.Direction, m.Data)
	}
	var html string
	if err := chromedp.Run(p.ctx, chromedp.OuterHTML(`body`, &html, chromedp.ByQuery)); err == nil {
		t.Logf("%s rendered HTML:\n%s", p.name, html)
	}
}

func statusIs(service, status string) chromedp.Action {
	return e2etest.WaitFor(fmt.Sprintf(`document.querySelector('tr[data-key=%q] .status')?.dataset.status === %q`, service, status), 10*time.Second)
}

// TestRemountBoard_E2E opens two pages of the ops board and one of the web
// board. The admin form sets the api service to down. Both ops pages show
// it without a reload, and the web page receives no frame.
func TestRemountBoard_E2E(t *testing.T) {
	if testing.Short() {
		t.Skip("Skipping E2E test in short mode")
	}
	serverLogs := e2etest.NewSafeBuffer()
	log.SetOutput(serverLogs)
	defer log.SetOutput(os.Stderr)

	port, err := e2etest.GetFreePort()
	if err != nil {
		t.Fatal(err)
	}
	// Mount under a prefix, as cmd/site does, so a redirect that loses the
	// prefix fails here.
	mux := http.NewServeMux()
	mux.Handle("/apps/remount-board/", http.StripPrefix("/apps/remount-board", Handler(livetemplate.WithDevMode(true))))
	server := &http.Server{Addr: fmt.Sprintf(":%d", port), Handler: mux}
	go func() { _ = server.ListenAndServe() }()
	defer server.Close()
	e2etest.WaitForServer(t, fmt.Sprintf("http://localhost:%d/apps/remount-board/", port), 10*time.Second)

	debugPort, err := e2etest.GetFreePort()
	if err != nil {
		t.Fatal(err)
	}
	if err := e2etest.StartDockerChrome(t, debugPort); err != nil {
		t.Fatalf("start Chrome: %v", err)
	}
	defer e2etest.StopDockerChrome(t, debugPort)
	alloc, cancel := chromedp.NewRemoteAllocator(context.Background(), fmt.Sprintf("http://localhost:%d", debugPort))
	defer cancel()

	ops1, ops2, web := newPage(t, alloc, "ops1"), newPage(t, alloc, "ops2"), newPage(t, alloc, "web")
	admin := newPage(t, alloc, "admin")
	t.Cleanup(func() {
		if t.Failed() {
			for _, p := range []*page{ops1, ops2, web, admin} {
				p.dump(t)
			}
			t.Logf("server log:\n%s", serverLogs.String())
		}
	})

	base := strings.TrimSuffix(e2etest.GetChromeTestURL(port), "/") + "/apps/remount-board"
	for _, p := range []struct {
		p     *page
		board string
	}{{ops1, "ops"}, {ops2, "ops"}, {web, "web"}} {
		if err := chromedp.Run(p.p.ctx,
			chromedp.Navigate(base+"/?board="+p.board),
			e2etest.WaitForText(`#board`, p.board, 10*time.Second),
			e2etest.WaitForWebSocketReady(15*time.Second),
		); err != nil {
			t.Fatalf("%s: %v", p.p.name, err)
		}
	}
	webFrames := len(web.ws.GetReceived())

	if err := chromedp.Run(admin.ctx,
		chromedp.Navigate(base+"/admin"),
		chromedp.SetValue(`#service`, "api", chromedp.ByQuery),
		chromedp.SetValue(`#status`, "down", chromedp.ByQuery),
		chromedp.Click(`button[type="submit"]`, chromedp.ByQuery),
		e2etest.WaitForText(`#saved`, "Saved api", 10*time.Second),
	); err != nil {
		t.Fatalf("admin form: %v", err)
	}

	for _, p := range []*page{ops1, ops2} {
		if err := chromedp.Run(p.ctx, statusIs("api", "down")); err != nil {
			t.Fatalf("%s did not show the new status: %v", p.name, err)
		}
	}
	time.Sleep(500 * time.Millisecond)
	if got := len(web.ws.GetReceived()) - webFrames; got != 0 {
		t.Errorf("the web board received %d frames for an ops change, want 0", got)
	}

	logs := serverLogs.String()
	if logs == "" {
		t.Fatal("captured no server logs")
	}
	if strings.Contains(logs, "remount failed") {
		t.Errorf("remount failed:\n%s", logs)
	}
	for _, p := range []*page{ops1, ops2, web} {
		for _, l := range p.console.GetErrors() {
			t.Errorf("%s console error: %s", p.name, l.Message)
		}
	}
}
