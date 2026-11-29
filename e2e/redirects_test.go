// Verifies the redirects: map in content/tinkerdown.yaml: every old path
// answers 301 to its target, and a browser following it lands on a page that
// exists, at an element that exists when the target names a #fragment.
//
// The map is read from disk, so a redirect added later is covered without
// touching this file.
//
//	E2E_BASE_URL=http://127.0.0.1:8084 go test ./e2e -run TestRedirects
package e2e

import (
	"net/http"
	"net/url"
	"os"
	"strings"
	"testing"

	"github.com/chromedp/chromedp"
	"gopkg.in/yaml.v3"
)

func siteRedirects(t *testing.T) map[string]string {
	t.Helper()
	raw, err := os.ReadFile("../content/tinkerdown.yaml")
	if err != nil {
		t.Fatalf("read site config: %v", err)
	}
	var cfg struct {
		Redirects map[string]string `yaml:"redirects"`
	}
	if err := yaml.Unmarshal(raw, &cfg); err != nil {
		t.Fatalf("parse site config: %v", err)
	}
	if len(cfg.Redirects) == 0 {
		t.Fatal("content/tinkerdown.yaml has no redirects: map")
	}
	return cfg.Redirects
}

func TestRedirects(t *testing.T) {
	// A followed redirect would hide the status code.
	client := &http.Client{CheckRedirect: func(*http.Request, []*http.Request) error {
		return http.ErrUseLastResponse
	}}

	for from, to := range siteRedirects(t) {
		t.Run(from, func(t *testing.T) {
			resp, err := client.Get(baseURL() + from)
			if err != nil {
				t.Fatalf("GET %s: %v", from, err)
			}
			resp.Body.Close()
			if resp.StatusCode != http.StatusMovedPermanently {
				t.Fatalf("GET %s = %d, want 301", from, resp.StatusCode)
			}
			if got := resp.Header.Get("Location"); got != to {
				t.Fatalf("GET %s Location = %q, want %q", from, got, to)
			}

			target, err := url.Parse(to)
			if err != nil {
				t.Fatalf("parse target %q: %v", to, err)
			}

			ctx, cancel := newCtx(t)
			defer cancel()

			var path, h1 string
			var fragFound bool
			if err := chromedp.Run(ctx,
				chromedp.Navigate(baseURL()+from),
				chromedp.WaitVisible("h1", chromedp.ByQuery),
				chromedp.Evaluate(`location.pathname`, &path),
				chromedp.Evaluate(`document.querySelector('h1').textContent.trim()`, &h1),
				chromedp.Evaluate(`document.getElementById(decodeURIComponent(location.hash.slice(1))) !== null`, &fragFound),
			); err != nil {
				t.Fatalf("follow %s: %v", from, err)
			}
			// tinkerdown serves a directory index with or without the slash.
			if strings.TrimSuffix(path, "/") != strings.TrimSuffix(target.Path, "/") {
				t.Errorf("%s landed on %s, want %s", from, path, target.Path)
			}
			if h1 == "" {
				t.Errorf("%s landed on a page with an empty h1", from)
			}
			if target.Fragment != "" && !fragFound {
				t.Errorf("%s: target %s has no element with id %q", from, to, target.Fragment)
			}
		})
	}
}
