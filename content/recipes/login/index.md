---
title: "Login"
description: "Form login as a controller action: a POST sets an HttpOnly cookie with ctx.SetCookie and redirects to the dashboard, and a second POST deletes the cookie and logs out."
source_repo: https://github.com/livetemplate/docs
source_path: content/recipes/login/index.md
---

# Login

Build a login form that runs as a controller action: it sets a session cookie and redirects to a dashboard. Logging out is a second action that deletes the cookie.

## Try it

**[Launch the login demo →](/apps/login/)**

Sign in with any username and the password `secret`. About half a second after the dashboard loads, the server pushes a welcome message.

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

The state holds what the template needs for either the login form or the dashboard. `IsLoggedIn` carries [`lvt:"persist"`](/guides/sessions#fields-that-survive-a-reload), so the page load after the redirect still knows the user signed in. `ServerMessage` has no tag, because the server sets it again on every connection, and a persisted copy would show stale text.

## The login form

```html include="/examples/login/auth.html" region="loginform"
```

`lvt-form:no-intercept` tells the client to leave the submit to the browser. The form posts as `application/x-www-form-urlencoded` to `Login`, and the response is a 303 redirect.

So the form works the same with JavaScript on or off, and the `Set-Cookie` header arrives on a real page load.

## The login action

```go include="/examples/login/controller.go" region="login"
```

- **`ctx.SetCookie(&http.Cookie{...})`** sets the cookie from the action. The `Set-Cookie` header goes out on the redirect, so the browser stores it before the WebSocket connects.
- **`return state, ctx.Redirect("", http.StatusSeeOther)`** returns the new state, and the response is a 303. The browser follows it, and the next GET renders the dashboard.

An empty field returns a [field error](/reference/error-handling#showing-errors), and a wrong password sets a flash. Neither sets the cookie.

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

When the WebSocket connects, `OnConnect` starts a goroutine for a signed-in user and returns straight away. Half a second later the goroutine calls `session.TriggerAction("serverWelcome", data)`, which is [server push](/recipes/server-push#pushing-from-a-goroutine).

## Logging out

```go include="/examples/login/controller.go" region="logout"
```

Logout is another `lvt-form:no-intercept` form and another action. `ctx.DeleteCookie` expires the cookie, and the redirect lands on the login form.

## Before production

- **Check the session on every request.** Nothing here verifies that `session_<username>_<timestamp>` came from a real login. Use the cookie as a key into a session store, and reject tokens it doesn't hold.
- **Hash passwords.** Store bcrypt or argon2 hashes and compare with `subtle.ConstantTimeCompare`.
- **Add an [authenticator](/guides/sessions#choosing-an-authenticator).** Have it look up the session store, so every action has a `ctx.UserID()`.

## Next steps

- [Authentication reference](/reference/authentication#cookie-operations) — the cookie and redirect methods in full.
- [Todos](/recipes/todos/) — sign-in through `BasicAuthenticator`, and a list per user.
- [Flash Messages](/recipes/ui-patterns/feedback/flash-messages) — the message a wrong password shows, on its own.
