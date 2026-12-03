// The calm theme's acceptance criteria (issue #133), as assertions.
//
// These are deliberately separate from responsive_test.go. That file owns
// 1280/768/393 and a different question — whether the page survives a phone.
// This one owns the two widths the design was drawn against, 924px and 1440px,
// and the three rules the design states as absolutes:
//
//   - the page never scrolls sideways; a wide code block scrolls inside itself
//   - no text below 11.5px
//   - text has the WCAG AA contrast ratio against the surface it sits on: 4.5,
//     or 3 for large text. This holds in the light theme and in the dark
//     theme, on the page and on the dark code panel alike
//
// The last two are measured, not eyeballed, because the shipped theme sizes
// most chrome in rem against a root that tinkerdown pins to 87.5% — three
// elements were already under the floor before this theme landed, and nothing
// but a computed-style read would have caught them.
//
// Run locally against a container or a tinkerdown serve of content/:
//
//	E2E_BASE_URL=http://127.0.0.1:8080 go test ./e2e -run TestCalmTheme
package e2e

import (
	"encoding/json"
	"fmt"
	"strings"
	"testing"
	"time"

	"github.com/chromedp/cdproto/emulation"
	"github.com/chromedp/chromedp"
)

// calmPages covers the landing plus one page of each archetype: A (docs
// article), B (section index) and C (reference entry).
var calmPages = []string{
	"/",
	"/getting-started/introduction",
	"/recipes/",
	"/reference/api",
}

// calmWidths are the two the design specifies. 924 is the interesting one: it
// is below the landing's 1100px breakpoint, where its two-column rows stack, and narrow enough that a code
// block sized for a wider measure pushes the document wide.
var calmWidths = []int64{924, 1440}

// calmScopes are the containers the design owns. Scoping matters: a
// document-wide scan also picks up chrome this issue does not govern, and a
// test that cannot be made to pass gets weakened rather than fixed.
const calmScopes = `['.content-wrapper','nav.breadcrumbs','#tinkerdown-sidebar','.page-nav',
                     '.page-edit-link','.page-source-meta','.doc','.rail','header.site','footer.site']`

type calmOffender struct {
	ID    string  `json:"id"`
	Size  float64 `json:"size"`
	Color string  `json:"color"`
}

type calmReport struct {
	ScrollWidth float64        `json:"scrollWidth"`
	ClientWidth float64        `json:"clientWidth"`
	TooSmall    []calmOffender `json:"tooSmall"`
	TooLight    []calmOffender `json:"tooLight"`
	PreOverflow []string       `json:"preOverflow"`
}

// calmProbe walks every visible text-bearing element in the design-owned
// chrome and reports the ones that break a rule, plus any <pre> wide enough to
// overflow that is not set to scroll.
const calmProbe = `(() => {
  // WCAG relative luminance, measured from the computed colour. Contrast is
  // taken against the nearest ancestor that paints a background, so small
  // text on the dark code panel is held to the same ratio as small text on
  // the light page.
  const lum = c => {
    const m = c.match(/\d+(\.\d+)?/g); if (!m) return 1;
    const [r,g,b] = m.slice(0,3).map(v => { v = v/255; return v <= 0.03928 ? v/12.92 : Math.pow((v+0.055)/1.055, 2.4) });
    return 0.2126*r + 0.7152*g + 0.0722*b;
  };
  const opaque = c => { const m = c.match(/\d+(\.\d+)?/g); return m && (m.length < 4 || parseFloat(m[3]) > 0.5) };
  const surface = e => {
    // A diagram label sits on its node's shape, which is an SVG fill, not a
    // CSS background.
    const node = e.closest('g.node');
    const shape = node && node.querySelector('rect, polygon, path, circle');
    if (shape && opaque(getComputedStyle(shape).fill)) return getComputedStyle(shape).fill;
    for (let n = e; n; n = n.parentElement) {
      const bg = getComputedStyle(n).backgroundColor;
      if (opaque(bg)) return bg;
    }
    return 'rgb(255, 255, 255)';
  };
  const contrast = (a, b) => { const [hi, lo] = [lum(a), lum(b)].sort((x, y) => y - x); return (hi + 0.05) / (lo + 0.05) };
  const MIN_CONTRAST = 4.5;
  const tooSmall = [], tooLight = [];
  for (const sel of ` + calmScopes + `) {
    const root = document.querySelector(sel); if (!root) continue;
    for (const e of [root, ...root.querySelectorAll('*')]) {
      const cs = getComputedStyle(e);
      if (cs.display === 'none' || cs.visibility === 'hidden') continue;
      if (!e.getClientRects().length) continue;
      // Only elements holding their own text: an element's font-size is
      // irrelevant if every character in it belongs to a child.
      if (![...e.childNodes].some(n => n.nodeType === 3 && n.textContent.trim())) continue;
      const size = parseFloat(cs.fontSize);
      const cls = (e.className && typeof e.className === 'string') ? '.' + e.className.trim().split(/\s+/).join('.') : '';
      const id = e.tagName.toLowerCase() + cls;
      if (size < 11.5) tooSmall.push({ id, size, color: cs.color });
      // WCAG calls text large at 24px, or at 18.66px when it is bold.
      const large = size >= 24 || (size >= 18.66 && parseInt(cs.fontWeight) >= 700);
      if (contrast(cs.color, surface(e)) < (large ? 3 : MIN_CONTRAST)) tooLight.push({ id, size, color: cs.color + ' on ' + surface(e) });
    }
  }
  const preOverflow = [...document.querySelectorAll('pre')].filter(p => {
    const ox = getComputedStyle(p).overflowX;
    return p.scrollWidth > p.clientWidth + 1 && ox !== 'auto' && ox !== 'scroll';
  }).map(p => p.className || 'pre');
  const uniq = a => [...new Map(a.map(x => [x.id + ':' + x.size, x])).values()];
  return JSON.stringify({
    scrollWidth: document.documentElement.scrollWidth,
    clientWidth: document.documentElement.clientWidth,
    tooSmall: uniq(tooSmall), tooLight: uniq(tooLight), preOverflow,
  });
})()`

// calmThemes lists the themes a page is measured in. The landing page has no
// theme toggle and stays light. Every docs page has both.
func calmThemes(path string) []string {
	if path == "/" {
		return []string{"light"}
	}
	return []string{"light", "dark"}
}

// setThemeJS switches the docs shell to a theme with every transition turned
// off. The shell fades colours when the theme changes, and a headless browser
// that is not painting frames does not advance the fade: a computed style read
// after any wait still returned the old theme's colours in CI.
func setThemeJS(theme string) string {
	return `(() => {
		const s = document.createElement('style');
		s.textContent = '*, *::before, *::after { transition: none !important; animation: none !important }';
		document.head.appendChild(s);
		document.documentElement.setAttribute('data-theme', '` + theme + `');
	})()`
}

func TestCalmThemeAcceptance(t *testing.T) {
	for _, width := range calmWidths {
		for _, path := range calmPages {
			width, path := width, path
			for _, theme := range calmThemes(path) {
				theme := theme
				t.Run(fmt.Sprintf("%d/%s/%s", width, slug(path), theme), func(t *testing.T) {
					ctx, cancel := newCtx(t)
					defer cancel()

					var raw string
					if err := chromedp.Run(ctx,
						emulation.SetDeviceMetricsOverride(width, 900, 1.0, false),
						chromedp.Navigate(baseURL()+path),
						chromedp.WaitReady("body", chromedp.ByQuery),
						// The probe reads fonts, so wait for the site stylesheet and
						// its web fonts before measuring.
						waitFor(`getComputedStyle(document.body).fontFamily.includes('Go') && document.fonts.status === 'loaded'`),
						// The landing's live embeds mount and grow after load; measuring
						// before they settle reads a page that never existed.
						chromedp.Sleep(2500*time.Millisecond),
						chromedp.Evaluate(setThemeJS(theme), nil),
						chromedp.Sleep(300*time.Millisecond),
						chromedp.Evaluate(calmProbe, &raw),
					); err != nil {
						t.Fatalf("probe %s @ %dpx: %v", path, width, err)
					}

					var r calmReport
					if err := json.Unmarshal([]byte(raw), &r); err != nil {
						t.Fatalf("decode probe result for %s @ %dpx: %v\n%s", path, width, err, raw)
					}

					if r.ClientWidth != float64(width) {
						t.Fatalf("clientWidth = %.0f, want %d (viewport emulation drifted)", r.ClientWidth, width)
					}
					// The +1 absorbs sub-pixel rounding, matching responsive_test.go.
					if r.ScrollWidth > r.ClientWidth+1 {
						t.Errorf("documentElement.scrollWidth = %.0f > clientWidth %.0f — the page scrolls sideways. "+
							"Usual cause: a grid track declared 1fr instead of minmax(0,1fr), so a long "+
							"monospace line sets the track's min-content width.", r.ScrollWidth, r.ClientWidth)
					}
					for _, o := range r.TooSmall {
						t.Errorf("%s is %.2fpx — below the 11.5px floor. Set it in px: the shipped theme "+
							"sizes chrome in rem against a 14px root, so a rem value that looks fine is not.", o.ID, o.Size)
					}
					for _, o := range r.TooLight {
						t.Errorf("%s is %.2fpx in %s — text needs a contrast ratio of 4.5 against its "+
							"surface, or 3 when it is large.", o.ID, o.Size, o.Color)
					}
					for _, p := range r.PreOverflow {
						t.Errorf("<pre class=%q> is wider than its box but does not scroll — "+
							"a code block has to scroll inside itself, not widen the page.", p)
					}
				})
			}
		}
	}
}

// TestCalmThemeGopherIsVendored guards the one asset rule in the issue: the
// design prototype hotlinked the gopher from raw.githubusercontent.com, which
// CSP img-src 'self' would block and which makes the page depend on GitHub.
func TestCalmThemeGopherIsVendored(t *testing.T) {
	ctx, cancel := newCtx(t)
	defer cancel()

	var srcs []string
	var attribution string
	if err := chromedp.Run(ctx,
		chromedp.Navigate(baseURL()+"/"),
		chromedp.WaitReady("body", chromedp.ByQuery),
		chromedp.Evaluate(`[...document.images].map(i => i.getAttribute('src'))`, &srcs),
		chromedp.Evaluate(`(document.querySelector('footer.site .attrib')||{}).innerText || ''`, &attribution),
	); err != nil {
		t.Fatalf("load landing: %v", err)
	}

	var gopher string
	for _, s := range srcs {
		if strings.HasSuffix(s, ".svg") {
			gopher = s
		}
		if strings.Contains(s, "raw.githubusercontent.com") {
			t.Errorf("image %q is hotlinked from GitHub — vendor it into content/assets/", s)
		}
	}
	if gopher == "" {
		t.Fatalf("no SVG image on the landing; images = %v", srcs)
	}
	if !strings.Contains(gopher, "/assets/") {
		t.Errorf("gopher src = %q, want it served from /assets/", gopher)
	}
	// CC BY 3.0 requires attribution to travel with the artwork.
	for _, want := range []string{"Renée French", "Takuya Ueda", "CC BY 3.0"} {
		if !strings.Contains(attribution, want) {
			t.Errorf("footer attribution is missing %q (got %q)", want, attribution)
		}
	}
}
