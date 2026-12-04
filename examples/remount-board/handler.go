// Package remountboard is the docs recipe for LiveHandler.Remount: an admin
// form changes data outside livetemplate, and every open page that shows it
// runs Mount again and gets the change.
//
// There is no main() here. Production runs via the docs single-binary
// container, mounted by cmd/site at /apps/remount-board/. cmd/main.go wraps
// Handler in a standalone listener for local runs and the e2e suite.
package remountboard

import (
	"embed"
	"html/template"
	"log/slog"
	"net/http"
	"slices"
	"strings"

	"github.com/livetemplate/livetemplate"
)

//go:embed board.tmpl admin.tmpl
var templateFS embed.FS

var adminPage = template.Must(template.ParseFS(templateFS, "admin.tmpl"))

// Handler serves the live board at / and the admin form at /admin.
func Handler(opts ...livetemplate.Option) http.Handler {
	data := newStore()
	base := []livetemplate.Option{
		livetemplate.WithParseFS(templateFS, "board.tmpl"),
		// Pages may join only the board topics.
		livetemplate.WithTopicACL(func(topic, _ string, _ *http.Request) (bool, error) {
			return strings.HasPrefix(topic, boardTopic("")), nil
		}),
	}
	tmpl := livetemplate.Must(livetemplate.New("remount-board", append(base, opts...)...))
	live := tmpl.Handle(&Controller{data: data}, livetemplate.AsState(&State{}))

	mux := http.NewServeMux()
	mux.Handle("/", live)
	mux.Handle("/admin", adminHandler(data, live))
	return mux
}

// >>> region:admin
// adminHandler is a plain net/http form, outside livetemplate. After it
// saves a status, it remounts the board's topic: each open page of that
// board runs Mount again, and livetemplate sends it the change.
func adminHandler(data *store, live livetemplate.LiveHandler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method == http.MethodPost {
			service, status := r.FormValue("service"), r.FormValue("status")
			board := boardOf(service)
			if board == "" || !slices.Contains(statuses, status) {
				http.Error(w, "unknown service or status", http.StatusBadRequest)
				return
			}
			data.set(service, status)
			if err := live.Remount(boardTopic(board)); err != nil {
				slog.Error("remount failed", "board", board, "error", err)
			}
			// A relative Location, written by hand: http.Redirect would make
			// it absolute from the path that http.StripPrefix left, which
			// drops the mount prefix.
			w.Header().Set("Location", "admin?saved="+service)
			w.WriteHeader(http.StatusSeeOther)
			return
		}
		_ = adminPage.Execute(w, map[string]any{
			"Boards":   boards,
			"Statuses": statuses,
			"Saved":    r.FormValue("saved"),
		})
	})
}

// <<< region:admin

// boardTopic is the topic that every page of a board joins.
func boardTopic(board string) string { return "board/" + board }

// Controller holds the store. It is shared by every session.
type Controller struct {
	data *store
}

type Service struct {
	Name   string
	Status string
}

// State is the board a page shows and its services.
type State struct {
	Board    string
	Services []Service
}

// >>> region:mount
// Mount is the only code that loads the board. It runs on the first load,
// and again on each remount of the page's board topic.
func (c *Controller) Mount(s State, ctx *livetemplate.Context) (State, error) {
	s.Board = ctx.GetString("board")
	if _, ok := boards[s.Board]; !ok {
		s.Board = "ops"
	}
	s.Services = c.data.board(s.Board)
	return s, ctx.Subscribe(boardTopic(s.Board))
}

// <<< region:mount
