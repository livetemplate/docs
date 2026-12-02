// Command pocketbase-todos runs a LiveTemplate app inside PocketBase.
//
// PocketBase owns the database, the users, and the admin dashboard at /_/
// (pocketbase.go). LiveTemplate renders the app at / and keeps every open
// page live: a record hook publishes to the owner's topic, so a change made
// anywhere (this app, the REST API, the admin dashboard) re-renders that
// user's open pages (livetemplate.go, controller.go).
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
	"log"
	"os"

	"ganigeorgiev.com/pocketbase/pocketbase"
	"ganigeorgiev.com/pocketbase/pocketbase/apis"
	"ganigeorgiev.com/pocketbase/pocketbase/core"
)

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
		publishTodoChanges(se.App, h)

		return se.Next()
	})

	app.RootCmd.SetArgs([]string{"serve", "--http=0.0.0.0:" + port})
	if err := app.Start(); err != nil {
		log.Fatal(err)
	}
}

func envOr(key, def string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return def
}
