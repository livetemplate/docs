// Command pocketbase-todos is a PocketBase app with live pages from lvtpb.
//
//	go run . serve        start the app on http://127.0.0.1:8090
//	open /_/              PocketBase's dashboard, to add collections
//	pages/<name>.tmpl     a page at /<name>; a collection called <name> is .Live.<name>
package main

import (
	"embed"
	"fmt"
	"io/fs"
	"log"

	"ganigeorgiev.com/pocketbase/pocketbase"
	"ganigeorgiev.com/pocketbase/pocketbase/plugins/migratecmd"
	"ganigeorgiev.com/pocketbase/pocketbase/tools/osutils"
	"github.com/livetemplate/livetemplate"
	"github.com/livetemplate/lvt/lvtpb"

	_ "github.com/livetemplate/docs/examples/pocketbase-todos/pb_migrations"
)

//go:embed pages
var embedded embed.FS

func main() {
	pages, err := fs.Sub(embedded, "pages")
	if err != nil {
		log.Fatal(err)
	}
	app := pocketbase.New()
	// Under go run, each dashboard change to a collection writes a migration
	// into pb_migrations/. Commit them: they rebuild the schema anywhere.
	migratecmd.MustRegister(app, app.RootCmd, migratecmd.Config{
		Dir:         "pb_migrations",
		Automigrate: osutils.IsProbablyGoRun(),
	})
	lvtpb.Register(app, lvtpb.Config{
		Pages:       pages,
		Controllers: map[string]any{"tasks": &tasksController{}},
		// /board lists the tasks with their owner, as ?expand=owner does,
		// newest first and 10 at a time.
		Live: lvtpb.Queries{"board": lvtpb.Query("tasks").Expand("owner").Sort("-created").PageSize(10)},
	})
	if err := app.Start(); err != nil {
		log.Fatal(err)
	}
}

// tasksController adds a Go action to the tasks page. Its reads and writes
// go through the collection rules as the signed-in user.
type tasksController struct{ lvtpb.Page }

// ClearDone deletes the signed-in user's done tasks.
func (c *tasksController) ClearDone(s lvtpb.State, ctx *livetemplate.Context) (lvtpb.State, error) {
	recs := c.As(ctx)
	done, err := recs.Find("tasks", "done = true")
	if err != nil {
		return s, err
	}
	for _, r := range done {
		if err := recs.Delete("tasks", r["id"].(string)); err != nil {
			return s, err
		}
	}
	ctx.SetFlash("success", fmt.Sprintf("Cleared %d tasks", len(done)))
	return s, nil
}
