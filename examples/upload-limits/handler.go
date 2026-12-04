// Package uploadlimits is the docs recipe for WithUploadResolver: an admin
// changes the largest file an upload accepts, and the next upload uses the
// new limit with no restart.
//
// There is no main() here. Production runs via the docs single-binary
// container, mounted by cmd/site at /apps/upload-limits/. cmd/main.go wraps
// Handler in a standalone listener for local runs.
package uploadlimits

import (
	"embed"
	"errors"
	"fmt"
	"net/http"
	"os"
	"slices"
	"sync/atomic"

	"github.com/livetemplate/livetemplate"
)

//go:embed upload.tmpl
var templateFS embed.FS

// limitChoices are the only limits the admin form can set, in KB.
var limitChoices = []int64{10, 100}

const defaultKB = 100

// >>> region:resolver
// Handler declares the "doc" upload with a 100 KB limit. The resolver
// replaces that limit with the one the admin set last. livetemplate calls it
// for each request and each connection that sets up uploads, so a new limit
// applies to the next upload.
func Handler(opts ...livetemplate.Option) http.Handler {
	var limitKB atomic.Int64
	limitKB.Store(defaultKB)
	base := []livetemplate.Option{
		livetemplate.WithParseFS(templateFS, "upload.tmpl"),
		livetemplate.WithUpload("doc", livetemplate.UploadConfig{MaxEntries: 1, MaxFileSize: defaultKB << 10}),
		livetemplate.WithUploadResolver(func(_ string, c livetemplate.UploadConfig) livetemplate.UploadConfig {
			c.MaxFileSize = limitKB.Load() << 10
			return c
		}),
	}
	// <<< region:resolver
	tmpl := livetemplate.Must(livetemplate.New("upload-limits", append(base, opts...)...))
	mux := http.NewServeMux()
	mux.Handle("/", tmpl.Handle(&Controller{limitKB: &limitKB}, livetemplate.AsState(&State{})))
	return mux
}

// Controller holds the current limit. It is shared by every session.
type Controller struct {
	limitKB *atomic.Int64
}

// State is what one page shows: the limit and the last file it accepted.
type State struct {
	LimitKB  int64
	Received string
}

func (c *Controller) Mount(s State, _ *livetemplate.Context) (State, error) {
	s.LimitKB = c.limitKB.Load()
	return s, nil
}

// >>> region:setlimit
// SetLimit is the admin control. It changes no upload config itself: the
// resolver reads the new value on the next upload.
func (c *Controller) SetLimit(s State, ctx *livetemplate.Context) (State, error) {
	kb := int64(ctx.GetInt("kb"))
	if !slices.Contains(limitChoices, kb) {
		return s, livetemplate.NewFieldError("kb", errors.New("pick 10 or 100 KB"))
	}
	c.limitKB.Store(kb)
	s.LimitKB = kb
	return s, nil
}

// <<< region:setlimit

// Save reports the file it received and deletes it: the demo keeps nothing.
func (c *Controller) Save(s State, ctx *livetemplate.Context) (State, error) {
	for _, e := range ctx.GetCompletedUploads("doc") {
		s.Received = fmt.Sprintf("Received %s (%d bytes)", e.ClientName, e.ClientSize)
		_ = os.Remove(e.TempPath)
	}
	return s, nil
}
