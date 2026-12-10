---
title: "Login"
description: "Form login as a controller action: a POST sets an HttpOnly cookie with CookieAuthenticator.SignIn and redirects to the dashboard, and a second POST calls SignOut to delete the cookie."
---

# Login

Build a login form that runs as a controller action: it sets a session cookie and redirects to a dashboard. Logging out is a second action that deletes the cookie.

## Try it

**[Launch the login demo →](/apps/login/)**

Sign in with any username and the password `secret`. About half a second after the dashboard loads, the server pushes a welcome message. Sign in as the same user in a second browser, then click **Sign out everywhere** in one of them, and both return to the login form.

## From form to welcome message

```mermaid
%%{init: {"theme": "base", "themeVariables": {"primaryColor": "#FFFFFF", "primaryBorderColor": "#CED6DF", "primaryTextColor": "#0F1A2B", "lineColor": "#5A6472", "fontFamily": "Go, sans-serif", "fontSize": "15px"}}}%%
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
    classDef you fill:#FDE3EC,stroke:#CE3262,stroke-width:2px,color:#0F1A2B
    classDef seen fill:#DDF5E6,stroke:#1F9D63,stroke-width:2px,color:#0F1A2B
    class submit you
    class welcome seen
```

The login and the redirect are ordinary HTTP. Everything after the dashboard loads goes over the WebSocket.

## The state

```go include="/examples/login/controller.go" region="state"
```

The state holds what the template needs for either the login form or the dashboard. It does not store the user: `Mount` reads the user from the cookie on every page load and every WebSocket connect, as [The signed-in user](#the-signed-in-user) shows.

## The login form

```html include="/examples/login/auth.html" region="loginform"
```

`lvt-form:no-intercept` tells the client to leave the submit to the browser. The form posts as `application/x-www-form-urlencoded` to `Login`, and the response is a 303 redirect.

So the form works the same with JavaScript on or off, and the `Set-Cookie` header arrives on a real page load.

## The login action

```go include="/examples/login/controller.go" region="login"
```

- **`c.auth.SignIn(ctx, token)`** sets the cookie from the action. `c.auth` is the [cookie authenticator](#the-signed-in-user), which holds the cookie name. The `Set-Cookie` header goes out on the redirect, so the browser stores it before the WebSocket connects.
- **`return state, ctx.Redirect("", http.StatusSeeOther)`** returns the new state, and the response is a 303. The browser follows it, and the next GET renders the dashboard.

An empty field returns a [field error](/reference/error-handling#showing-errors), and a wrong password sets a flash. Neither sets the cookie.

<details class="more">
<summary>Why the redirect target is empty</summary>

An empty target means "this page". The handler writes a relative reference, and the browser resolves it against the URL it requested. So the recipe works at `/apps/login/` or at the domain root without knowing its own path.

That matters because `http.StripPrefix` removes the mount path before the handler sees the URL. An absolute redirect would need that path passed in from where the app mounts.

Mount the app under a pattern with a trailing slash (`/apps/login/`). Without it, the relative redirect resolves to the parent path.

</details>

<details class="more">
<summary>The cookie that SignIn sets</summary>

`SignIn` picks the cookie attributes, so the action sets none:

- `HttpOnly` is always on, so page scripts cannot read the token.
- `SameSite` is `Lax` and `Path` is `/`.
- `Secure` is on when the request arrived over HTTPS, so the browser never sends the token over plain HTTP.

The [authentication reference](/reference/authentication#signing-in-and-out) gives the rule for an app behind a proxy.

</details>

## The signed-in user

Each sign-in gets a random token, and a store maps the token to a username:

```go include="/examples/login/tokens.go" region="tokens"
```

```go include="/examples/login/handler.go" region="authenticator"
```

`NewCookieAuthenticator` reads the cookie and asks the store's `lookup` for the user. The authenticator treats a request with no cookie, or with a token the store does not know, as signed out.

`WithAuthCookieMaxAge(time.Hour)` makes the cookie last one hour. Without it, `SignIn` sets a cookie that the browser drops when it closes.

The handler passes the same authenticator to `WithAuthenticator` and to the controller, so the cookie name appears once.

`Mount` takes the user from `ctx.UserID()`. A signed-in page joins the user's topic, which [Sign out everywhere](#sign-out-everywhere) closes:

```go include="/examples/login/controller.go" region="mount"
```

All browsers of one user share one session group, so they share state.

## The welcome message

```go include="/examples/login/controller.go" region="onconnect"
```

When the WebSocket connects, `OnConnect` starts a goroutine for a signed-in user and returns straight away. Half a second later the goroutine calls `session.TriggerAction("serverWelcome", data)`, which is [server push](/recipes/server-push#pushing-from-a-goroutine).

## Logging out

```go include="/examples/login/controller.go" region="logout"
```

Logout is another `lvt-form:no-intercept` form and another action. It removes this browser's token from the store, `c.auth.SignOut(ctx)` expires the cookie, and the redirect lands on the login form. The user's other browsers stay signed in.

## Sign out everywhere

```html include="/examples/login/auth.html" region="buttons"
```

```go include="/examples/login/controller.go" region="everywhere"
```

`SignOutEverywhere` removes every token of the user from the store. Then `handler.Close` ends every connection on the user's topic with close code 4000 and the reason `signed out`.

The order matters. The client reconnects as soon as its connection closes, and the reconnect sends the old cookie. Because the token is gone, the authenticator treats that browser as signed out, and the page shows the login form without a reload.

`Close` needs the handler, which `tmpl.Handle` returns after the controller exists. So `Handler` stores it on the controller (`controller.live`).

## Before production

- **Keep tokens in a database.** The demo's store is a map in memory, so a restart signs everyone out, and a second server instance does not see the tokens.
- **Hash passwords.** Store bcrypt or argon2 hashes and compare with `subtle.ConstantTimeCompare`.

## Next steps

- [Authentication reference](/reference/authentication#cookie-operations) — the cookie and redirect methods in full.
- [Todos](/recipes/todos/) — sign-in through `BasicAuthenticator`, and a list per user.
- [Flash Messages](/recipes/ui-patterns/feedback/flash-messages) — the message a wrong password shows, on its own.
