// Package readinglist is the app on the docs landing page: a reading list a
// visitor adds to with a plain form and filters with a debounced search box.
// The docs site mounts Handler at /apps/reading-list/.
package readinglist

import (
	"embed"
	"net/http"

	"github.com/livetemplate/livetemplate"
)

//go:embed list.tmpl
var templateFS embed.FS

// seed is the list a new visitor starts with, so the search box has something
// to filter before they add a title of their own.
var seed = []string{
	"The Go Programming Language",
	"Designing Data-Intensive Applications",
	"The Pragmatic Programmer",
	"A Philosophy of Software Design",
}

// Handler returns the app as an http.Handler ready to mount.
// AnonymousAuthenticator gives each browser its own list. Callers pass the
// options that depend on where it runs, such as the allowed origins.
func Handler(opts ...livetemplate.Option) http.Handler {
	baseOpts := []livetemplate.Option{
		livetemplate.WithParseFS(templateFS, "list.tmpl"),
		livetemplate.WithAuthenticator(&livetemplate.AnonymousAuthenticator{}),
	}
	tmpl := livetemplate.Must(livetemplate.New("list", append(baseOpts, opts...)...))
	return tmpl.Handle(&Controller{}, livetemplate.AsState(&State{Books: append([]string(nil), seed...)}))
}
