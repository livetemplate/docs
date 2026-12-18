// Package counterbasic is the counter that the first half of the Introduction
// builds: its number survives a reload, and each tab keeps its own.
// examples/counter is the same app with the sync word in the tag, which the
// Introduction ends with.
// Handler returns the mountable http.Handler; cmd/main.go wraps it in a
// standalone listener. The docs-site cmd/site aggregator mounts the same
// Handler at /apps/counter-basic/ in the docs container.
package counterbasic

import (
	"embed"
	"net/http"

	"github.com/livetemplate/livetemplate"
)

//go:embed counter.tmpl
var templateFS embed.FS

// Handler returns the basic counter app as an http.Handler ready to mount.
// AnonymousAuthenticator gives each browser its own session group so public
// visitors get clean state on first visit. Callers supply
// environment-specific options (origin allowlists, dev mode) via opts — the
// recipe itself stays origin-agnostic so cmd/site can pass production hosts
// and cmd/main.go can pass localhost-permissive settings under --dev.
func Handler(opts ...livetemplate.Option) http.Handler {
	baseOpts := []livetemplate.Option{
		livetemplate.WithParseFS(templateFS, "counter.tmpl"),
		livetemplate.WithAuthenticator(&livetemplate.AnonymousAuthenticator{}),
	}
	tmpl := livetemplate.Must(livetemplate.New("counter-basic", append(baseOpts, opts...)...))
	return tmpl.Handle(&CounterController{}, livetemplate.AsState(&CounterState{}))
}
