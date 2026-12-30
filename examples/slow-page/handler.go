// Package slowpage is the docs example of a page with slow data: the page shows at once, and its
// report comes 3 seconds later, with Async in Mount.
//
// cmd/site mounts it at /apps/slow-page/. cmd/main.go runs it alone.
package slowpage

import (
	"embed"
	"net/http"

	"github.com/livetemplate/livetemplate"
)

//go:embed slow-page.tmpl
var templateFS embed.FS

func Handler(opts ...livetemplate.Option) http.Handler { return handler(load, opts...) }

func handler(load loader, opts ...livetemplate.Option) http.Handler {
	base := []livetemplate.Option{livetemplate.WithParseFS(templateFS, "slow-page.tmpl")}
	tmpl := livetemplate.Must(livetemplate.New("slow-page", append(base, opts...)...))
	return tmpl.Handle(&Controller{Load: load}, livetemplate.AsState(&State{}))
}
