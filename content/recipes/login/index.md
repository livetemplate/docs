---
title: "Login"
description: "Form login as a controller action: a POST sets an HttpOnly cookie with ctx.SetCookie, OnConnect pushes a welcome message with session.TriggerAction, and a second POST logs out."
source_repo: https://github.com/livetemplate/docs
source_path: content/recipes/login/index.md
---

# Login

Build a login form that runs as a controller action: it sets a session cookie, redirects to a dashboard, and the server then pushes a welcome message to the page.

## Try it

**[Launch the login demo →](/apps/login/)**

Sign in with any username and the password `secret`. About half a second after the dashboard loads, a welcome message appears. The server pushes it unprompted.

<details class="more">
<summary>Why the demo opens at its own URL</summary>

The form posts straight to the current URL. Inside an inline embed that URL is the docs page, so the `Login` action would never run. Any recipe that needs real browser navigation, such as a cookie set on a redirect, opens the same way.

</details>

## From form to welcome message

```mermaid
%%{init: {"theme": "base", "themeVariables": {"primaryColor": "#FBFAF8", "primaryBorderColor": "#DCD8D0", "primaryTextColor": "#1B1A17", "lineColor": "#6B6862", "fontFamily": "IBM Plex Sans, sans-serif", "fontSize": "15px"}}}%%
flowchart TD
    submit["Submit the login form"] e1@--> login["Login sets the cookie"]
    login e2@--> redirect["303 to the dashboard"]
    redirect e3@--> connect["WebSocket connects"]
    connect e4@--> onconnect["OnConnect starts a goroutine"]
    onconnect e5@--> welcome["Welcome message appears"]
    e1@{ animate: true }
    e2@{ animate: true }
    e3@{ animate: true }
    e4@{ animate: true }
    e5@{ animate: true }
    classDef you fill:#E3EAF2,stroke:#2F5D8A,stroke-width:2px,color:#1B1A17
    classDef seen fill:#FFFFFF,stroke:#2F5D8A,stroke-width:2px,color:#1B1A17
    class submit you
    class welcome seen
```

The login and the redirect are ordinary HTTP. Everything after the dashboard loads goes over the WebSocket.

## The state

```go include="/examples/login/controller.go" region="state"
```

The state holds what the template needs for either the login form or the dashboard. Fields tagged `lvt:"persist"` survive a WebSocket reconnect. `ServerMessage` has no tag, because `OnConnect` sets it again on every connection, and a persisted copy would show stale text.

## The login form

```html include="/examples/login/auth.html" region="loginform"
```

`lvt-form:no-intercept` tells the client to leave the submit to the browser. The form posts as `application/x-www-form-urlencoded`, the button's `name` (`login`) picks the action, and the response is a 303 redirect.

So the form works the same with JavaScript on or off, and the `Set-Cookie` header arrives on a real page load.

## The login action

```go include="/examples/login/controller.go" region="login"
```

- **`livetemplate.NewFieldError("field", err)`** ties an error to one input. `{{.lvt.ErrorTag "username"}}` and `{{.lvt.AriaInvalid "username"}}` show it, and the form keeps what the user typed.
- **`ctx.SetCookie(&http.Cookie{...})`** sets the cookie from the action. The `Set-Cookie` header goes out on the redirect, so the browser stores it before the WebSocket connects.
- **`return state, ctx.Redirect("", http.StatusSeeOther)`** returns the new state, and the response is a 303. The browser follows it, and the next GET renders the dashboard.
- **`ctx.SetFlash("error", "Invalid credentials")`** stores a message in a cookie for the next render, which reads it with `{{.lvt.FlashTag "error"}}`.

<details class="more">
<summary>Why the redirect target is empty</summary>

An empty target means "this page". The handler writes a relative reference, and the browser resolves it against the URL it requested. So the recipe works at `/apps/login/` or at the domain root without knowing its own path.

That matters because `http.StripPrefix` removes the mount path before the handler sees the URL. An absolute redirect would need that path passed in from where the app mounts.

Mount the app under a pattern with a trailing slash (`/apps/login/`). Without it, the relative redirect resolves to the parent path.

</details>

<details class="more">
<summary>Cookie settings for production</summary>

`HttpOnly`, `SameSite=Strict` and a one-hour `MaxAge` suit a session token. Under HTTPS, also set `Secure: true`.

</details>

## The welcome message

```go include="/examples/login/controller.go" region="onconnect"
```

When the WebSocket connects, `OnConnect` saves the session handle from `ctx.Session()` and starts a goroutine. It returns straight away so the connection can finish opening.

```go include="/examples/login/controller.go" region="serverpush"
```

The goroutine waits 500 ms for the dashboard to render, then calls `session.TriggerAction("serverWelcome", data)`. That runs `ServerWelcome` as if the browser had sent it, and the page gets a patch for `<ins id="server-welcome-message">`.

<details class="more">
<summary>Where the session handle goes in a real app</summary>

`ctx.Session()` returns the handle that `ctx.Publish` and `session.TriggerAction` both use. The controller's `sessions` map stands in for a `SessionStore` and a pubsub channel.

Background job results and subscription updates reach the page the same way. [Pubsub](/recipes/pubsub) and [Server push](/recipes/server-push) say when to use `Publish` and when to use `TriggerAction`.

</details>

## Logging out

```go include="/examples/login/controller.go" region="logout"
```

Logout is another `lvt-form:no-intercept` form and another action. `ctx.DeleteCookie` sends `Set-Cookie: session_token=; MaxAge=-1`, and the redirect lands on the login form.

## Before production

- **Check the session on every request.** Nothing here verifies that `session_<username>_<timestamp>` came from a real login. Use the cookie as a key into a session store, and reject tokens it doesn't hold.
- **Hash passwords.** Store bcrypt or argon2 hashes and compare with `subtle.ConstantTimeCompare`.
- **Add an `Authenticator`.** Without one, each browser gets its own session group. Have `Authenticate` look up the session store, so every action has a `ctx.UserID()`.

The cookie, the form, `OnConnect` and `TriggerAction` stay as they are.

## Next steps

- [Reference — Authentication](/reference/authentication) — the `Authenticator` interface.
- [Reference — Session](/reference/session) — `session.TriggerAction`, `SessionStore` and session groups.
- [Shared Notepad](../shared-notepad/) — BasicAuth, state per user, and sync across tabs.
- [Pubsub](/recipes/pubsub) and [Server push](/recipes/server-push) — when to use `Publish` and when to use `TriggerAction`.
