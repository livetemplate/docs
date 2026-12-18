// Verifies the greet apps the site runs. The landing page embeds one app, the
// reading list (see reading_list_test.go). The greet apps are tested here on
// their own URLs, or on the docs page that embeds them. They mix plain HTTP,
// JS-enhanced form submits and live-session WebSocket updates.
//
// Run locally against the live preview:
//
//	E2E_BASE_URL=http://localhost:8084 go test ./e2e -run TestSpine
package e2e

import (
	"context"
	"fmt"
	"os"
	"strings"
	"testing"
	"time"

	"github.com/chromedp/cdproto/emulation"
	"github.com/chromedp/cdproto/network"
	"github.com/chromedp/chromedp"
)

// spineEmbeds are the embed-lvt mounts on the landing, in scroll order.
var spineEmbeds = []string{
	"/apps/reading-list/",
}

// TestSpineEmbedsMount asserts each landing demo is present in the DOM and
// server-side inlined (its search box rendered), with no page console errors.
func TestSpineEmbedsMount(t *testing.T) {
	ctx, cancel := newCtx(t)
	defer cancel()
	consoleErrs := captureConsoleErrors(ctx)

	if err := chromedp.Run(ctx,
		chromedp.Navigate(baseURL()+"/"),
		chromedp.WaitVisible(".hero", chromedp.ByQuery),
		chromedp.Sleep(3*time.Second), // allow every embed to mount
	); err != nil {
		t.Fatalf("navigate: %v\nconsole: %v", err, consoleErrs())
	}

	for _, path := range spineEmbeds {
		var present, inlined bool
		js := `(() => {
			const els = [...document.querySelectorAll('.tinkerdown-embed-lvt[data-embed-path="` + path + `"]')];
			return [els.length > 0, els.some(m => m.querySelector('input[name=q]') != null)];
		})()`
		var res []bool
		if err := chromedp.Run(ctx, chromedp.Evaluate(js, &res)); err != nil {
			t.Fatalf("eval %s: %v", path, err)
		}
		if len(res) == 2 {
			present, inlined = res[0], res[1]
		}
		if !present {
			t.Errorf("embed %s not present on landing", path)
		} else if !inlined {
			t.Errorf("embed %s present but did not inline (no search box); console: %v", path, consoleErrs())
		}
	}

	for _, e := range consoleErrs() {
		low := strings.ToLower(e)
		if strings.Contains(low, "content security policy") || strings.Contains(low, "failed to load") {
			t.Errorf("page console error: %s", e)
		}
	}
}

// TestSpineValidation exercises step 2's server-side path: typing the reserved
// name "admin" passes the browser's HTML checks but is rejected by a server
// FieldError that renders inline. (The empty case is enforced client-side by
// the input's `required` attribute, so the browser blocks it before any
// round-trip — that's the client half of the both-sides story.)
func TestSpineValidation(t *testing.T) {
	ctx, cancel := newCtx(t)
	defer cancel()

	var headline, errText, ariaInvalid string
	if err := chromedp.Run(ctx,
		chromedp.Navigate(baseURL()+"/apps/greet-validate/"),
		chromedp.WaitVisible(`input[name="name"]`, chromedp.ByQuery),
		waitClientReady(),
		chromedp.SendKeys(`input[name="name"]`, "admin", chromedp.ByQuery),
		chromedp.Click(`button[name="greet"]`, chromedp.ByQuery),
		// The server answered once the field error shows or the greeting changes.
		waitFor(`!!((document.querySelector('form small')||{}).innerText||'').trim() || !document.querySelector('h1').innerText.includes('there')`),
		chromedp.Text(`h1`, &headline, chromedp.ByQuery),
		chromedp.Evaluate(`(document.querySelector('form small')||{}).innerText||''`, &errText),
		chromedp.Evaluate(`(document.querySelector('input[name="name"]')||{}).getAttribute?.('aria-invalid')||''`, &ariaInvalid),
	); err != nil {
		t.Fatalf("validate run: %v", err)
	}

	if !strings.Contains(headline, "there") {
		t.Errorf("headline = %q, want unchanged greeting (Hello, there) on validation error", headline)
	}
	if !strings.Contains(strings.ToLower(errText), "reserved") {
		t.Errorf("error text = %q, want the server FieldError about a reserved name", errText)
	}
	if ariaInvalid != "true" {
		t.Errorf("aria-invalid = %q, want \"true\" on the errored field", ariaInvalid)
	}
}

// NOTE: the "loading spinner stuck on a no-diff repeat click" regression is
// owned by the client repo's unit test (tests/loading-lifecycle-empty-diff),
// since the fix lives in @livetemplate/client and reaches the landing only
// once that client is released and re-vendored into tinkerdown. A landing-side
// e2e guard belongs here after that ships.

// TestSpineAsyncEmbed exercises the server-owned loading demo on the
// server-push recipe page, which embeds it. The panel mounts
// greet-async, so the pending state comes from {{.lvt.Pending}} and clears on
// the completion render Async schedules — there is no second action involved.
// It must leave the pending state, clear aria-busy and disabled, and render the
// final greeting.
func TestSpineAsyncEmbed(t *testing.T) {
	ctx, cancel := newCtx(t)
	defer cancel()

	const (
		path = `/apps/greet-async/`
		name = "Ada"
	)
	sel := `.tinkerdown-embed-lvt[data-embed-path="` + path + `"]`

	var headline, button, disabled, busy string
	if err := chromedp.Run(ctx,
		chromedp.Navigate(baseURL()+"/recipes/server-push"),
		chromedp.WaitVisible(sel, chromedp.ByQuery),
		chromedp.ScrollIntoView(sel, chromedp.ByQuery),
		chromedp.Sleep(1500*time.Millisecond),
		chromedp.SendKeys(sel+` input[name="name"]`, name, chromedp.ByQuery),
		chromedp.Click(sel+` button`, chromedp.ByQuery),
		chromedp.Sleep(3*time.Second),
		chromedp.Text(sel+` h1`, &headline, chromedp.ByQuery),
		chromedp.Text(sel+` button`, &button, chromedp.ByQuery),
		chromedp.Evaluate(`document.querySelector(`+"`"+sel+` button`+"`"+`)?.getAttribute('disabled') || ''`, &disabled),
		chromedp.Evaluate(`document.querySelector(`+"`"+sel+` button`+"`"+`)?.getAttribute('aria-busy') || ''`, &busy),
	); err != nil {
		t.Fatalf("step 4 async loading run: %v", err)
	}
	if !strings.Contains(headline, name) {
		t.Errorf("headline = %q, want %q after the server-owned loading demo finishes", headline, name)
	}
	if disabled != "" {
		t.Errorf("disabled = %q, want cleared after the Async completion render", disabled)
	}
	if busy != "" {
		t.Errorf("aria-busy = %q, want cleared after the Async completion render", busy)
	}
	if button != "Say hi" {
		t.Errorf("button = %q, want \"Say hi\" after loading clears", button)
	}
}

// TestSpineNoJSFormPost is the heart of step 4's "show, don't tell": it runs a
// real browser with JavaScript EXECUTION DISABLED, so the greet-nojs client
// can't intercept the form. Submitting therefore does a plain HTTP POST; the
// server replies 303 (POST-Redirect-GET) and the followed GET must still greet
// the typed name — proving the no-JS transport genuinely round-trips (the
// per-session name store survives it, and cmd/site rewrites the redirect back
// under the mount so it doesn't bounce to the site root).
func TestSpineNoJSFormPost(t *testing.T) {
	ctx, cancel := newCtx(t)
	defer cancel()

	const name = "Nomad"
	var headline string
	if err := chromedp.Run(ctx,
		emulation.SetScriptExecutionDisabled(true), // the whole point: no client JS
		chromedp.Navigate(baseURL()+"/apps/greet-nojs/"),
		chromedp.WaitVisible(`input[name="name"]`, chromedp.ByQuery),
		chromedp.SendKeys(`input[name="name"]`, name, chromedp.ByQuery),
		chromedp.Click(`button[name="greet"]`, chromedp.ByQuery), // native form submit
		chromedp.Sleep(1500*time.Millisecond),                    // POST -> 303 -> GET render
		chromedp.Text(`h1`, &headline, chromedp.ByQuery),
	); err != nil {
		t.Fatalf("no-JS run: %v", err)
	}
	if !strings.Contains(headline, name) {
		t.Errorf("no-JS headline = %q, want %q after a plain form POST with JavaScript disabled", headline, name)
	}
}

// TestSpineSelfTopicSync exercises step 5: two tabs of the SAME session (one
// browser context → one cookie/group) are both open, then a greeting in tab A
// updates tab B's headline live over the self-topic — no reload. This is the
// "your tabs" claim, and it requires a shared session group, which two on-page
// embeds do NOT have (see TestSpineCrossUserWall for that separate case).
func TestSpineSelfTopicSync(t *testing.T) {
	ctxA, cancel := newCtx(t)
	defer cancel()
	url := baseURL() + "/apps/greet-wall/"

	if err := chromedp.Run(ctxA,
		chromedp.Navigate(url),
		chromedp.WaitVisible(`input[name="name"]`, chromedp.ByQuery),
		chromedp.Sleep(1400*time.Millisecond), // WS connect
	); err != nil {
		t.Fatalf("tab A connect: %v", err)
	}

	// Second tab in the same browser → same group. Stays open before the greet.
	tabB, cancelB := newTab(t, ctxA)
	defer cancelB()
	if err := chromedp.Run(tabB,
		chromedp.Navigate(url),
		chromedp.WaitVisible(`h1`, chromedp.ByQuery),
		chromedp.Sleep(1400*time.Millisecond),
	); err != nil {
		t.Fatalf("tab B connect: %v", err)
	}

	if err := chromedp.Run(ctxA,
		chromedp.SendKeys(`input[name="name"]`, "Tabby", chromedp.ByQuery),
		chromedp.Click(`button[name="greet"]`, chromedp.ByQuery),
		chromedp.Sleep(1600*time.Millisecond),
	); err != nil {
		t.Fatalf("tab A greet: %v", err)
	}

	var headlineA, headlineB string
	if err := chromedp.Run(ctxA, chromedp.Text(`h1`, &headlineA, chromedp.ByQuery)); err != nil {
		t.Fatalf("read tab A: %v", err)
	}
	if err := chromedp.Run(tabB, chromedp.Text(`h1`, &headlineB, chromedp.ByQuery)); err != nil {
		t.Fatalf("read tab B: %v", err)
	}
	if !strings.Contains(headlineA, "Tabby") {
		t.Errorf("tab A headline = %q, want it to greet Tabby", headlineA)
	}
	if !strings.Contains(headlineB, "Tabby") {
		t.Errorf("tab B headline = %q, want LIVE self-topic sync to Tabby (no reload)", headlineB)
	}
}

// TestSpineCrossUserWall opens the guestbook in two separate browsers, which
// are two sessions and stand in for two people. A greeting typed in one
// appears on the other's shared wall without a reload. Headlines stay
// independent: the self-topic does not bridge separate sessions.
func TestSpineCrossUserWall(t *testing.T) {
	ctxA, cancelA := newCtx(t)
	defer cancelA()
	ctxB, cancelB := newCtx(t)
	defer cancelB()

	// The wall keeps its greetings, so a fixed name could be one from an earlier run.
	name := fmt.Sprintf("Crosby%d", time.Now().UnixMilli())
	url := baseURL() + "/apps/greet-wall/"
	for label, ctx := range map[string]context.Context{"A": ctxA, "B": ctxB} {
		frames := recordWSFrames(ctx)
		defer func() {
			if t.Failed() {
				var html string
				_ = chromedp.Run(ctx, chromedp.OuterHTML("html", &html, chromedp.ByQuery))
				t.Logf("visitor %s\nWebSocket:\n%sHTML:\n%s", label, frames.dump(), html)
			}
		}()
		if err := chromedp.Run(ctx,
			network.Enable(),
			chromedp.Navigate(url),
			chromedp.WaitVisible(`input[name="name"]`, chromedp.ByQuery),
			waitClientReady(),
		); err != nil {
			t.Fatalf("visitor %s connect: %v", label, err)
		}
	}

	if err := chromedp.Run(ctxA,
		chromedp.SendKeys(`input[name="name"]`, name, chromedp.ByQuery),
		chromedp.Click(`button[name="greet"]`, chromedp.ByQuery),
	); err != nil {
		t.Fatalf("visitor A greet: %v", err)
	}

	wallJS := `(document.querySelector('ul.wall')||{}).innerText || ''`
	var otherWall, otherHeadline string
	if err := chromedp.Run(ctxB,
		chromedp.Poll(`((document.querySelector('ul.wall')||{}).innerText || '').includes('`+name+`')`, nil,
			chromedp.WithPollingTimeout(15*time.Second)),
		chromedp.Evaluate(wallJS, &otherWall),
		chromedp.Text(`h1`, &otherHeadline, chromedp.ByQuery),
	); err != nil {
		_ = chromedp.Run(ctxB, chromedp.Evaluate(wallJS, &otherWall))
		t.Fatalf("visitor B wall = %q, want %q to arrive from visitor A (shared-topic broadcast): %v", otherWall, name, err)
	}
	if strings.Contains(otherHeadline, name) {
		t.Errorf("visitor B headline = %q, want it unchanged: the headline belongs to one session", otherHeadline)
	}
}

// TestSpineServerPush checks the guestbook's server push. With no user action,
// the server's heartbeat fills an in-place ".from-server" slot, and it does
// NOT append rows to the shared wall (server lines used to pile up and crowd
// out real greetings). The stack under test must run a fast heartbeat
// (GREET_WALL_SERVER_INTERVAL); the Makefile e2e targets and the CI docker run
// set it so this never silently idles.
func TestSpineServerPush(t *testing.T) {
	ctx, cancel := newCtx(t)
	defer cancel()

	if err := chromedp.Run(ctx,
		chromedp.Navigate(baseURL()+"/apps/greet-wall/"),
		chromedp.WaitVisible(`input[name="name"]`, chromedp.ByQuery),
		chromedp.Sleep(1400*time.Millisecond), // WS connect
	); err != nil {
		t.Fatalf("connect: %v", err)
	}

	// Poll the in-place slot, with no user action of any kind.
	serverJS := `((document.querySelector('.from-server'))||{}).innerText || ''`
	deadline := time.Now().Add(serverPushTimeout())
	var serverLine string
	for time.Now().Before(deadline) {
		if err := chromedp.Run(ctx, chromedp.Evaluate(serverJS, &serverLine)); err != nil {
			t.Fatalf("read server slot: %v", err)
		}
		if strings.Contains(serverLine, "the server said hi") {
			break
		}
		time.Sleep(500 * time.Millisecond)
	}
	if !strings.Contains(serverLine, "the server said hi") {
		t.Fatalf("server slot = %q, want a server-initiated 'the server said hi at …' within %v "+
			"(is GREET_WALL_SERVER_INTERVAL set fast on the stack under test?)", serverLine, serverPushTimeout())
	}

	// The wall must stay free of server rows.
	var wallText string
	if err := chromedp.Run(ctx, chromedp.Evaluate(
		`((document.querySelector('ul.wall'))||{}).innerText || ''`, &wallText),
	); err != nil {
		t.Fatalf("read wall: %v", err)
	}
	if strings.Contains(wallText, "the server") {
		t.Errorf("wall contains a server line:\n%s\nserver pushes must replace the in-place slot, not append to the wall", wallText)
	}
}

// serverPushTimeout bounds how long TestSpineServerPush waits for a heartbeat,
// derived from the same GREET_WALL_SERVER_INTERVAL the app reads so a fast
// harness tick keeps the test quick while a default stack still passes.
func serverPushTimeout() time.Duration {
	interval := 30 * time.Second
	if v := os.Getenv("GREET_WALL_SERVER_INTERVAL"); v != "" {
		if d, err := time.ParseDuration(v); err == nil && d > 0 {
			interval = d
		}
	}
	return interval*2 + 4*time.Second
}

// newTab opens a second tab in the same browser as parent (shared cookies).
func newTab(t *testing.T, parent context.Context) (context.Context, context.CancelFunc) {
	t.Helper()
	ctx, cancel := chromedp.NewContext(parent)
	tctx, tcancel := context.WithTimeout(ctx, 30*time.Second)
	serveCDN(t, tctx)
	return tctx, func() { tcancel(); cancel() }
}
