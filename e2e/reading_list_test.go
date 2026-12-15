package e2e

import (
	"context"
	"fmt"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/chromedp/cdproto/network"
	"github.com/chromedp/chromedp"
)

// TestReadingListStandalone drives the landing page's app on its own URL: a
// plain form adds a title, and the search box filters the list after its
// debounce. It records the WebSocket frames, because the landing quotes the
// patch the server sends for one added title.
func TestReadingListStandalone(t *testing.T) {
	ctx, cancel := newCtx(t)
	defer cancel()
	consoleErrs := captureConsoleErrors(ctx)

	var mu sync.Mutex
	var sent, received []string
	chromedp.ListenTarget(ctx, func(ev interface{}) {
		mu.Lock()
		defer mu.Unlock()
		switch e := ev.(type) {
		case *network.EventWebSocketFrameSent:
			sent = append(sent, e.Response.PayloadData)
		case *network.EventWebSocketFrameReceived:
			received = append(received, e.Response.PayloadData)
		}
	})
	frames := func() (s, r []string) {
		mu.Lock()
		defer mu.Unlock()
		return append([]string(nil), sent...), append([]string(nil), received...)
	}

	const title = "Crafting Interpreters"
	listText := `(document.querySelector('ul.books')||{}).innerText || ''`
	var afterAdd, afterSearch, titleValue string
	if err := chromedp.Run(ctx,
		network.Enable(),
		chromedp.Navigate(baseURL()+"/apps/reading-list/"),
		chromedp.WaitVisible(`input[name="title"]`, chromedp.ByQuery),
		// The first received frame means the WebSocket is open. Before that,
		// the form posts over HTTP and the page reloads under the test.
		chromedp.ActionFunc(func(ctx context.Context) error {
			deadline := time.Now().Add(15 * time.Second)
			for time.Now().Before(deadline) {
				if _, r := frames(); len(r) > 0 {
					return nil
				}
				select {
				case <-ctx.Done():
					return ctx.Err()
				case <-time.After(50 * time.Millisecond):
				}
			}
			return fmt.Errorf("no WebSocket frame arrived in 15s")
		}),
		chromedp.SendKeys(`input[name="title"]`, title, chromedp.ByQuery),
		chromedp.Click(`button[name="add"]`, chromedp.ByQuery),
		chromedp.Poll(`document.querySelectorAll('ul.books li').length === 5`, nil, chromedp.WithPollingTimeout(10*time.Second)),
		chromedp.Evaluate(listText, &afterAdd),
		chromedp.Value(`input[name="title"]`, &titleValue, chromedp.ByQuery),
		chromedp.SendKeys(`input[name="q"]`, "craft", chromedp.ByQuery),
		chromedp.Poll(`document.querySelectorAll('ul.books li').length === 1`, nil, chromedp.WithPollingTimeout(10*time.Second)),
		chromedp.Evaluate(listText, &afterSearch),
	); err != nil {
		s, r := frames()
		t.Fatalf("reading list run: %v\nconsole: %v\nsent: %v\nreceived: %v", err, consoleErrs(), s, r)
	}
	if !strings.Contains(afterAdd, title) {
		t.Errorf("list after add = %q, want it to contain %q", afterAdd, title)
	}
	if titleValue != "" {
		t.Errorf("title input = %q after a successful add, want it cleared", titleValue)
	}
	if strings.TrimSpace(afterSearch) != title {
		t.Errorf("list after searching \"craft\" = %q, want only %q", afterSearch, title)
	}

	s, r := frames()
	t.Logf("sent: %q", s)
	t.Logf("received: %q", r)
	// Typing five letters must send one search, not five: the debounce
	// attribute is the reason the search box has an attribute at all.
	var searches int
	for _, f := range s {
		if strings.Contains(f, `"search"`) {
			searches++
		}
	}
	if searches != 1 {
		t.Errorf("search frames sent = %d, want 1 for one burst of typing (lvt-mod:debounce)", searches)
	}
}

// TestReadingListOnLanding drives the same app where a visitor meets it:
// embedded in the landing page's hero. A title added through the plain form
// appears in the list, and the search box filters it.
func TestReadingListOnLanding(t *testing.T) {
	ctx, cancel := newCtx(t)
	defer cancel()
	consoleErrs := captureConsoleErrors(ctx)

	const title = "Structure and Interpretation"
	embed := `.tinkerdown-embed-lvt[data-embed-path="/apps/reading-list/"]`
	count := func(n string) string {
		return `document.querySelectorAll('` + embed + ` ul.books li').length === ` + n
	}
	var list string
	if err := chromedp.Run(ctx,
		chromedp.Navigate(baseURL()+"/"),
		chromedp.WaitVisible(embed+` input[name="title"]`, chromedp.ByQuery),
		chromedp.Sleep(2*time.Second), // the embed connects
		chromedp.SendKeys(embed+` input[name="title"]`, title, chromedp.ByQuery),
		chromedp.Click(embed+` button[name="add"]`, chromedp.ByQuery),
		chromedp.Poll(count("5"), nil, chromedp.WithPollingTimeout(10*time.Second)),
		chromedp.SendKeys(embed+` input[name="q"]`, "interp", chromedp.ByQuery),
		chromedp.Poll(count("1"), nil, chromedp.WithPollingTimeout(10*time.Second)),
		chromedp.Evaluate(`(document.querySelector('`+embed+` ul.books')||{}).innerText || ''`, &list),
	); err != nil {
		t.Fatalf("reading list on the landing: %v\nconsole: %v", err, consoleErrs())
	}
	if strings.TrimSpace(list) != title {
		t.Errorf("list after searching \"interp\" = %q, want only %q", list, title)
	}
}

// TestReadingListRecipe asserts the landing page links to the recipe for the
// app it runs, and that the recipe page shows the app and its source.
func TestReadingListRecipe(t *testing.T) {
	ctx, cancel := newCtx(t)
	defer cancel()
	consoleErrs := captureConsoleErrors(ctx)

	const recipe = "/recipes/apps/reading-list"
	var path, h1, page string
	if err := chromedp.Run(ctx,
		chromedp.Navigate(baseURL()+"/"),
		chromedp.WaitVisible(".hero", chromedp.ByQuery),
		chromedp.Click(`main a[href="`+recipe+`"]`, chromedp.ByQuery),
		chromedp.WaitVisible(`.tinkerdown-embed-lvt[data-embed-path="/apps/reading-list/"] input[name="title"]`, chromedp.ByQuery),
		chromedp.Location(&path),
		chromedp.Text("h1", &h1, chromedp.ByQuery),
		chromedp.Text("body", &page, chromedp.ByQuery),
	); err != nil {
		t.Fatalf("open the recipe from the landing: %v\nconsole: %v", err, consoleErrs())
	}
	if !strings.HasSuffix(path, recipe) {
		t.Errorf("landing link opened %q, want a URL that ends in %q", path, recipe)
	}
	if !strings.Contains(h1, "Reading List") {
		t.Errorf("recipe h1 = %q, want it to contain \"Reading List\"", h1)
	}
	for _, want := range []string{`lvt-mod:debounce="300"`, "func (s State) Shown() []string", "func (c *Controller) Search", "AnonymousAuthenticator{}"} {
		if !strings.Contains(page, want) {
			t.Errorf("recipe page does not show %q from the app's source", want)
		}
	}
}
