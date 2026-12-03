package e2e

import (
	"fmt"
	"strings"
	"testing"
	"time"

	"github.com/chromedp/cdproto/input"
	"github.com/chromedp/chromedp"
)

// focusProbe describes the focused element and its focus ring. An element
// passes when it has a solid outline at least 2px wide that is not
// transparent.
const focusProbe = `(() => {
  const e = document.activeElement;
  if (!e || e === document.body) return '';
  const cs = getComputedStyle(e);
  const cls = (typeof e.className === 'string' && e.className) ? '.' + e.className.trim().split(/\s+/).join('.') : '';
  const alpha = (cs.outlineColor.match(/\d+(\.\d+)?/g) || []).map(Number);
  const solid = cs.outlineStyle === 'solid' && parseFloat(cs.outlineWidth) >= 2 && (alpha.length < 4 || alpha[3] >= 0.9);
  return (solid ? 'ok ' : 'BAD ') + e.tagName.toLowerCase() + cls + ' outline=' + cs.outlineStyle + ' ' + cs.outlineWidth + ' ' + cs.outlineColor;
})()`

// TestFocusRingVisible presses Tab through the start of the landing page and
// of a docs page, in each theme, and checks that every element the keyboard
// reaches shows a solid focus ring. The theme's own ring was a thin shadow at
// half opacity, and the search button had none.
func TestFocusRingVisible(t *testing.T) {
	cases := []struct{ path, theme string }{
		{"/", "light"},
		{"/guides/standard-html-reactivity", "light"},
		{"/guides/standard-html-reactivity", "dark"},
	}
	for _, c := range cases {
		c := c
		t.Run(fmt.Sprintf("%s/%s", slug(c.path), c.theme), func(t *testing.T) {
			ctx, cancel := newCtx(t)
			defer cancel()
			if err := chromedp.Run(ctx,
				chromedp.Navigate(baseURL()+c.path),
				chromedp.WaitReady("body", chromedp.ByQuery),
				chromedp.Sleep(2*time.Second),
				chromedp.Evaluate(`document.documentElement.setAttribute('data-theme', '`+c.theme+`')`, nil),
				chromedp.Sleep(1500*time.Millisecond), // the shell fades colours when the theme changes
			); err != nil {
				t.Fatalf("load %s: %v", c.path, err)
			}

			reached := 0
			seen := map[string]bool{}
			for i := 0; i < 14; i++ {
				var got string
				if err := chromedp.Run(ctx,
					input.DispatchKeyEvent(input.KeyDown).WithKey("Tab").WithCode("Tab").WithWindowsVirtualKeyCode(9),
					input.DispatchKeyEvent(input.KeyUp).WithKey("Tab").WithCode("Tab").WithWindowsVirtualKeyCode(9),
					chromedp.Sleep(600*time.Millisecond), // the ring fades in
					chromedp.Evaluate(focusProbe, &got),
				); err != nil {
					t.Fatalf("tab %d: %v", i, err)
				}
				if got == "" {
					continue
				}
				reached++
				if strings.HasPrefix(got, "BAD ") && !seen[got] {
					seen[got] = true
					t.Errorf("no solid focus ring: %s", strings.TrimPrefix(got, "BAD "))
				}
			}
			if reached < 5 {
				t.Fatalf("Tab reached %d elements, want at least 5: the test did not move focus", reached)
			}
		})
	}
}
