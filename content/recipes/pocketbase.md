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

Then an `Authenticator` reads the cookie on every request and on the upgrade:

```go
func (a *pbAuthenticator) Identify(r *http.Request) (string, error) {
    c, err := r.Cookie("pb_auth")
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
    if userID != "" {
        return userID, nil // one session for all of the user's tabs and devices
    }
    return a.anon.GetSessionGroup(r, userID) // livetemplate.AnonymousAuthenticator
}
```

Use livetemplate v0.27.2 or later. Earlier versions wrote a signed-in user's group into
the browser's anonymous cookie, so after sign-out the browser kept the user's session.

The authenticator checks the token when the page loads and when the WebSocket connects. An open page
keeps working after the token expires. The next reload signs the user out.

## Publish from record hooks

Subscribe each connection to its user's topic in `Mount`:

```go
if err := ctx.Subscribe(ctx.SelfTopic()); err != nil {
    return state, err
}
```

Then publish from PocketBase's record hooks. They run after the write commits, for
writes from your actions, the REST API and the dashboard alike:

```go
publish := func(e *core.RecordEvent) error {
    _ = h.Publish(livetemplate.UserTopic(e.Record.GetString("owner")), "refresh", nil)
    return e.Next()
}
se.App.OnRecordAfterCreateSuccess("todos").BindFunc(publish)
se.App.OnRecordAfterUpdateSuccess("todos").BindFunc(publish)
se.App.OnRecordAfterDeleteSuccess("todos").BindFunc(publish)
```

Let the hook do the reload. An action that saves a record returns its state unchanged,
and the `refresh` the hook publishes reaches that connection too. Reload in the action
as well and the page renders twice for one click.

`refresh` only reads, so it can't trigger another hook. An action that writes from
inside `refresh` would loop.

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
- [Sync across tabs and users](/recipes/pubsub) — `Subscribe`, `Publish` and user topics.
- [Authentication](/reference/authentication) — cookies and redirects from an action.
