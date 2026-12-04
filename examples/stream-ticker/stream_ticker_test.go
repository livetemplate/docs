package streamticker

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

// tab is one browser profile, with its console and WebSocket frames recorded.
type tab struct {
	name    string
	ctx     context.Context
	cancel  context.CancelFunc
	console *e2etest.ConsoleLogger
	ws      *e2etest.WSMessageLogger
}

func newTab(t *testing.T, alloc context.Context, name string) *tab {
	t.Helper()
	ctx, cancel := chromedp.NewContext(alloc, chromedp.WithNewBrowserContext())
	t.Cleanup(cancel)
	tb := &tab{name: name, ctx: ctx, cancel: cancel, console: e2etest.NewConsoleLogger()}
	tb.console.Start(ctx)
	tb.ws = e2etest.RecordWSFrames(ctx)
	return tb
}

func (tb *tab) dump(t *testing.T) {
	t.Helper()
	for _, l := range tb.console.GetLogs() {
		t.Logf("%s console [%s]: %s", tb.name, l.Type, l.Message)
	}
	for _, m := range tb.ws.GetMessages() {
		t.Logf("%s ws %s: %s", tb.name, m.Direction, m.Data)
	}
	var html string
	if err := chromedp.Run(tb.ctx, chromedp.OuterHTML(`body`, &html, chromedp.ByQuery)); err == nil {
		t.Logf("%s rendered HTML:\n%s", tb.name, html)
	}
}

func waitFor(t *testing.T, what string, cond func() bool) {
	t.Helper()
	deadline := time.Now().Add(10 * time.Second)
	for !cond() {
		if time.Now().After(deadline) {
			t.Fatalf("timed out waiting for %s", what)
		}
		time.Sleep(50 * time.Millisecond)
	}
}

func priceShows(sym, text string) chromedp.Action {
	return e2etest.WaitForText(fmt.Sprintf(`tr[data-key=%q] .value`, sym), text, 10*time.Second)
}

// TestStreamTicker_E2E publishes a price and checks that it reaches two open
// browsers. When one closes, livetemplate ends its stream, and the feed has
// one subscriber left.
func TestStreamTicker_E2E(t *testing.T) {
	if testing.Short() {
		t.Skip("Skipping E2E test in short mode")
	}
	serverLogs := e2etest.NewSafeBuffer()
	log.SetOutput(serverLogs)
	defer log.SetOutput(os.Stderr)

	feed := NewFeed()
	port, err := e2etest.GetFreePort()
	if err != nil {
		t.Fatal(err)
	}
	server := &http.Server{Addr: fmt.Sprintf(":%d", port), Handler: newHandler(feed, livetemplate.WithDevMode(true))}
	go func() { _ = server.ListenAndServe() }()
	defer server.Close()
	e2etest.WaitForServer(t, fmt.Sprintf("http://localhost:%d", port), 10*time.Second)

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

	one, two := newTab(t, alloc, "one"), newTab(t, alloc, "two")
	t.Cleanup(func() {
		if t.Failed() {
			one.dump(t)
			two.dump(t)
			t.Logf("server log:\n%s", serverLogs.String())
		}
	})
	url := e2etest.GetChromeTestURL(port)
	for _, tb := range []*tab{one, two} {
		if err := chromedp.Run(tb.ctx,
			chromedp.Navigate(url),
			chromedp.WaitVisible(`#prices`, chromedp.ByQuery),
			e2etest.WaitForWebSocketReady(15*time.Second),
		); err != nil {
			t.Fatalf("%s: %v", tb.name, err)
		}
	}
	waitFor(t, "two subscribers", func() bool { return feed.subscribers() == 2 })

	feed.Publish(Price{Symbol: "ACME", Value: 12.5})
	for _, tb := range []*tab{one, two} {
		if err := chromedp.Run(tb.ctx, priceShows("ACME", "12.50")); err != nil {
			t.Fatalf("%s did not show the price: %v", tb.name, err)
		}
	}

	two.cancel()
	waitFor(t, "one subscriber after a page closed", func() bool { return feed.subscribers() == 1 })

	feed.Publish(Price{Symbol: "ACME", Value: 13})
	if err := chromedp.Run(one.ctx, priceShows("ACME", "13.00")); err != nil {
		t.Fatalf("the open page stopped updating: %v", err)
	}

	logs := serverLogs.String()
	if logs == "" {
		t.Fatal("captured no server logs; the checks below would pass for the wrong reason")
	}
	if strings.Contains(logs, "Stream apply failed") {
		t.Errorf("a stream event failed:\n%s", logs)
	}
	for _, l := range one.console.GetErrors() {
		t.Errorf("console error: %s", l.Message)
	}
}
