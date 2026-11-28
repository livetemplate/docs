// Verifies that every in-site link with a #fragment lands on an element that
// exists. tinkerdown validate doesn't check anchors, so renaming a heading
// (which changes its generated id) used to break links silently, including
// links from mirrored pages this repo can't edit.
//
// Links are read from content/**/*.md on disk; ids are read from the rendered
// page, because tinkerdown generates them.
//
//	E2E_BASE_URL=http://127.0.0.1:8084 go test ./e2e -run TestAnchors
package e2e

import (
	"bufio"
	"context"
	"fmt"
	"maps"
	"net/url"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/chromedp/chromedp"
)

// anchorLink is one link with a fragment, found in a content file.
type anchorLink struct {
	src  string // content-relative file:line, for the failure message
	page string // site path of the target page, e.g. "/reference/api"
	frag string // the fragment, without '#'
}

// knownBroken lists fragment links that are broken in a mirrored page, which
// this repo can't edit. Each value names the upstream file to fix. They are
// logged, not failed; an entry whose anchor starts resolving fails the test so
// the list can't go stale.
var knownBroken = map[string]string{
	"/reference/session#connection-registry": "livetemplate docs/references/session.md: the heading ### ConnectionRegistry renders as #connectionregistry",
}

// linkREs match a Markdown link target and an HTML href.
var linkREs = []*regexp.Regexp{
	regexp.MustCompile(`\]\(([^)\s]+)\)`),
	regexp.MustCompile(`href="([^"]+)"`),
}

// sitePath maps a content file to the URL tinkerdown serves it at:
// content/index.md -> "/", content/a/index.md -> "/a/", content/a/b.md -> "/a/b".
// It is the inverse of destFor in cmd/sync; keep the two in step.
func sitePath(rel string) string {
	rel = filepath.ToSlash(strings.TrimSuffix(rel, ".md"))
	switch {
	case rel == "index":
		return "/"
	case strings.HasSuffix(rel, "/index"):
		return "/" + strings.TrimSuffix(rel, "index")
	default:
		return "/" + rel
	}
}

// collectAnchorLinks walks dir and returns every in-site link that carries a
// fragment. Fenced code blocks are skipped: links there are example text.
func collectAnchorLinks(t *testing.T, dir string) []anchorLink {
	t.Helper()
	var links []anchorLink
	err := filepath.WalkDir(dir, func(path string, d os.DirEntry, err error) error {
		if err != nil || d.IsDir() || !strings.HasSuffix(path, ".md") {
			return err
		}
		rel, _ := filepath.Rel(dir, path)
		base, _ := url.Parse(sitePath(rel))
		f, err := os.Open(path)
		if err != nil {
			return err
		}
		defer f.Close()

		sc := bufio.NewScanner(f)
		inFence := false
		for n := 1; sc.Scan(); n++ {
			line := sc.Text()
			if strings.HasPrefix(strings.TrimSpace(line), "```") {
				inFence = !inFence
				continue
			}
			if inFence {
				continue
			}
			var hrefs []string
			for _, re := range linkREs {
				for _, m := range re.FindAllStringSubmatch(line, -1) {
					hrefs = append(hrefs, m[1])
				}
			}
			for _, h := range hrefs {
				u, err := url.Parse(h)
				if err != nil || u.Fragment == "" || u.Scheme != "" || u.Host != "" {
					continue
				}
				target := base.ResolveReference(u)
				links = append(links, anchorLink{
					src:  fmt.Sprintf("%s:%d", filepath.ToSlash(rel), n),
					page: strings.TrimSuffix(target.Path, ".md"),
					frag: u.Fragment,
				})
			}
		}
		return sc.Err()
	})
	if err != nil {
		t.Fatalf("walk %s: %v", dir, err)
	}
	return links
}

func TestAnchors(t *testing.T) {
	links := collectAnchorLinks(t, filepath.Join("..", "content"))
	if len(links) == 0 {
		t.Fatal("found no fragment links under content/; the walk is broken")
	}
	byPage := map[string][]anchorLink{}
	for _, l := range links {
		byPage[l.page] = append(byPage[l.page], l)
	}
	pages := slices.Sorted(maps.Keys(byPage))
	t.Logf("checking %d fragment links on %d pages", len(links), len(pages))

	browserCtx, browserCancel := newBrowser(t)
	defer browserCancel()
	if err := chromedp.Run(browserCtx); err != nil {
		t.Fatalf("start browser: %v", err)
	}

	for _, page := range pages {
		ids, err := pageIDs(browserCtx, baseURL()+page)
		if err != nil {
			t.Errorf("load %s: %v (linked from %s)", page, err, byPage[page][0].src)
			continue
		}
		for _, l := range byPage[page] {
			key := page + "#" + l.frag
			upstream, known := knownBroken[key]
			hidden, exists := ids[l.frag]
			switch {
			case exists && hidden:
				t.Errorf("%s links to %s, which is inside a closed <details>; move it out, or to the page's appendix", l.src, key)
			case !exists && known:
				t.Logf("known broken, fix upstream: %s links to %s (%s)", l.src, key, upstream)
			case !exists:
				t.Errorf("%s links to %s, but the page has no element with that id", l.src, key)
			case known:
				t.Errorf("%s now resolves; remove it from knownBroken", key)
			}
		}
	}
}

// pageIDs loads url in a fresh tab and returns the element ids and a[name]
// values on the rendered page. The value is true when the element sits inside
// a closed <details>: a link to it lands on nothing visible in browsers that
// don't open the accordion for a fragment.
func pageIDs(browserCtx context.Context, url string) (map[string]bool, error) {
	tabCtx, tabCancel := chromedp.NewContext(browserCtx)
	defer tabCancel()
	ctx, cancel := context.WithTimeout(tabCtx, 30*time.Second)
	defer cancel()

	var got []struct {
		ID     string `json:"id"`
		Hidden bool   `json:"hidden"`
	}
	err := chromedp.Run(ctx,
		chromedp.Navigate(url),
		chromedp.WaitReady("body", chromedp.ByQuery),
		chromedp.Evaluate(`[...document.querySelectorAll('[id], a[name]')].map(e => ({
			id: e.id || e.getAttribute('name'),
			hidden: e.closest('details:not([open])') !== null && e.tagName !== 'DETAILS',
		}))`, &got),
	)
	if err != nil {
		return nil, err
	}
	ids := make(map[string]bool, len(got))
	for _, e := range got {
		ids[e.ID] = e.Hidden
	}
	return ids, nil
}
