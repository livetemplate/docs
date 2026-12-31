package loginrecipe_test

import (
	"context"
	"fmt"
	"testing"
	"time"

	"github.com/chromedp/chromedp"
	e2etest "github.com/livetemplate/lvt/testing"
)

// TestLogin_SignOutReachesTheOtherTab: alice signs out in one tab, and bob signs
// in there. The second tab loads again each time, so it never keeps the name of
// the person before.
func TestLogin_SignOutReachesTheOtherTab(t *testing.T) {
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
	one := newLoginBrowser(t, alloc, "tab 1")
	t.Cleanup(func() {
		if t.Failed() {
			one.dump(t)
		}
	})
	if err := one.login(url, "alice"); err != nil {
		t.Fatal(err)
	}

	second, closeSecond := chromedp.NewContext(one.ctx)
	defer closeSecond()
	two := &loginBrowser{name: "tab 2", ctx: second, console: e2etest.NewConsoleLogger()}
	two.console.Start(second)
	two.ws = e2etest.RecordWSFrames(second)
	t.Cleanup(func() {
		if t.Failed() {
			two.dump(t)
		}
	})
	shows := func(name string) chromedp.Action {
		return e2etest.WaitFor(fmt.Sprintf(`document.body.innerText.includes("Welcome, " + %q)`, name), 10*time.Second)
	}
	if err := chromedp.Run(second, chromedp.Navigate(url), e2etest.WaitForWebSocketReady(15*time.Second), shows("alice")); err != nil {
		t.Fatal(err)
	}

	if err := chromedp.Run(one.ctx,
		chromedp.Click(`button[name="logout"]`, chromedp.ByQuery),
		chromedp.WaitVisible(`#username`, chromedp.ByQuery),
	); err != nil {
		t.Fatal(err)
	}
	if err := chromedp.Run(second,
		chromedp.WaitVisible(`#username`, chromedp.ByQuery),
		e2etest.WaitFor(`!document.body.innerText.includes("alice")`, 10*time.Second),
	); err != nil {
		t.Fatalf("tab 2 after the sign-out: %v", err)
	}

	if err := one.login(url, "bob"); err != nil {
		t.Fatal(err)
	}
	if err := chromedp.Run(second, shows("bob"), e2etest.WaitFor(`!document.body.innerText.includes("alice")`, 10*time.Second)); err != nil {
		t.Fatalf("tab 2 after bob signed in: %v", err)
	}
}
