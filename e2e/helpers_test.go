package e2e

import (
	"context"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"strings"
	"sync"
	"time"

	"github.com/chromedp/cdproto/cdp"
	"github.com/chromedp/cdproto/fetch"
	"github.com/chromedp/cdproto/network"
	"github.com/chromedp/cdproto/runtime"
	"github.com/chromedp/chromedp"
)

// captureConsoleErrors streams browser console errors so a failed assertion
// can report what the page logged. Returns a closure that yields the captured
// list at call time. Shared by the embed/spine/IA tests.
func captureConsoleErrors(ctx context.Context) func() []string {
	var errs []string
	chromedp.ListenTarget(ctx, func(ev interface{}) {
		if e, ok := ev.(*runtime.EventConsoleAPICalled); ok && e.Type == runtime.APITypeError {
			parts := make([]string, 0, len(e.Args))
			for _, a := range e.Args {
				parts = append(parts, string(a.Value))
			}
			errs = append(errs, strings.Join(parts, " "))
		}
	})
	return func() []string { return errs }
}

type wsFrame struct {
	Direction string
	Data      string
	Parsed    map[string]any
}

type wsRecorder struct {
	mu     sync.Mutex
	frames []wsFrame
}

func recordWSFrames(ctx context.Context) *wsRecorder {
	r := &wsRecorder{}
	chromedp.ListenTarget(ctx, func(ev interface{}) {
		switch ev := ev.(type) {
		case *network.EventWebSocketFrameReceived:
			r.mu.Lock()
			defer r.mu.Unlock()
			f := wsFrame{Direction: "received", Data: ev.Response.PayloadData}
			if json.Valid([]byte(f.Data)) {
				_ = json.Unmarshal([]byte(f.Data), &f.Parsed)
			}
			r.frames = append(r.frames, f)
		case *network.EventWebSocketFrameSent:
			r.mu.Lock()
			defer r.mu.Unlock()
			f := wsFrame{Direction: "sent", Data: ev.Response.PayloadData}
			if json.Valid([]byte(f.Data)) {
				_ = json.Unmarshal([]byte(f.Data), &f.Parsed)
			}
			r.frames = append(r.frames, f)
		}
	})
	return r
}

func (r *wsRecorder) receivedWithTree() []wsFrame {
	r.mu.Lock()
	defer r.mu.Unlock()
	var out []wsFrame
	for _, f := range r.frames {
		if f.Direction == "received" {
			if _, ok := f.Parsed["tree"]; ok {
				out = append(out, f)
			}
		}
	}
	return out
}

func (r *wsRecorder) receivedWithTreeSince(n int) []wsFrame {
	all := r.receivedWithTree()
	if n >= len(all) {
		return nil
	}
	return all[n:]
}

func (r *wsRecorder) waitForReceivedWithTreeCount(want int, timeout time.Duration) error {
	deadline := time.Now().Add(timeout)
	for time.Now().Before(deadline) {
		if len(r.receivedWithTree()) >= want {
			return nil
		}
		time.Sleep(50 * time.Millisecond)
	}
	return fmt.Errorf("timeout: got %d tree frames, want >= %d", len(r.receivedWithTree()), want)
}

func (r *wsRecorder) dump() string {
	r.mu.Lock()
	defer r.mu.Unlock()
	var b strings.Builder
	for i, f := range r.frames {
		data := f.Data
		if len(data) > 200 {
			data = data[:200] + "..."
		}
		fmt.Fprintf(&b, "[%d] %s: %s\n", i, f.Direction, data)
	}
	return b.String()
}

// pollTimeout bounds every wait below. It is generous because the suite runs
// beside several other Chrome containers; a wait returns as soon as its
// condition holds, so a long bound costs nothing on a fast run.
const pollTimeout = 20 * time.Second

// waitFor blocks until the JavaScript expression is truthy. Use it in place of
// a fixed sleep: a sleep that is long enough on an idle machine is too short
// on a loaded one.
func waitFor(expr string) chromedp.Action {
	return chromedp.Poll(expr, nil, chromedp.WithPollingTimeout(pollTimeout))
}

// waitClientReady blocks until the LiveTemplate client has its first render
// and a transport, so a click that follows reaches the server.
func waitClientReady() chromedp.Action {
	return waitFor(`!!(window.liveTemplateClient && window.liveTemplateClient.isReady())`)
}

// cdnCache holds each CDN asset the test binary has fetched, by URL.
var cdnCache sync.Map // url -> cdnAsset

type cdnAsset struct {
	body        []byte
	contentType string
}

// cdnFetch returns a CDN asset, fetching it once per test binary.
func cdnFetch(url string) (cdnAsset, error) {
	if a, ok := cdnCache.Load(url); ok {
		return a.(cdnAsset), nil
	}
	client := &http.Client{Timeout: 30 * time.Second}
	resp, err := client.Get(url)
	if err != nil {
		return cdnAsset{}, err
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return cdnAsset{}, fmt.Errorf("GET %s: %s", url, resp.Status)
	}
	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return cdnAsset{}, err
	}
	a := cdnAsset{body: body, contentType: resp.Header.Get("Content-Type")}
	cdnCache.Store(url, a)
	return a, nil
}

// serveCDNFromCache answers the browser's requests to the CDN from this
// process. A test that starts a fresh browser per scenario has a cold cache
// each time, and under load the CDN fetch for the client script or the
// stylesheet ahead of it can stall for longer than any wait, which leaves the
// page without a client. Fetching each asset once here removes that
// dependency. Run it before Navigate.
func serveCDNFromCache(ctx context.Context) chromedp.Action {
	chromedp.ListenTarget(ctx, func(ev interface{}) {
		e, ok := ev.(*fetch.EventRequestPaused)
		if !ok {
			return
		}
		go func() {
			c := chromedp.FromContext(ctx)
			execCtx := cdp.WithExecutor(ctx, c.Target)
			a, err := cdnFetch(e.Request.URL)
			if err != nil {
				// Let the browser try the network itself.
				_ = fetch.ContinueRequest(e.RequestID).Do(execCtx)
				return
			}
			_ = fetch.FulfillRequest(e.RequestID, http.StatusOK).
				WithResponseHeaders([]*fetch.HeaderEntry{
					{Name: "Content-Type", Value: a.contentType},
					{Name: "Access-Control-Allow-Origin", Value: "*"},
				}).
				WithBody(base64.StdEncoding.EncodeToString(a.body)).
				Do(execCtx)
		}()
	})
	return fetch.Enable().WithPatterns([]*fetch.RequestPattern{
		{URLPattern: "https://cdn.jsdelivr.net/*"},
	})
}
