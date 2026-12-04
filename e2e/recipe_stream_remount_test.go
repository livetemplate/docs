package e2e

import (
	"fmt"
	"strings"
	"testing"
	"time"

	"github.com/chromedp/chromedp"
)

// TestRecipeServerPushStreamEmbed checks the stream-ticker embed on the
// Server Push recipe: livetemplate.Stream feeds the page's channel of prices,
// so prices appear with no user action. The app's own suite is in
// examples/stream-ticker.
func TestRecipeServerPushStreamEmbed(t *testing.T) {
	ctx, cancel := newCtx(t)
	defer cancel()
	consoleErrs := captureConsoleErrors(ctx)
	ws := recordWSFrames(ctx)

	const embed = `.tinkerdown-embed-lvt[data-embed-path="/apps/stream-ticker/"]`
	if err := chromedp.Run(ctx,
		chromedp.Navigate(baseURL()+"/recipes/server-push"),
		chromedp.WaitVisible(embed+` #prices`, chromedp.ByQuery),
		chromedp.WaitVisible(embed+` tr[data-key="ACME"] .value`, chromedp.ByQuery),
	); err != nil {
		t.Fatalf("no streamed price in the embed: %v\nws frames:\n%s", err, ws.dump())
	}
	if errs := consoleErrs(); len(errs) > 0 {
		t.Errorf("browser console errors on the recipe embed:\n%s", strings.Join(errs, "\n"))
	}
}

// TestRecipePubsubRemountEmbed checks the remount-board embed on the Sync
// recipe: the plain admin form, opened in a second tab, changes the status
// of api, and Remount updates the embed with no reload.
func TestRecipePubsubRemountEmbed(t *testing.T) {
	ctx, cancel := newCtx(t)
	defer cancel()
	consoleErrs := captureConsoleErrors(ctx)
	ws := recordWSFrames(ctx)

	const embed = `.tinkerdown-embed-lvt[data-embed-path="/apps/remount-board/"]`
	statusJS := `document.querySelector('` + embed + ` tr[data-key="api"] .status')?.dataset.status`
	var before string
	if err := chromedp.Run(ctx,
		chromedp.Navigate(baseURL()+"/recipes/pubsub"),
		chromedp.WaitVisible(embed+` tr[data-key="api"] .status`, chromedp.ByQuery),
		chromedp.Sleep(1400*time.Millisecond), // WS connect
		chromedp.Evaluate(statusJS, &before),
	); err != nil {
		t.Fatalf("load recipe / connect embed: %v", err)
	}
	// The stack keeps state between runs, so pick a status that differs.
	want := "down"
	if before == "down" {
		want = "degraded"
	}

	admin, cancelAdmin := chromedp.NewContext(ctx)
	defer cancelAdmin()
	if err := chromedp.Run(admin,
		chromedp.Navigate(baseURL()+"/apps/remount-board/admin"),
		chromedp.SetValue(`#service`, "api", chromedp.ByQuery),
		chromedp.SetValue(`#status`, want, chromedp.ByQuery),
		chromedp.Click(`button[type="submit"]`, chromedp.ByQuery),
		chromedp.WaitVisible(`#saved`, chromedp.ByQuery),
	); err != nil {
		t.Fatalf("admin form: %v", err)
	}

	cond := fmt.Sprintf(`%s === %q`, statusJS, want)
	if err := chromedp.Run(ctx, waitFor(cond)); err != nil {
		t.Fatalf("embed did not show api %s after the admin change: %v\nws frames:\n%s", want, err, ws.dump())
	}
	if errs := consoleErrs(); len(errs) > 0 {
		t.Errorf("browser console errors on the recipe embed:\n%s", strings.Join(errs, "\n"))
	}
}
