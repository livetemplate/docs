---
title: "PocketBase"
description: "Start a live app on PocketBase with lvt: PocketBase owns the database, the users and the admin dashboard, and its collection rules decide what every page shows."
---

# PocketBase

[PocketBase](https://pocketbase.io/) is one Go binary with a SQLite database, user accounts and an admin dashboard. `lvt new --pocketbase` starts an app that adds live pages to it. The pages are HTML that the server renders, and they update in the browser when any record changes.

PocketBase's collection rules decide what each user can read and write. A collection rule is a filter that PocketBase stores with the collection. The same rules guard the pages, the REST API and the dashboard, so a page never shows a user a row that the REST API would refuse them.

| | PocketBase with its JS SDK | lvt on PocketBase |
| --- | :-: | :-: |
| one binary with a database, accounts and a dashboard | ✓ | ✓ |
| pages rendered on the server, no JavaScript build | | ✓ |
| forms that work with JavaScript off | | ✓ |
| dashboard edits that appear in open pages | ✓ | ✓ |
| collection rules that guard the UI | ✓ | ✓ |
| sign-in and sign-up pages included | | ✓ |
| sign-in with an emailed code, another site (OAuth2) and MFA | ✓ | ✓ |
| related records that update live in open pages | | ✓ |

The finished app is in [`examples/pocketbase-todos`](https://github.com/livetemplate/docs/tree/main/examples/pocketbase-todos).

## Start an app

You need lvt v0.6.0 or later and Go 1.27. With `GOTOOLCHAIN=auto`, the default, Go downloads Go 1.27 for you.

```sh
lvt new todos --pocketbase
cd todos
go run . superuser upsert \
  admin@example.com YOUR-PASSWORD
go run . serve
```

The app runs at `http://127.0.0.1:8090`, and the dashboard at `http://127.0.0.1:8090/_/`. The app has these files:

- `main.go` starts PocketBase and calls `lvtpb.Register`.
- `pages/` holds the page templates. `pages/tasks.tmpl` serves `/tasks`.
- `pb_migrations/` holds the schema as Go migrations. Commit it.
- `AGENTS.md` tells a coding agent how to work on the app.

## Add a collection

Make a `tasks` collection in the dashboard. Under `go run`, each change in the dashboard writes a migration into `pb_migrations/` by itself. You can also write the migration yourself. This one makes each task belong to the user who adds it:

```go
tasks := core.NewBaseCollection(
    "tasks",
)
owner := types.Pointer(
    "owner = @request.auth.id",
)
tasks.ListRule = owner
tasks.ViewRule = owner
tasks.DeleteRule = owner
tasks.CreateRule = types.Pointer(
    "@request.auth.id != '' && " +
        "owner = @request.auth.id",
)
tasks.UpdateRule = types.Pointer(
    "owner = @request.auth.id && (" +
        "@request.body.owner:isset" +
        " = false || " +
        "@request.body.owner" +
        " = @request.auth.id)",
)
tasks.Fields.Add(
    &core.TextField{
        Name:     "title",
        Required: true,
    },
    &core.BoolField{Name: "done"},
    &core.RelationField{
        Name:          "owner",
        CollectionId:  users.Id,
        MaxSelect:     1,
        Required:      true,
        CascadeDelete: true,
    },
    &core.AutodateField{
        Name:     "created",
        OnCreate: true,
    },
)
```

The whole file is in the app's `AGENTS.md`. With no page file, `/tasks` already shows the collection as a live table.

## Make a page for it

```sh
lvt gen page tasks
```

The command writes `pages/tasks.tmpl`: a form that adds a task, and a live list whose rows save as the user edits them. The `owner` relation is left out, because the create action fills it with the signed-in user:

```html
<ul id="tasks">
  {{range $row := .Live.tasks}}
  <li data-key="{{$row.id}}">
    <form method="post"
          lvt-on:change="update">
      <input type="hidden" name="id"
             value="{{$row.id}}">
      <input name="title"
             value="{{$row.title}}">
      <input type="hidden" name="done"
             value="false">
      <label>
        <input type="checkbox"
          name="done" {{if $row.done}}
          checked{{end}}>
        done
      </label>
      <time>{{$row.created}}</time>
      <button name="update">
        Save
      </button>
      <button name="delete">
        Delete
      </button>
    </form>
  </li>
  {{end}}
</ul>
```

- `.Live.tasks` holds the rows that the list rule lets the signed-in user see. It updates live.
- A page named after a collection gets `create`, `update` and `delete` actions. The write rules, field validation, rate limits and request hooks apply to them, as they do for the REST API.
- `{{.lvt.ErrorTag "title"}}` in the add form shows PocketBase's error for that field, such as "Cannot be blank.".

## Let people sign up and sign in

The app has `/signup`, `/signin`, `/signout`, `/forgot-password` and `/account` for the `users` collection. You write nothing for them. On `/account`, a user verifies their email or changes it. To change a page, add a file with the same name to `pages/`, for example `pages/signin.tmpl`. The same works for the layout, `pages/layout.tmpl`.

PocketBase's rate limits, MFA, auth rule, login alerts and request hooks also apply to these pages. The pages keep PocketBase's token in an `HttpOnly` cookie. A password change ends every session of that account and closes its open pages. A sign-out also reaches the other open tabs of the same browser.

The sign-in page shows only the methods that you turn on for `users` in the dashboard:

- A password.
- A code sent by email: turn on OTP. The email holds the code and a link. The link opens a page that names the account, and its button signs in. The link works once, also on a phone that did not ask for it.
- Another site, such as Google or GitHub: turn on its OAuth2 provider. Register `<app URL>/signin/oauth2/return` with the provider as the redirect URL. The page shows a "Continue with" button for each provider except Apple.
- MFA: a sign-in needs two of the methods above.

The links in PocketBase's emails open these pages, and opening a link changes nothing until the user presses its button. Set the mail server and the app URL in the dashboard settings, so that the emails go out and their links point at your site.

To let only users with a verified email sign in, set the auth rule of `users` to `verified = true`. Sign-up and sign-in then email the verification link to a user who has not verified their email yet. The app's `AGENTS.md` has the migration.

## Decide who sees what

An update rule sees the record as it is before the change. So `owner = @request.auth.id` alone lets the owner set `owner` to another user. Guard a field that users must not set with `@request.body.<field>`, as the update rule above does.

A page has no HTTP request of its own. So lvtpb refuses to list a collection whose list rule reads `@request.headers`, `@request.query` or `@request.body`. It also refuses a write when the write rule reads `@request.headers` or `@request.query`.

## See changes from anywhere

A page updates when a record changes through the app, the REST API or the dashboard. A user sees only the changes to their own rows. A Go job that calls `app.Save` reaches the pages too. Raw SQL through `app.DB()` does not, because it fires no hooks.

## Show a related record

A named query can expand a relation field, as `?expand=` does in PocketBase's REST API. The example's `/board` lists the tasks with each owner's name:

```go
lvtpb.Register(app, lvtpb.Config{
    Pages: pages,
    Live: lvtpb.Queries{
        "board": lvtpb.Query("tasks").
            Expand("owner"),
    },
})
```

```html
{{range .Live.board}}
<li data-key="{{.id}}">
  {{.title}} ·
  {{with .expand}}{{with .owner}}
  {{.name}}
  {{end}}{{end}}
</li>
{{end}}
```

A related record shows only to users that its collection's view rule lets see it. The view rule of `users` lets each user view only themselves, so other users see a task without its owner until you loosen that rule. When a related record changes, such as a user's new name, the rows that point at it update in every open page.

## Show a long list a page at a time

`PageSize` makes a named query show a page of rows, and a "Show more" link shows the next page:

```go
Live: lvtpb.Queries{
    "board": lvtpb.Query("tasks").
        Expand("owner").
        Sort("-created").
        PageSize(10),
},
```

```html
{{with .MoreURL.board}}
<a href="{{.}}">Show more</a>
{{end}}
```

`.MoreURL.board` is the page's address with 10 rows more, such as `?shown.board=20`. It is empty when no rows are left to show. A reload and the Back button show the same number of rows, and the link also works with JavaScript off.

The rows stay live: a new task appears at the top and pushes the last one out, and when a task leaves the page, the next one moves up.

A page can also show a view collection as `.Live.<name>`. It updates when a record changes in a collection that the view's query reads.

## Show data that is not in a collection

`Config.Mount` adds values to every page, the sign-in pages and the not-found page included:

```go
var notice atomic.Value

lvtpb.Register(app, lvtpb.Config{
    Pages: pages,
    Mount: addNotice,
})

func addNotice(
    s lvtpb.State,
    r *http.Request,
) lvtpb.State {
    text, _ := notice.Load().(string)
    s.Live["notice"] = []lvtpb.Row{
        {"text": text},
    }
    return s
}
```

The layout shows it with `{{range .Live.notice}}<p>{{.text}}</p>{{end}}`. `Mount` gets the request that opened the page, so it can also read a cookie.

A page updates by itself only when a record changes. When other data changes, call `lvtpb.Remount` with the page's name. It runs `Mount` again on every open copy of that page and sends each its changes:

```go
notice.Store("Back at 3 pm")
_ = lvtpb.Remount(app, "tasks")
```

`Remount` does nothing when nobody has the page open, or when no page has that name.

## Add a Go action

A button whose name matches no built-in action calls a Go method on the page's controller. `<button name="clear-done">` calls `ClearDone`. Its reads and writes go through the collection rules as the signed-in user:

```go
type tasksController struct {
    lvtpb.Page
}

func (c *tasksController) ClearDone(
    s lvtpb.State,
    ctx *livetemplate.Context,
) (lvtpb.State, error) {
    recs := c.As(ctx)
    done, err := recs.Find(
        "tasks", "done = true")
    if err != nil {
        return s, err
    }
    for _, r := range done {
        id := r["id"].(string)
        err = recs.Delete("tasks", id)
        if err != nil {
            return s, err
        }
    }
    msg := fmt.Sprintf(
        "Cleared %d tasks", len(done))
    ctx.SetFlash("success", msg)
    return s, nil
}
```

Register it by page name: `lvtpb.Config{Pages: pages, Controllers: map[string]any{"tasks": &tasksController{}}}`. The action does not change `s.Live`, because the page updates by itself after a write. An `app.Save` in your own code skips the rules, so use `c.As(ctx)` in an action.

## Ship it

```sh
go build
./todos serve --http=0.0.0.0:8090
```

Copy only the binary. It makes `pb_data/` beside itself and runs the migrations at start. Before production, set the app URL in the dashboard settings to the `https://` address, so the sign-in cookie gets the Secure flag.

## Where it stops

- A live list holds at most 500 rows, also when it shows them a page at a time. `Config.MaxRows` changes the limit.
- Each open page that expands a relation costs one more database query for each change.
- PocketBase runs on one server with SQLite. It is pre-1.0, with no promise of backward compatibility, and one volunteer maintains it. lvtpb pins an exact version.

The full reference is `go doc -all github.com/livetemplate/lvt/lvtpb`.

## Next steps

- [Sessions](/guides/sessions): how livetemplate groups the tabs of one user.
- [Sync across tabs and users](/recipes/pubsub): topics and peer updates without PocketBase.
- [Uploads](/reference/uploads): file inputs, which PocketBase file fields use.
