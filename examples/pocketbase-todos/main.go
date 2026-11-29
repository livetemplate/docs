// Command pocketbase-todos runs a LiveTemplate app inside PocketBase.
//
// PocketBase owns the database, the users, and the admin dashboard at /_/.
// LiveTemplate renders the app at / and keeps every open page live: a record
// hook publishes to the owner's topic, so a change made anywhere (this app,
// the REST API, the admin dashboard) re-renders that user's open pages.
//
// Environment:
//
//	PORT               listen port (default 8090)
//	PB_DATA            PocketBase data directory (default ./pb_data)
//	LVT_DEV_MODE=true  relax origin checks for localhost development
//
// Test knobs, used by e2e_test.go:
//
//	SEED_USERS         "email:password,..." users created on start if missing
//	SEED_SUPERUSER     "email:password" superuser created on start if missing
//	PB_TOKEN_DURATION  auth token lifetime in seconds for the users collection
//	PB_GZIP=true       bind PocketBase's gzip middleware to the app route
package main

import (
	"embed"
	"fmt"
	"log"
	"log/slog"
	"net/http"
	"os"
	"strconv"
	"strings"

	"ganigeorgiev.com/pocketbase/pocketbase"
	"ganigeorgiev.com/pocketbase/pocketbase/apis"
	"ganigeorgiev.com/pocketbase/pocketbase/core"
	"ganigeorgiev.com/pocketbase/pocketbase/tools/types"
	"github.com/livetemplate/livetemplate"
)

//go:embed todos.tmpl
var templateFS embed.FS

const authCookie = "pb_auth"

func main() {
	port := envOr("PORT", "8090")
	app := pocketbase.NewWithConfig(pocketbase.Config{
		DefaultDataDir:  envOr("PB_DATA", "pb_data"),
		HideStartBanner: true,
	})

	app.OnServe().BindFunc(func(se *core.ServeEvent) error {
		if err := setup(se.App); err != nil {
			return err
		}

		h, err := newHandler(se.App)
		if err != nil {
			return err
		}

		route := se.Router.Any("/{$}", apis.WrapStdHandler(h))
		if os.Getenv("PB_GZIP") == "true" {
			route.Bind(apis.Gzip())
		}

		publish := func(e *core.RecordEvent) error {
			owner := e.Record.GetString("owner")
			if err := h.Publish(livetemplate.UserTopic(owner), "refresh", nil); err != nil {
				slog.Error("publish failed", "owner", owner, "error", err)
			}
			return e.Next()
		}
		se.App.OnRecordAfterCreateSuccess("todos").BindFunc(publish)
		se.App.OnRecordAfterUpdateSuccess("todos").BindFunc(publish)
		se.App.OnRecordAfterDeleteSuccess("todos").BindFunc(publish)

		return se.Next()
	})

	app.RootCmd.SetArgs([]string{"serve", "--http=0.0.0.0:" + port})
	if err := app.Start(); err != nil {
		log.Fatal(err)
	}
}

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

// setup creates the todos collection and the seed accounts on first start.
func setup(app core.App) error {
	users, err := app.FindCollectionByNameOrId("users")
	if err != nil {
		return fmt.Errorf("users collection: %w", err)
	}
	if d := os.Getenv("PB_TOKEN_DURATION"); d != "" {
		secs, err := strconv.ParseInt(d, 10, 64)
		if err != nil {
			return fmt.Errorf("PB_TOKEN_DURATION: %w", err)
		}
		users.AuthToken.Duration = secs
		if err := app.Save(users); err != nil {
			return err
		}
	}

	if _, err := app.FindCollectionByNameOrId("todos"); err != nil {
		todos := core.NewBaseCollection("todos")
		ownerRule := types.Pointer("owner = @request.auth.id")
		todos.ListRule, todos.ViewRule, todos.UpdateRule, todos.DeleteRule = ownerRule, ownerRule, ownerRule, ownerRule
		todos.CreateRule = types.Pointer("@request.auth.id != '' && owner = @request.auth.id")
		todos.Fields.Add(
			&core.TextField{Name: "title", Required: true},
			&core.BoolField{Name: "done"},
			&core.RelationField{Name: "owner", CollectionId: users.Id, MaxSelect: 1, Required: true},
			&core.AutodateField{Name: "created", OnCreate: true},
		)
		todos.AddIndex("idx_todos_owner_created", false, "owner, created", "")
		if err := app.Save(todos); err != nil {
			return fmt.Errorf("create todos collection: %w", err)
		}
	}

	for _, cred := range splitList(os.Getenv("SEED_USERS")) {
		if err := ensureAccount(app, "users", cred); err != nil {
			return err
		}
	}
	if cred := os.Getenv("SEED_SUPERUSER"); cred != "" {
		if err := ensureAccount(app, core.CollectionNameSuperusers, cred); err != nil {
			return err
		}
	}
	return nil
}

func ensureAccount(app core.App, collection, cred string) error {
	email, password, ok := strings.Cut(cred, ":")
	if !ok {
		return fmt.Errorf("seed account %q: want email:password", cred)
	}
	if _, err := app.FindAuthRecordByEmail(collection, email); err == nil {
		return nil
	}
	col, err := app.FindCollectionByNameOrId(collection)
	if err != nil {
		return err
	}
	rec := core.NewRecord(col)
	rec.SetEmail(email)
	rec.SetPassword(password)
	if err := app.Save(rec); err != nil {
		return fmt.Errorf("seed %s %s: %w", collection, email, err)
	}
	return nil
}

func envOr(key, def string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return def
}

func splitList(s string) []string {
	var out []string
	for _, part := range strings.Split(s, ",") {
		if part = strings.TrimSpace(part); part != "" {
			out = append(out, part)
		}
	}
	return out
}
