package main

import (
	"context"
	"embed"
	"log/slog"

	"ganigeorgiev.com/pocketbase/pocketbase/core"
	"github.com/livetemplate/livetemplate"
)

//go:embed todos.tmpl
var templateFS embed.FS

const authCookie = "pb_auth"

// newHandler signs users in with the pb_auth cookie: a valid PocketBase token
// gives the user's ID, and anything else is a signed-out browser.
func newHandler(app core.App) (livetemplate.LiveHandler, error) {
	tmpl, err := livetemplate.New("todos",
		livetemplate.WithParseFS(templateFS, "todos.tmpl"),
		livetemplate.WithAuthenticator(livetemplate.NewCookieAuthenticator(authCookie,
			func(_ context.Context, token string) (string, error) {
				rec, err := app.FindAuthRecordByToken(token, core.TokenTypeAuth)
				if err != nil {
					return "", err
				}
				return rec.Id, nil
			})),
	)
	if err != nil {
		return nil, err
	}
	return tmpl.Handle(&Controller{app: app}, livetemplate.AsState(&State{})), nil
}

// remountOnTodoChange runs Mount again on a todo owner's open pages whenever
// PocketBase commits a change to one of their todos, whichever path made it.
func remountOnTodoChange(app core.App, h livetemplate.LiveHandler) {
	remount := func(e *core.RecordEvent) error {
		owner := e.Record.GetString("owner")
		if err := h.Remount(livetemplate.UserTopic(owner)); err != nil {
			slog.Error("remount failed", "owner", owner, "error", err)
		}
		return e.Next()
	}
	app.OnRecordAfterCreateSuccess("todos").BindFunc(remount)
	app.OnRecordAfterUpdateSuccess("todos").BindFunc(remount)
	app.OnRecordAfterDeleteSuccess("todos").BindFunc(remount)
}
