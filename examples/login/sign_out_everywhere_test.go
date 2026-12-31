package loginrecipe_test

import (
	"context"
	"fmt"
	"slices"
	"testing"
	"time"

	"github.com/chromedp/cdproto/page"
	"github.com/chromedp/chromedp"
	e2etest "github.com/livetemplate/lvt/testing"
)

// recordCloses runs before the page's own scripts and records the code and
// reason of every WebSocket close, so the test can read what the server sent.
// The list also survives a load of the page.
const recordCloses = `window.__closes = JSON.parse(sessionStorage.getItem('closes') || '[]');
const Native = window.WebSocket;
window.WebSocket = function (...args) {
	const ws = new Native(...args);
	ws.addEventListener('close', (e) => {
		window.__closes.push({code: e.code, reason: e.reason});
		sessionStorage.setItem('closes', JSON.stringify(window.__closes));
	});
	return ws;
};
window.WebSocket.prototype = Native.prototype;
Object.assign(window.WebSocket, {CONNECTING: 0, OPEN: 1, CLOSING: 2, CLOSED: 3});`

type wsClose struct {
	Code   int    `json:"code"`
	Reason string `json:"reason"`
}

// loginBrowser is one browser profile with its own cookies. It records
// console output and WebSocket frames for the failure dump.
type loginBrowser struct {
	name    string
	ctx     context.Context
	console *e2etest.ConsoleLogger
	ws      *e2etest.WSMessageLogger
}

func newLoginBrowser(t *testing.T, alloc context.Context, name string) *loginBrowser {
	t.Helper()
	ctx, cancel := chromedp.NewContext(alloc, chromedp.WithNewBrowserContext())
	t.Cleanup(cancel)
	ctx, cancelT := context.WithTimeout(ctx, 90*time.Second)
	t.Cleanup(cancelT)
	b := &loginBrowser{name: name, ctx: ctx, console: e2etest.NewConsoleLogger()}
	b.console.Start(ctx)
	b.ws = e2etest.RecordWSFrames(ctx)
	if err := chromedp.Run(ctx, chromedp.ActionFunc(func(ctx context.Context) error {
		_, err := page.AddScriptToEvaluateOnNewDocument(recordCloses).Do(ctx)
		return err
	})); err != nil {
		t.Fatal(err)
	}
	return b
}

func (b *loginBrowser) dump(t *testing.T) {
	t.Helper()
	t.Logf("=== %s ===", b.name)
	for _, l := range b.console.GetLogs() {
		t.Logf("%s console [%s]: %s", b.name, l.Type, l.Message)
	}
	for _, m := range b.ws.GetMessages() {
		t.Logf("%s ws %s: %s", b.name, m.Direction, m.Data)
	}
	var html string
	if err := chromedp.Run(b.ctx, chromedp.OuterHTML(`body`, &html, chromedp.ByQuery)); err == nil {
		t.Logf("%s rendered HTML:\n%s", b.name, html)
	}
}

// login waits for the client before it types, because the client disables the
// form until its first update.
func (b *loginBrowser) login(url, username string) error {
	return chromedp.Run(b.ctx,
		chromedp.Navigate(url),
		e2etest.WaitForWebSocketReady(15*time.Second),
		chromedp.SendKeys(`#username`, username, chromedp.ByQuery),
		chromedp.SendKeys(`#password`, "secret", chromedp.ByQuery),
		chromedp.Click(`button[name="login"]`, chromedp.ByQuery),
		chromedp.WaitVisible(`button[name="signOutEverywhere"]`, chromedp.ByQuery),
		e2etest.WaitForWebSocketReady(15*time.Second),
	)
}

func (b *loginBrowser) closes() []wsClose {
	var c []wsClose
	_ = chromedp.Run(b.ctx, chromedp.Evaluate(`window.__closes`, &c))
	return c
}

// TestLogin_SignOutEverywhere signs alice in on two browsers and bob on a
// third. Sign out everywhere in alice's first browser closes her second
// browser with reason "signed out", and that browser loads the login form by
// itself. It is still signed out after a reload. Bob stays signed in.
func TestLogin_SignOutEverywhere(t *testing.T) {
	if testing.Short() {
		t.Skip("Skipping E2E test in short mode")
	}
	port, cleanup := startServer(t)
	defer cleanup()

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

	url := e2etest.GetChromeTestURL(port)
	alice1 := newLoginBrowser(t, alloc, "alice1")
	alice2 := newLoginBrowser(t, alloc, "alice2")
	bob := newLoginBrowser(t, alloc, "bob")
	t.Cleanup(func() {
		if t.Failed() {
			alice1.dump(t)
			alice2.dump(t)
			bob.dump(t)
		}
	})
	for _, b := range []struct {
		br   *loginBrowser
		user string
	}{{alice1, "alice"}, {alice2, "alice"}, {bob, "bob"}} {
		if err := b.br.login(url, b.user); err != nil {
			t.Fatalf("%s login: %v", b.br.name, err)
		}
	}

	if err := chromedp.Run(alice1.ctx,
		chromedp.Click(`button[name="signOutEverywhere"]`, chromedp.ByQuery),
		chromedp.WaitVisible(`#username`, chromedp.ByQuery),
	); err != nil {
		t.Fatalf("alice1 did not return to the login form: %v", err)
	}

	if err := chromedp.Run(alice2.ctx, chromedp.WaitVisible(`#username`, chromedp.ByQuery)); err != nil {
		t.Fatalf("alice2 still shows the dashboard: %v", err)
	}
	if c := alice2.closes(); !slices.Contains(c, wsClose{4000, "signed out"}) {
		t.Errorf("alice2 closes = %+v, want 4000 %q", c, "signed out")
	}
	if err := chromedp.Run(alice2.ctx, chromedp.Reload(), chromedp.WaitVisible(`#username`, chromedp.ByQuery)); err != nil {
		t.Fatalf("alice2 is signed in again after a reload: %v", err)
	}

	if c := bob.closes(); slices.Contains(c, wsClose{4000, "signed out"}) {
		t.Errorf("bob's connection was closed: %+v", c)
	}
	if err := chromedp.Run(bob.ctx, chromedp.Reload(), chromedp.WaitVisible(`button[name="signOutEverywhere"]`, chromedp.ByQuery)); err != nil {
		t.Errorf("bob is signed out after a reload: %v", err)
	}
}
