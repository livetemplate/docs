---
title: "Authentication"
---

# Authentication

[Sessions](/guides/sessions#choosing-an-authenticator) explains session groups and how to pick an authenticator.

## The `Authenticator` interface

```go
type Authenticator interface {
    Identify(r *http.Request) (userID string, err error)
    GetSessionGroup(r *http.Request, userID string) (groupID string, err error)
}
```

Pass one to `livetemplate.WithAuthenticator(auth)`. The handler calls both methods on every HTTP request and every WebSocket handshake, `Identify` first.

| Method | Returns | On error |
|---|---|---|
| `Identify` | The user ID, or `""` for an anonymous visitor. It becomes `ctx.UserID()`. | `401 Unauthorized` |
| `GetSessionGroup` | The group ID. Requests with the same group ID share a session group. | `500 Internal server error` |

An authenticator that also implements `ChallengeAuthenticator` adds a `WWW-Authenticate` header to the `401`:

```go
type ChallengeAuthenticator interface {
    WWWAuthenticate() string // for example `Basic realm="LiveTemplate"`
}
```

`GetSessionGroup` is the only isolation between users.

## Built-in authenticators

| | `AnonymousAuthenticator` (default) | `BasicAuthenticator` |
|---|---|---|
| Create | `&livetemplate.AnonymousAuthenticator{}` | `livetemplate.NewBasicAuthenticator(validate)` |
| `Identify` returns | `""` | The username from the `Authorization: Basic` header |
| `Identify` fails when | Never | The header is missing, `validate` returns `false`, or `validate` returns an error |
| Group ID | The `livetemplate-id` cookie if its value starts with `anon-`, or a new random ID | The username |
| Challenge | None | `Basic realm="LiveTemplate"`. Set the `Realm` field to change it. |

`validate` is `func(username, password string) (bool, error)`.

A new anonymous group ID starts with `anon-`. The authenticator ignores a cookie value without the prefix, so a visitor cannot name a signed-in user's group.

`BasicAuthenticator` sends the password in base64 on every request and has no limit on attempts. Serve it over HTTPS, and limit attempts in a middleware in front of the handler.

### `CookieAuthenticator`

`NewCookieAuthenticator(name, lookup)` identifies users by a token cookie, such as a session token or a PocketBase token. `lookup` turns the token into a user ID:

```go
auth := livetemplate.NewCookieAuthenticator("session_token",
    func(ctx context.Context, token string) (string, error) {
        return sessions.UserFor(ctx, token) // your session store
    })
tmpl := livetemplate.Must(livetemplate.New("app",
    livetemplate.WithAuthenticator(auth)))
```

- A signed-in user's group is `user:` plus the user ID, so all tabs and devices of the user share one session.
- A request with no cookie, or with a token that `lookup` rejects, counts as signed out and gets the anonymous group.
- If `lookup` returns an error that wraps `livetemplate.ErrAuthUnavailable`, the page, a form post and the WebSocket get the status 503, and the log has the error. Return it when the session store is down, so that an outage does not show signed-in users the signed-out page. Any other error signs the request out.
- `lookup` runs on every HTTP request and WebSocket connect. If it queries a database, cache the result for a short time.

[Login](/recipes/login/#the-signed-in-user) uses it. It needs livetemplate v0.29.0 or later.

#### Signing in and out

```go
// Login action
if err := auth.SignIn(ctx, token); err != nil {
    return state, err
}
return state, ctx.Redirect("", http.StatusSeeOther)

// Logout action
if err := auth.SignOut(ctx); err != nil {
    return state, err
}
```

`SignIn` picks the cookie attributes:

| Attribute | Value |
|---|---|
| `Path` | `/` |
| `HttpOnly` | Always on, so page scripts cannot read the token |
| `SameSite` | `Lax` |
| `Secure` | On when the request arrived over HTTPS, so the browser never sends the token over plain HTTP |
| `Max-Age` | Absent, so the browser drops the cookie when it closes. `WithAuthCookieMaxAge(d)` on the constructor sets a lifetime. |

- A request counts as HTTPS when it arrived over TLS. It also counts when the template trusts forwarded headers and `X-Forwarded-Proto` says `https`. A forged header cannot turn `Secure` off on a TLS request.
- If the app runs behind a proxy with `WithTrustForwardedHeaders(false)`, `SignIn` and `SignOut` leave `Secure` off. Set and remove the cookie with `ctx.SetCookie` there.
- `SignIn` returns `ErrEmptyAuthToken` for an empty token.
- Both methods return an error when the cookie name is empty or not valid. `SignIn` also returns one when the token has a character that a cookie cannot hold, such as `;`.
- Both methods return `ErrNoHTTPContext` on a WebSocket action, as the [cookie methods](#cookie-operations) do.
- `SignOut` expires the cookie with the same `Path`, `HttpOnly`, `SameSite` and `Secure` values. A browser removes a cookie whose name starts with `__Host-` or `__Secure-` only when the expired cookie has `Secure`.

- `SignOut` ends the session of the browser, so its other tabs load again without the user. `SignIn` does the same for a guest and for a different user. A user who signs in again keeps the page and the typed text in the open tabs, also if the login ran out before.

An app that needs other attributes sets the cookie with `ctx.SetCookie`. It then calls `ctx.EndSession()` in the same action.

#### Your own login handler

```go
func EndSession(w http.ResponseWriter, r *http.Request)
```

If an HTTP handler of your own signs users in or out, call `livetemplate.EndSession` there. [Sessions](/guides/sessions#when-a-user-signs-out) shows both handlers. LiveTemplate cannot see your login. Without the call, the open tabs keep the page of the last user.

- Call it after you change the login, and answer with a redirect to a page that loads the client. This page tells the other tabs of the browser.
- The request must come from the browser of the user, on the host of your pages. If a different site sends a `POST` to your callback, the browser sends no cookie. Redirect to an address of your own first, and call it there.
- Give each handler behind the login an `Authenticator`. Without one, each visitor is a guest for LiveTemplate, and a guest loses the text in the open tabs at each sign-in.
- If middleware checks the login, let a `HEAD` request through as a `GET` request. An open tab uses it to ask who is at the browser.
- If two people share one user ID, they are one person for LiveTemplate. With two `Authenticator`s, for example for customers and for staff, give each person a different ID in both.
- `Identify` must give a user the same ID for each request. With a new ID each time, the page loads again and its clicks without a WebSocket get the status 410.

## The cookies

LiveTemplate sets two cookies. `livetemplate-id` holds the group of a guest. `livetemplate-session` holds a random name for the session of the browser, and it gets a new one at each sign-out. A page works only for the person that it came from. Over HTTPS its name is `__Host-livetemplate-session`, so a different subdomain cannot set it.

| Attribute | `livetemplate-session` |
|---|---|
| `Path` | `/` |
| `HttpOnly` | Yes |
| `SameSite` | `Lax` |
| `Secure` | On over HTTPS |
| `Max-Age` | Absent, so the browser drops the cookie when it closes |

Do not put a page into a shared cache, such as a CDN. The page belongs to one browser, and each other browser connects about one second later.

The handler sets the cookie `livetemplate-id` on a response where the request's cookie does not already hold the group ID. It skips a signed-in request unless the group is an anonymous one, so a user's group never reaches the cookie.

| Attribute | Value |
|---|---|
| Name | `livetemplate-id` |
| Value | The group ID that `GetSessionGroup` returned |
| `Path` | `/` |
| `HttpOnly` | Yes |
| `SameSite` | `Lax` |
| `Secure` | Not set |
| `Max-Age` | 365 days. `livetemplate.WithCookieMaxAge(d)` changes it. |

The handler sets it for every authenticator, the anonymous one included.

## Cookie operations

These methods set any cookie with the attributes you choose. For the sign-in cookie of a `CookieAuthenticator`, [`SignIn` and `SignOut`](#signing-in-and-out) do it in one call.

```go
func (c *AuthController) Login(state AuthState, ctx *livetemplate.Context) (AuthState, error) {
    // ...check the password...
    err := ctx.SetCookie(&http.Cookie{
        Name:     "session_token",
        Value:    token,
        Path:     "/",
        HttpOnly: true,
        Secure:   true,
        SameSite: http.SameSiteStrictMode,
        MaxAge:   86400 * 30,
    })
    if err != nil {
        return state, err
    }
    return state, ctx.Redirect("/dashboard", http.StatusSeeOther)
}
```

| Method | Effect |
|---|---|
| `ctx.IsHTTP() bool` | `true` when the action arrived as an HTTP `POST` |
| `ctx.SetCookie(cookie) error` | Adds a `Set-Cookie` header to the response |
| `ctx.GetCookie(name) (*http.Cookie, error)` | Reads a cookie from the request. Returns `http.ErrNoCookie` if it is not there. |
| `ctx.DeleteCookie(name) error` | Expires the cookie with `Max-Age=-1` on `Path=/`. A cookie set on another path stays. |
| `ctx.Redirect(target, code) error` | Sends a redirect. See [redirect targets](#redirect-targets). |

An action that arrives over the WebSocket has no response to write headers on. There, and in `Mount` and `OnConnect`, `IsHTTP` returns `false` and the other four return `ErrNoHTTPContext`. A login form has to post over HTTP, which `lvt-form:no-intercept` does in the [login recipe](/recipes/login/).

## Redirect targets

| Target | Result |
|---|---|
| `/dashboard` | Accepted. A path from the root of the site. |
| `settings`, `./settings`, `../list`, `.` | Accepted. The browser resolves it against the URL it requested. |
| `""` | Accepted. Reloads the current URL. |
| `https://evil.com`, `javascript:alert(1)`, `mailto:a@b.c` | `ErrInvalidRedirectURL`: it has a scheme |
| `//evil.com` | `ErrInvalidRedirectURL`: it names a host |
| `/\evil.com`, `\\evil.com` | `ErrInvalidRedirectURL`: browsers read the backslashes as `//` |
| `foo:bar` | `ErrInvalidRedirectURL`: `foo:` parses as a scheme. Write `./foo:bar`. |

The status code must be in the 300s, or `Redirect` returns `ErrInvalidRedirectCode`.

A relative target also works behind `http.StripPrefix`, where the handler does not know its own mount path.

<details class="more">
<summary>The empty target needs a trailing slash</summary>

The empty target resolves to the current directory. Mount the handler on a pattern that ends in a slash, such as `/account/`. Mounted on `/account` with no slash, the redirect lands on the parent path.

</details>

## Cross-site requests

The library has no CSRF token. An origin check and the cookie's `SameSite` attribute do that job, and they cover a form that posts with no JavaScript.

| Check | Applies to | A cross-site request gets |
|---|---|---|
| Origin check | The WebSocket handshake, and every HTTP request other than `GET` and `HEAD` | A `403`. For an HTTP request the body is `Forbidden: request origin not allowed`, and neither the authenticator nor `Mount` runs. |
| `SameSite=Lax` on `livetemplate-id` | A `POST` from another site that passes the origin check | No cookie from the browser, so the request lands in a new, empty group |

The origin check uses the first rule that matches:

| Order | Condition | Result |
|---|---|---|
| 1 | You set `CheckOrigin` on the Gorilla upgrader | Your function decides, for the WebSocket and for HTTP |
| 2 | `WithPermissiveOriginCheck()` or `WithDevMode(true)` | Every origin passes |
| 3 | The request has no `Origin` header | Passes |
| 4 | `WithAllowedOrigins(list)` | Passes if `Origin` equals an entry exactly |
| 5 | None of the above | Passes if `Origin` equals the request's own scheme and `Host` |

<details class="more">
<summary>Rule 5 behind a proxy, and without one</summary>

Rule 5 reads the scheme from `X-Forwarded-Proto`, then from `Forwarded`, then from whether the connection uses TLS. If clients reach the server with no proxy in front, they can forge those headers, so turn them off with `WithTrustForwardedHeaders(false)`.

If a proxy rewrites `Host`, rule 5 fails for every browser. List the public origin with `WithAllowedOrigins`.

</details>

Rule 3 is the catch. A browser sends `Origin` on every cross-site `POST`, but a script outside a browser can leave it out. The origin check stops another site from using a visitor's browser. It does not authenticate the caller.

These checks cover the cookies of LiveTemplate. A cookie you set yourself needs its own `SameSite` attribute.

## Custom authenticator patterns

For a token in a cookie, use [`CookieAuthenticator`](#cookieauthenticator). Write your own authenticator when the user comes from somewhere else. Each of these falls back to the anonymous group for a visitor who has not signed in:

```go
var anonymous livetemplate.AnonymousAuthenticator

func groupFor(r *http.Request, userID string) (string, error) {
    if userID == "" {
        return anonymous.GetSessionGroup(r, "")
    }
    return userID, nil
}
```

This needs livetemplate v0.27.2 or later.
### JWT in a cookie

A JWT is a token in a cookie, so `CookieAuthenticator` reads it. The lookup checks the signature and returns the subject:

```go
livetemplate.WithAuthenticator(livetemplate.NewCookieAuthenticator("token",
    func(_ context.Context, raw string) (string, error) {
        token, err := jwt.Parse(raw, func(t *jwt.Token) (interface{}, error) {
            return secretKey, nil
        }, jwt.WithValidMethods([]string{"HS256"}))
        if err != nil {
            return "", err // signed out
        }
        return token.Claims.GetSubject()
    }))
```

The token travels in a cookie because a browser cannot add an `Authorization` header to a WebSocket handshake.

### Session cookie from your middleware

```go
type SessionAuthenticator struct {
    Sessions sessions.Store
}

func (a *SessionAuthenticator) Identify(r *http.Request) (string, error) {
    session, err := a.Sessions.Get(r, "session-name")
    if err != nil {
        return "", nil // anonymous
    }
    userID, _ := session.Values["user_id"].(string)
    return userID, nil
}

func (a *SessionAuthenticator) GetSessionGroup(r *http.Request, userID string) (string, error) {
    return groupFor(r, userID)
}
```

### One group per tenant

Every member of a workspace shares one group. `Identify` is the same as in the session cookie version.

```go
func (a *TenantAuthenticator) GetSessionGroup(r *http.Request, userID string) (string, error) {
    // "acme.example.com" -> "acme"
    if tenant, _, ok := strings.Cut(r.Host, "."); ok {
        return tenant, nil
    }
    return groupFor(r, userID)
}
```

Check that the user belongs to the tenant before returning its group. This version trusts the host name alone.

## Next steps

- [Session reference](/reference/session): when the server saves a group's persisted fields, and the stores that hold them.
- [Configuration](/reference/configuration): every option and environment variable.
- [Login](/recipes/login/): a form that sets a cookie and redirects.
