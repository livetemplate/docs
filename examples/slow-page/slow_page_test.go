package slowpage

import (
	"bytes"
	"context"
	"fmt"
	"log"
	"net/http"
	"net/http/httptest"
	"os"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	"github.com/chromedp/cdproto/emulation"
	"github.com/chromedp/chromedp"
	"github.com/livetemplate/livetemplate"
	e2etest "github.com/livetemplate/lvt/testing"
)

// answerCopy keeps the JSON that the client gets over HTTP.
type answerCopy struct {
	http.ResponseWriter
	status int
	body   bytes.Buffer
}

func (a *answerCopy) WriteHeader(status int) {
	a.status = status
	a.ResponseWriter.WriteHeader(status)
}

func (a *answerCopy) Write(b []byte) (int, error) {
	a.body.Write(b)
	return a.ResponseWriter.Write(b)
}

// TestSlowPage opens a month, a month that does not load, and "Try again". The page shows
// "Loading" at once, and each step loads its report one time.
func TestSlowPage(t *testing.T) {
	if testing.Short() {
		t.Skip("drives a browser")
	}
	browser := e2etest.NewBrowser(t)
	for _, tc := range []struct {
		name     string
		noScript bool
		loading  bool
		opts     []livetemplate.Option
	}{
		{name: "with a WebSocket", loading: true},
		{name: "without a WebSocket", loading: true, opts: []livetemplate.Option{livetemplate.WithWebSocketDisabled()}},
		// The browser goes to the second page at once, too fast for this test.
		{name: "without JavaScript", noScript: true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			serverLog := e2etest.NewSafeBuffer()
			log.SetOutput(serverLog)
			defer log.SetOutput(os.Stderr)

			var loads atomic.Int32
			page := handler(func(ctx context.Context, month string) (Report, error) {
				loads.Add(1)
				return load(ctx, month)
			}, append(tc.opts, livetemplate.WithDevMode(true))...)
			// The address has the name localhost, because Chrome says only to a secure address or to
			// localhost that it opens a page.
			srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				log.Printf("request %s %s, dest %q", r.Method, r.URL, r.Header.Get("Sec-Fetch-Dest"))
				if !strings.Contains(r.Header.Get("Accept"), "application/json") {
					page.ServeHTTP(w, r)
					return
				}
				answer := &answerCopy{ResponseWriter: w, status: http.StatusOK}
				page.ServeHTTP(answer, r)
				log.Printf("answer %d %s", answer.status, answer.body.String())
			}))
			defer srv.Close()
			address := strings.Replace(srv.URL, "127.0.0.1", "localhost", 1)

			ctx, cancel := chromedp.NewContext(browser)
			defer cancel()
			ctx, cancel = context.WithTimeout(ctx, 90*time.Second)
			defer cancel()
			console := e2etest.NewConsoleLogger()
			console.Start(ctx)
			ws := e2etest.RecordWSFrames(ctx)
			defer func() {
				var html string
				_ = chromedp.Run(ctx, chromedp.OuterHTML("html", &html, chromedp.ByQuery))
				t.Logf("console: %+v\nHTML:\n%s\nserver log:\n%s", console.GetLogs(), html, serverLog)
				for _, m := range ws.GetMessages() {
					t.Logf("WebSocket %s: %s", m.Direction, m.Data)
				}
			}()

			run := func(what string, actions ...chromedp.Action) {
				t.Helper()
				if err := chromedp.Run(ctx, actions...); err != nil {
					t.Fatalf("%s: %v", what, err)
				}
			}
			// shows waits for a text, without a script in the page.
			shows := func(want string, within time.Duration) {
				t.Helper()
				var text string
				for end := time.Now().Add(within); time.Now().Before(end); time.Sleep(50 * time.Millisecond) {
					if err := chromedp.Run(ctx, chromedp.Text("main", &text, chromedp.ByQuery)); err == nil && strings.Contains(text, want) {
						return
					}
				}
				t.Fatalf("the page does not show %q within %v, but %q", want, within, text)
			}
			loaded := func(want int32) {
				t.Helper()
				if n := loads.Load(); n != want {
					t.Errorf("the reports loaded %d times, want %d", n, want)
				}
			}
			step := func(what, result string, loads int32, actions ...chromedp.Action) {
				t.Helper()
				run(what, actions...)
				if tc.loading {
					shows("Loading the report", 1500*time.Millisecond)
				}
				shows(result, 10*time.Second)
				loaded(loads)
			}

			run("set up the browser", emulation.SetScriptExecutionDisabled(tc.noScript), e2etest.ServeCDNFromCache(ctx))
			step("open the page", "1204 visitors, 87 orders", 1, chromedp.Navigate(address))
			if !tc.noScript {
				run("wait for the client", e2etest.WaitFor(`window.liveTemplateClient?.isReady() === true`, 10*time.Second))
			}
			step("open November", "The report did not load.", 2, chromedp.Click(`nav a[href*="November"]`, chromedp.ByQuery))
			step("try again", "1531 visitors, 112 orders", 3, chromedp.Click(`a[role="button"]`, chromedp.ByQuery))

			// Nothing comes later: no second load, and no "Loading" over the report.
			time.Sleep(time.Second)
			shows("1531 visitors, 112 orders", time.Second)
			loaded(3)

			if isOn := ws.CountByDirection("received") > 0; isOn != (tc.name == "with a WebSocket") {
				t.Errorf("a WebSocket brought messages: %v", isOn)
			}
			e2etest.NoServerProblems(t, serverLog.String())
			for _, e := range console.GetErrors() {
				t.Errorf("browser error: %s", e.Message)
			}
		})
	}
}

// TestLoadedMonth: a month that the app does not know gives the report of October.
func TestLoadedMonth(t *testing.T) {
	page := handler(func(_ context.Context, month string) (Report, error) { return reports[month], nil })
	for query, want := range map[string]int{"": 1204, "?month=November": 1531, "?month=x": 1204} {
		w := httptest.NewRecorder()
		page.ServeHTTP(w, httptest.NewRequest(http.MethodGet, "/"+query, nil))
		if w.Code != http.StatusOK || !strings.Contains(w.Body.String(), fmt.Sprint(want, " visitors")) {
			t.Errorf("%q: status %d\n%s", query, w.Code, w.Body)
		}
	}
}
