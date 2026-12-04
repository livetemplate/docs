---
title: "PocketBase"
description: "Run a LiveTemplate app inside PocketBase: PocketBase owns the database, the users and the admin dashboard, and record hooks keep every open page live."
---

# PocketBase

[PocketBase](https://pocketbase.io/) gives you a SQLite database, user accounts and an
admin dashboard in one Go binary. LiveTemplate gives you the pages. Put the two in one
process and an edit made anywhere (your app, the REST API, the dashboard) shows up in
every open page of the user it belongs to.

The whole app is in
[`examples/pocketbase-todos`](https://github.com/livetemplate/docs/tree/main/examples/pocketbase-todos).
It has its own `go.mod`, because PocketBase v0.42 needs Go 1.27.

## Mount the handler on PocketBase's router

A LiveTemplate handler is a plain `http.Handler`. Page loads, form posts and the
WebSocket all use one path, so one route covers them:

```go
app.OnServe().BindFunc(func(se *core.ServeEvent) error {
    h, err := newHandler(se.App)
    if err != nil {
        return err
    }
    se.Router.Any("/{$}", apis.WrapStdHandler(h))
    return se.Next()
})
```

The WebSocket upgrade works through PocketBase's router. Its response writer forwards
`Hijack`, and so does its gzip middleware if you bind it to the route.

Keep the app off `/api/` and `/_/`. Those belong to PocketBase.

## Sign users in with a cookie

PocketBase expects its token in an `Authorization` header. A browser can't put a header
on a WebSocket, so store the token in an `HttpOnly` cookie when the user signs in:

```go
func (c *Controller) Login(state State, ctx *livetemplate.Context) (State, error) {
    rec, err := c.app.FindAuthRecordByEmail("users", ctx.GetString("email"))
    if err != nil || !rec.ValidatePassword(ctx.GetString("password")) {
        ctx.SetFlash("error", "Wrong email or password")
        return state, nil
    }
    token, err := rec.NewAuthToken()
    if err != nil {
        return state, err
    }
    if err := ctx.SetCookie(&http.Cookie{Name: "pb_auth", Value: token, Path: "/",
        HttpOnly: true, SameSite: http.SameSiteLaxMode}); err != nil {
        return state, err
    }
    return state, ctx.Redirect("", http.StatusSeeOther)
}
```

Then `NewCookieAuthenticator` reads the cookie on every request and on the upgrade. Its
lookup turns the token into a user ID:

```go
livetemplate.WithAuthenticator(livetemplate.NewCookieAuthenticator("pb_auth",
    func(_ context.Context, token string) (string, error) {
        rec, err := app.FindAuthRecordByToken(token, core.TokenTypeAuth)
        if err != nil {
            return "", err
        }
        return rec.Id, nil
    }))
```

The authenticator treats a request with no cookie, or with a token that the lookup rejects, as signed out. All
tabs and devices of one signed-in user share one session. Use livetemplate v0.29.0 or
later.

The authenticator checks the token when the page loads and when the WebSocket connects. An open page
keeps working after the token expires. The next reload signs the user out.

## Reload open pages from record hooks

Subscribe each connection to its user's topic in `Mount`, and load the user's todos
there:

```go
if err := ctx.Subscribe(ctx.SelfTopic()); err != nil {
    return state, err
}
```

Then call `Remount` from PocketBase's record hooks. They run after the write commits,
for writes from your actions, the REST API and the dashboard alike. `Remount` runs
`Mount` again on each page of the todo's owner and sends the change:

```go
remount := func(e *core.RecordEvent) error {
    _ = h.Remount(livetemplate.UserTopic(e.Record.GetString("owner")))
    return e.Next()
}
se.App.OnRecordAfterCreateSuccess("todos").BindFunc(remount)
se.App.OnRecordAfterUpdateSuccess("todos").BindFunc(remount)
se.App.OnRecordAfterDeleteSuccess("todos").BindFunc(remount)
```

So `Mount` is the only code that loads todos. An action that saves a record returns
its state unchanged, and the remount reaches that connection too. If the action also
loads the todos, the page renders twice for one click.

`Mount` only reads, so a remount cannot trigger another hook. A `Mount` that writes a
todo would loop.

## Show PocketBase's validation errors

Return the error from `app.Save` as it is:

```go
rec.Set("title", strings.TrimSpace(ctx.GetString("title")))
return state, c.app.Save(rec)
```

PocketBase returns a map of field names to errors when a record fails its field rules.
livetemplate shows each message under the input with that name, so a blank title shows
"Cannot be blank." under the title input.

## Check ownership in your actions

PocketBase's collection rules, such as `owner = @request.auth.id`, guard the REST API
and the dashboard. Your actions call `app.Save` and `app.FindRecordById` directly, and
those skip the rules. So each action that touches a record checks the owner itself:

```go
rec, err := c.app.FindRecordById("todos", ctx.GetString("id"))
if err != nil || rec.GetString("owner") != ctx.UserID() {
    return nil, fmt.Errorf("todo not found")
}
```

## Where PocketBase stops

PocketBase runs on one server with SQLite. It's pre-1.0, with no promise of backward
compatibility, and one volunteer maintains it. Pin an exact version.

Its OAuth2 sign-in is built around its JavaScript SDK. The example signs in with email
and password only.

## Next steps

- [Sessions](/guides/sessions) — session groups and authenticators, which the cookie sign-in builds on.
- [Sync across tabs and users](/recipes/pubsub) — `Subscribe`, `Publish`, `Remount` and user topics.
- [Authentication](/reference/authentication) — cookies and redirects from an action.
