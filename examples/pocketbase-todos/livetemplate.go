package main

import (
	"embed"
	"log/slog"
	"net/http"
	"os"

	"ganigeorgiev.com/pocketbase/pocketbase/core"
	"github.com/livetemplate/livetemplate"
)

//go:embed todos.tmpl
var templateFS embed.FS

const authCookie = "pb_auth"

func newHandler(app core.App) (livetemplate.LiveHandler, error) {
	opts := []livetemplate.Option{
		livetemplate.WithParseFS(templateFS, "todos.tmpl"),
		livetemplate.WithAuthenticator(&pbAuthenticator{app: app}),
	}
	if os.Getenv("LVT_DEV_MODE") == "true" {
		opts = append(opts, livetemplate.WithDevMode(true))
	}
	tmpl, err := livetemplate.New("todos", opts...)
	if err != nil {
		return nil, err
	}
	return tmpl.Handle(&Controller{app: app}, livetemplate.AsState(&State{})), nil
}

// pbAuthenticator maps the pb_auth cookie to a PocketBase user.
//
// The session group comes from livetemplate's anonymous browser cookie, not
// the user ID: livetemplate stores the group ID in that cookie, so a group
// equal to the user ID would carry the user's state into the browser's
// logged-out session. Cross-device sync uses ctx.SelfTopic(), which is
// per user whatever the group.
type pbAuthenticator struct {
	app  core.App
	anon livetemplate.AnonymousAuthenticator
}

func (a *pbAuthenticator) Identify(r *http.Request) (string, error) {
	c, err := r.Cookie(authCookie)
	if err != nil {
		return "", nil
	}
	rec, err := a.app.FindAuthRecordByToken(c.Value, core.TokenTypeAuth)
	if err != nil {
		return "", nil
	}
	return rec.Id, nil
}

func (a *pbAuthenticator) GetSessionGroup(r *http.Request, userID string) (string, error) {
	return a.anon.GetSessionGroup(r, userID)
}

// publishTodoChanges sends "refresh" to a todo owner's open pages whenever
// PocketBase commits a change to one of their todos, whichever path made it.
func publishTodoChanges(app core.App, h livetemplate.LiveHandler) {
	publish := func(e *core.RecordEvent) error {
		owner := e.Record.GetString("owner")
		if err := h.Publish(livetemplate.UserTopic(owner), "refresh", nil); err != nil {
			slog.Error("publish failed", "owner", owner, "error", err)
		}
		return e.Next()
	}
	app.OnRecordAfterCreateSuccess("todos").BindFunc(publish)
	app.OnRecordAfterUpdateSuccess("todos").BindFunc(publish)
	app.OnRecordAfterDeleteSuccess("todos").BindFunc(publish)
}
