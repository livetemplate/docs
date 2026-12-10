package e2e

import (
	"testing"
	"time"

	"github.com/chromedp/cdproto/emulation"
	"github.com/chromedp/chromedp"
)

// phoneCodePages lists the pages whose code blocks must fit a phone screen
// with no sideways scroll.
var phoneCodePages = []string{
	"/recipes/pocketbase",
}

type wideCodeBlock struct {
	FirstLine   string `json:"firstLine"`
	LongestLine string `json:"longestLine"`
	FitColumns  int    `json:"fitColumns"`
}

// wideCodeBlocksJS returns each pre whose content is wider than its box,
// with the longest line and the number of columns that fit.
const wideCodeBlocksJS = `(() => {
	const out = [];
	for (const pre of document.querySelectorAll('pre')) {
		if (pre.scrollWidth <= pre.clientWidth + 1) continue;
		const probe = document.createElement('span');
		probe.textContent = 'x'.repeat(100);
		(pre.querySelector('code') || pre).appendChild(probe);
		const charWidth = probe.getBoundingClientRect().width / 100;
		probe.remove();
		const style = getComputedStyle(pre);
		const inner = pre.clientWidth - parseFloat(style.paddingLeft) - parseFloat(style.paddingRight);
		const lines = pre.textContent.split('\n');
		const longest = lines.reduce((a, b) => (b.length > a.length ? b : a), '');
		out.push({
			firstLine: lines.find((l) => l.trim() !== '') || '',
			longestLine: longest,
			fitColumns: Math.floor(inner / charWidth),
		});
	}
	return out;
})()`

// TestRecipeCodeFitsPhone asserts that no code block on a recipe page is
// wider than its box at a phone width of 390 pixels.
func TestRecipeCodeFitsPhone(t *testing.T) {
	for _, path := range phoneCodePages {
		t.Run(slug(path), func(t *testing.T) {
			ctx, cancel := newCtx(t)
			defer cancel()

			var (
				clientWidth int64
				preCount    int
				wide        []wideCodeBlock
			)
			err := chromedp.Run(ctx,
				emulation.SetDeviceMetricsOverride(390, 844, 1.0, true),
				chromedp.Navigate(baseURL()+path),
				chromedp.WaitReady("pre", chromedp.ByQuery),
				chromedp.Sleep(800*time.Millisecond),
				chromedp.Evaluate(`document.documentElement.clientWidth`, &clientWidth),
				chromedp.Evaluate(`document.querySelectorAll('pre').length`, &preCount),
				chromedp.Evaluate(wideCodeBlocksJS, &wide),
			)
			if err != nil {
				t.Fatalf("navigate %s: %v", path, err)
			}
			if clientWidth != 390 {
				t.Errorf("clientWidth = %d, want 390 (viewport emulation drifted)", clientWidth)
			}
			if preCount == 0 {
				t.Fatalf("%s has no pre element, so the test measured nothing", path)
			}
			for _, b := range wide {
				t.Errorf("code block starting %q is %d columns wide, and %d fit at 390px. Longest line: %q",
					b.FirstLine, len([]rune(b.LongestLine)), b.FitColumns, b.LongestLine)
			}
		})
	}
}
