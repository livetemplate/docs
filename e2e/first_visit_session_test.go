package e2e

import (
	"context"
	"strings"
	"testing"
	"time"

	"github.com/chromedp/chromedp"
)

// TestTwoCountersShareSessionOnFirstVisit opens each page that shows one
// counter twice, in a browser that holds no cookie, as a new reader does. The
// pages say a click in one counter moves the other, and that the count
// survives a reload. Both need the embeds in one session, which the browser
// keeps, from the first page load.
func TestTwoCountersShareSessionOnFirstVisit(t *testing.T) {
	const embed = `.tinkerdown-embed-lvt[data-embed-path="/apps/counter/"]`
	counts := `Array.from(document.querySelectorAll('` + embed + `')).map(e => e.innerText.trim().split('\n')[0]).join(' | ')`
	const both = `Counter: 1 | Counter: 1`

	for _, page := range []string{"/getting-started/introduction", "/guides/sessions", "/recipes/pubsub"} {
		t.Run(strings.TrimPrefix(page, "/"), func(t *testing.T) {
			ctx, cancel := newCtx(t)
			defer cancel()
			consoleErrs := captureConsoleErrors(ctx)
			ws := recordWSFrames(ctx)

			var embeds int
			var before, got string
			fail := func(step string, err error) {
				t.Helper()
				_ = chromedp.Run(ctx, chromedp.Evaluate(counts, &got))
				t.Fatalf("%s: counters %q, want %q (before the click %q): %v\nconsole errors:\n%s\nws frames:\n%s",
					step, got, both, before, err, strings.Join(consoleErrs(), "\n"), ws.dump())
			}

			if err := chromedp.Run(ctx,
				chromedp.Navigate(baseURL()+page),
				chromedp.WaitVisible(embed+` button`, chromedp.ByQuery),
				chromedp.Evaluate(`document.querySelectorAll('.tinkerdown-embed-lvt').length`, &embeds),
				// Each embed's first frame carries its tree: after it, a
				// click goes to the server over the WebSocket.
				chromedp.ActionFunc(func(context.Context) error {
					return ws.waitForReceivedWithTreeCount(embeds, pollTimeout)
				}),
				chromedp.Evaluate(counts, &before),
				chromedp.Click(embed+` button`, chromedp.ByQuery),
				chromedp.Poll(counts+` === '`+both+`'`, nil, chromedp.WithPollingTimeout(10*time.Second)),
			); err != nil {
				fail("after one click", err)
			}

			if err := chromedp.Run(ctx,
				chromedp.Reload(),
				chromedp.WaitVisible(embed+` button`, chromedp.ByQuery),
				chromedp.Poll(counts+` === '`+both+`'`, nil, chromedp.WithPollingTimeout(10*time.Second)),
			); err != nil {
				fail("after a reload", err)
			}
		})
	}
}
