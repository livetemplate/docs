package patterns_test

import (
	"context"
	"encoding/json"
	"errors"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/chromedp/chromedp"
	"github.com/chromedp/chromedp/kb"
	e2etest "github.com/livetemplate/lvt/testing"
)

// sentActions gives the names of the actions in the messages that the page sent.
func sentActions(t *testing.T, tab *e2etest.Tab) []string {
	t.Helper()
	var names []string
	for _, m := range tab.WS.GetSent() {
		var message struct{ Action string }
		if json.Unmarshal([]byte(m.Data), &message) == nil && message.Action != "" {
			names = append(names, message.Action)
		}
	}
	return names
}

// TestActs drives the patterns about one act of the user and about Change().
// Each checks the messages, because the page alone does not show an action
// that was too much.
func TestActs(t *testing.T) {
	if testing.Short() {
		t.Skip("drives a browser")
	}
	server := e2etest.StartServer(t, e2etest.ServerOptions{Package: "./cmd"})
	t.Cleanup(func() { e2etest.NoServerProblems(t, server.Logs.String()) })
	browser := e2etest.NewBrowser(t)
	open := func(t *testing.T, path string) *e2etest.Tab {
		t.Helper()
		tab := e2etest.OpenTab(t, browser, server.URL+path)
		tab.WaitConnected(t)
		var faults string
		tab.Run(t, "check the UI standards", chromedp.Evaluate(uiStandardsJS, &faults))
		if faults != "" {
			t.Errorf("UI standards: %s", faults)
		}
		t.Cleanup(func() {
			tab.NoConsoleErrors(t)
			if t.Failed() {
				tab.WS.Print()
				t.Logf("page:\n%s\nserver:\n%s", tab.HTML(), server.Logs.String())
			}
		})
		return tab
	}
	// wantActions waits a little longer, so that a second action can arrive too.
	wantActions := func(t *testing.T, tab *e2etest.Tab, want ...string) {
		t.Helper()
		time.Sleep(300 * time.Millisecond)
		if got := sentActions(t, tab); !slices.Equal(got, want) {
			t.Errorf("the page sent %v, want %v", got, want)
		}
		tab.WS.Clear()
	}

	t.Run("Clickable_Row", func(t *testing.T) {
		tab := open(t, "/lists/clickable-row")
		tab.WS.Clear()

		tab.Click(t, `tr[data-key="1"] button[name="delete"]`)
		tab.WaitFor(t, `document.querySelector('tr[data-key="1"]') === null`)
		wantActions(t, tab, "delete")

		tab.Click(t, `tr[data-key="2"] button[name="open"]`)
		tab.WaitText(t, `tr[data-key="2"] p`, "angie@macdowell.org")
		wantActions(t, tab, "open")

		// The right end of the row has no button.
		tab.Run(t, "click beside the buttons", chromedp.Evaluate(`document.querySelector('tr[data-key="3"] td').click()`, nil))
		tab.WaitText(t, `tr[data-key="3"] p`, "fuqua@tarkenton.org")
		wantActions(t, tab, "open")
	})

	t.Run("Pay_Once", func(t *testing.T) {
		tab := open(t, "/forms/pay-once")
		tab.WS.Clear()
		// chromedp.DoubleClick presses the mouse only one time.
		var at struct{ X, Y float64 }
		tab.Run(t, "find Pay", chromedp.Evaluate(`(({x, y, width, height}) => ({X: x + width / 2, Y: y + height / 2}))(document.querySelector('button[name="pay"]').getBoundingClientRect())`, &at))
		tab.Run(t, "double-click on Pay", chromedp.ActionFunc(func(ctx context.Context) error {
			return errors.Join(chromedp.MouseClickXY(at.X, at.Y).Do(ctx), chromedp.MouseClickXY(at.X, at.Y, chromedp.ClickCount(2)).Do(ctx))
		}))
		tab.WaitText(t, `button[name="pay"]`, "Paying…")
		tab.WaitText(t, "#paid", "Paid. Number of payments: 1")
		wantActions(t, tab, "pay")
	})

	t.Run("Autosave", func(t *testing.T) {
		tab := open(t, "/forms/autosave")
		tab.WS.Clear()
		for _, field := range []string{"password", "card", "passport"} {
			tab.Type(t, `input[name="`+field+`"]`, "secret-"+field)
		}
		time.Sleep(500 * time.Millisecond) // longer than the pause of Change()
		wantActions(t, tab)

		tab.Type(t, `input[name="name"]`, "Ann")
		tab.WaitText(t, "#in-change", "name")
		tab.Run(t, "choose a plan", chromedp.Focus(`select[name="plan"]`, chromedp.ByQuery), chromedp.KeyEvent("t"))
		tab.WaitText(t, "#in-change", "plan")
		wantActions(t, tab, "change", "change")

		// A letter in the middle of the text: the answer must not move the cursor.
		tab.Run(t, "put the cursor after A", chromedp.Focus(`input[name="name"]`, chromedp.ByQuery),
			chromedp.Evaluate(`document.querySelector('input[name="name"]').setSelectionRange(1, 1)`, nil))
		tab.Type(t, `input[name="name"]`, "x")
		tab.WaitFor(t, `document.querySelector('input[name="name"]').getAttribute("value") === "Axnn"`)
		tab.WaitValue(t, `(i => i.value + i.selectionStart)(document.querySelector('input[name="name"]'))`, "Axnn2")
		wantActions(t, tab, "change")

		// The attributes come from the server. The browser itself restores only what the user typed.
		tab.Run(t, "reload", chromedp.Reload())
		tab.WaitConnected(t)
		tab.WaitFor(t, `document.querySelector('input[name="name"]').getAttribute("value") === "Axnn"`)
		tab.WaitFor(t, `!!document.querySelector('option[value="team"][selected]')`)
		for _, field := range []string{"password", "card", "passport"} {
			tab.Type(t, `input[name="`+field+`"]`, "secret-"+field)
		}
		tab.WS.Clear()

		tab.Click(t, `button[name="save"]`)
		tab.WaitText(t, "#in-save", "name, plan, password, card")
		for _, m := range tab.WS.GetSent() {
			if strings.Contains(m.Data, "secret-passport") {
				t.Errorf("the value of the data-lvt-redact field left the browser: %s", m.Data)
			}
		}
		wantActions(t, tab, "save")
	})

	t.Run("Custom_Editor", func(t *testing.T) {
		tab := open(t, "/forms/custom-editor")
		const editor = `document.querySelector("[contenteditable]").innerText.trim()`
		tab.Type(t, "[contenteditable]", "one"+kb.Enter+"two")
		// The user types on before the answer comes.
		tab.Run(t, "save and type on", chromedp.Evaluate(`document.querySelector('button[name="save"]').click(); document.querySelector("[contenteditable]").append(" three")`, nil))
		tab.WaitFor(t, `document.querySelector("#saved").textContent.includes("two")`)
		tab.WaitFor(t, editor+`.includes("three")`)

		tab.Click(t, `button[name="save"]`)
		tab.WaitFor(t, `document.querySelector("#saved").textContent.includes("three")`)
		tab.Run(t, "reload", chromedp.Reload())
		tab.WaitFor(t, editor+`.split("\n").length === 2 && `+editor+`.includes("three")`)
	})
}
