// Package updatereadout shows the record of an update: the message that the
// server sends when a list changes, and the rule that made each part of it.
// Handler returns the mountable http.Handler, and cmd/main.go wraps it in a
// server of its own. The docs site mounts it at /apps/update-readout/.
package updatereadout

import (
	"embed"
	"net/http"

	"github.com/livetemplate/livetemplate"
)

//go:embed readout.tmpl list.tmpl
var templateFS embed.FS

// Handler returns the app. Each browser has its own list.
func Handler(opts ...livetemplate.Option) http.Handler {
	base := []livetemplate.Option{
		livetemplate.WithParseFS(templateFS, "readout.tmpl"),
		livetemplate.WithAuthenticator(&livetemplate.AnonymousAuthenticator{}),
	}
	tmpl := livetemplate.Must(livetemplate.New("update-readout", append(base, opts...)...))
	return tmpl.Handle(&Controller{}, livetemplate.AsState(&State{Rows: firstRows()}))
}
