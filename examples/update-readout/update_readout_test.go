package updatereadout

import (
	"context"
	"fmt"
	"strings"
	"testing"
	"time"

	"github.com/chromedp/chromedp"
	e2etest "github.com/livetemplate/lvt/testing"
)

func TestReadout(t *testing.T) {
	rows := firstRows()
	renamed := append([]Row(nil), rows...)
	renamed[1].Name = "Bread!"
	for _, c := range []struct {
		name    string
		to      []Row
		message string
		record  []string
	}{
		{"rename", renamed, `{"tree":{"0":[["u","b",{"1":"Bread!"}]]}}`, []string{"l2 sent: update the row", `a value in row "b" changed`}},
		{"move", append([]Row{rows[3]}, rows[:3]...), `{"tree":{"0":[["o",["d","a","b","c"]]]}}`, []string{"l4 sent: the new order"}},
		{"remove", rows[1:], `{"tree":{"0":[["r","a"]]}}`, []string{"l1 sent: remove the row", `row "a" is not in the new list`}},
		{"nothing", rows, `{"tree":{}}`, []string{"1 slot not sent: equal"}},
	} {
		message, record, err := readout(rows, c.to)
		if err != nil {
			t.Fatal(err)
		}
		if message != c.message {
			t.Errorf("%s: the message is %s, want %s", c.name, message, c.message)
		}
		for _, want := range c.record {
			if !strings.Contains(record, want) {
				t.Errorf("%s: the record does not have %q:\n%s", c.name, want, record)
			}
		}
	}
}

// TestUpdateReadoutE2E clicks in one browser, and looks at the page in a second
// one that has its own cookies.
func TestUpdateReadoutE2E(t *testing.T) {
	serverPort, err := e2etest.GetFreePort()
	if err != nil {
		t.Fatal(err)
	}
	chromePort, err := e2etest.GetFreePort()
	if err != nil {
		t.Fatal(err)
	}
	server := e2etest.StartTestServer(t, "./cmd", serverPort)
	_ = server
	if err := e2etest.StartDockerChrome(t, chromePort); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { e2etest.StopDockerChrome(t, chromePort) })
	alloc, cancelAlloc := chromedp.NewRemoteAllocator(context.Background(), fmt.Sprintf("http://localhost:%d", chromePort))
	defer cancelAlloc()
	open := func(parent context.Context, opts ...chromedp.ContextOption) context.Context {
		t.Helper()
		ctx, cancel := chromedp.NewContext(parent, opts...)
		t.Cleanup(cancel)
		ctx, cancelTime := context.WithTimeout(ctx, 60*time.Second)
		t.Cleanup(cancelTime)
		console := e2etest.NewConsoleLogger()
		console.Start(ctx)
		frames := e2etest.NewWSMessageLogger()
		frames.Start(ctx)
		if err := chromedp.Run(ctx, chromedp.Navigate(e2etest.GetChromeTestURL(serverPort)+"/"), e2etest.WaitForWebSocketReady(20*time.Second)); err != nil {
			t.Fatal(err)
		}
		t.Cleanup(func() {
			if !t.Failed() {
				return
			}
			console.Print()
			frames.PrintLast(20)
			var html string
			_ = chromedp.Run(ctx, chromedp.OuterHTML("html", &html, chromedp.ByQuery))
			t.Logf("the page:\n%s", html)
		})
		return ctx
	}
	one := open(alloc)
	click := func(button, rows, record string) {
		t.Helper()
		if err := chromedp.Run(one,
			chromedp.Click(`button[name="`+button+`"]`, chromedp.ByQuery),
			e2etest.WaitFor(fmt.Sprintf(`[...document.querySelectorAll("#rows li")].map(li => li.textContent).join() === %q && (document.querySelector("#record")?.textContent ?? "").includes(%q)`, rows, record), 10*time.Second),
		); err != nil {
			t.Fatalf("%s: %v", button, err)
		}
	}
	click("rename", "Apples,Bread!,Cheese,Dates", "l2 sent: update the row")
	click("move", "Dates,Apples,Bread!,Cheese", "l4 sent: the new order")
	click("remove", "Apples,Bread!,Cheese", "l1 sent: remove the row")
	click("nothing", "Apples,Bread!,Cheese", "1 slot not sent: equal")

	two := open(one, chromedp.WithNewBrowserContext())
	var records int
	if err := chromedp.Run(two, chromedp.Evaluate(`document.querySelectorAll("#record").length`, &records)); err != nil {
		t.Fatal(err)
	}
	if records != 0 {
		t.Error("another visitor sees the record of the first one")
	}
	click("reset", "Apples,Bread,Cheese,Dates", "")
}
