---
title: "Sessions"
description: "Which tabs and users share a session group, how an authenticator picks the group, which state fields survive a reload, which ones follow the other tabs, and where the session store keeps them."
---

# Sessions

## Tabs in one browser share a session

<div class="recipe-side-by-side" style="display: grid; grid-template-columns: repeat(auto-fit, minmax(min(100%, 240px), 1fr)); gap: 1rem;">

```embed-lvt path="/apps/counter/" upstream="http://localhost:9091" session="guide-sessions" height="200px"
```

```embed-lvt path="/apps/counter/" upstream="http://localhost:9091" session="guide-sessions" height="200px"
```

</div>

Click `+1` on one counter, and the other ticks too.
```mermaid
%%{init: {"theme": "base", "themeVariables": {"primaryColor": "#FFFFFF", "primaryBorderColor": "#CED6DF", "primaryTextColor": "#0F1A2B", "lineColor": "#5A6472", "fontFamily": "Go, sans-serif", "fontSize": "15px"}}}%%
flowchart TD
    tab1["Tab 1 in your browser"] e1@--> grp["Same cookie, same group"]
    tab2["Tab 2 in your browser"] e2@--> grp
    grp e3@--> synced["Both tabs sync"]
    other["A second browser"] e4@--> own["New cookie, own group"]
    own e5@--> zero["Its counter starts at zero"]
    e1@{ animate: true }
    e2@{ animate: true }
    e3@{ animate: true }
    e4@{ animate: true }
    e5@{ animate: true }
    classDef browser fill:#DDF4FB,stroke:#00ADD8,stroke-width:2px,color:#0F1A2B
    classDef server fill:#FFF4B8,stroke:#C79A00,stroke-width:2px,color:#0F1A2B
    classDef result fill:#DDF5E6,stroke:#1F9D63,stroke-width:2px,color:#0F1A2B
    class tab1,tab2,other browser
    class grp,own server
    class synced,zero result
```

Every request, HTTP or WebSocket, passes through an authenticator that returns a session group ID. The default, `AnonymousAuthenticator`, keeps that ID in a `livetemplate-id` cookie, which the server sets on the first visit: `HttpOnly`, `SameSite=Lax`, one year. Every tab of the browser sends the cookie back, so every tab joins the same group.

A group is the boundary between users. One browser cannot reach another group's state, because the ID comes from its own cookie and never from the URL.

<details class="more">
<summary>When a browser gets a new group</summary>

- Cleared cookie, private window or another browser. A new group ID, and the old state is out of reach.
- Server restart. The cookie survives, but the default store lives in memory, so the group starts fresh.

`WithCookieMaxAge` changes the one-year lifetime.

</details>

## What a group shares

A group shares three things: the cookie, the saved fields of the state, and `ctx.SelfTopic()`, a topic for [publishing](/recipes/pubsub) to its own tabs.

The two counters follow each other because the tag on `Counter` has the word `sync`:

```go include="/examples/counter/counter.go" region="state"
```

## Choosing an authenticator

| Authenticator | Session group | `ctx.UserID()` |
|---|---|---|
| `AnonymousAuthenticator` (default) | One per browser, from the cookie | `""` |
| `BasicAuthenticator` | One per user: the group ID is the username | The username |
| Your own | Whatever `GetSessionGroup` returns | Whatever `Identify` returns |

```go
auth := livetemplate.NewBasicAuthenticator(func(username, password string) (bool, error) {
    return db.ValidateUser(username, password)
})
tmpl, err := livetemplate.New("app", livetemplate.WithAuthenticator(auth))
```

With `BasicAuthenticator`, a user's tabs share a group on every device they sign in from. A request without valid credentials gets a `401` and a `WWW-Authenticate` challenge. It sends credentials in plain base64 and has no rate limit, so serve it over HTTPS and limit attempts in front of it.

An authenticator of your own implements two methods:

```go
type Authenticator interface {
    Identify(r *http.Request) (userID string, err error)
    GetSessionGroup(r *http.Request, userID string) (groupID string, err error)
}
```

Most map one user to one group. A shared workspace can return the same group ID for every member. The catch is that `GetSessionGroup` is the only isolation there is: return a constant and every visitor lands in one group. On a public site, any stranger's clicks land in every reader's view. [Custom authenticator patterns](/reference/authentication#custom-authenticator-patterns) has JWT, multi-tenant and session-cookie versions.

## Fields that survive a reload

```go
type TodoState struct {
    // Saved to the session store, restored on reload
    Filter string `json:"filter" lvt:"persist"`
    Page   int    `json:"page" lvt:"persist"`

    // Zero on every load, filled by Mount
    Items []Todo `json:"items"`
}
```

The server saves a field tagged `lvt:"persist"` to the session store after each successful action. On a reload, a reconnect or a new tab, the server restores it before `Mount` runs. Untagged fields start at their zero value, and `Mount` loads them from the database or the URL.

Keep the persisted fields small: UI state such as a filter, a page number or a draft. Without them, a form post with no JavaScript would reload the page and lose the filter.

<details class="more">
<summary>A different path starts fresh</summary>

Persisted fields survive a reload of the same URL and a reconnect. On a `GET` to a different path, the group starts from fresh state, which overwrites the stored fields. Going back to the first path does not bring the old values back.

</details>

<details class="more">
<summary>What not to persist</summary>

The session store is not an app database. The in-memory store loses every group when the process restarts. And the group comes from a cookie, so the same person on a second device gets a different group under `AnonymousAuthenticator`.

Data that must outlive a restart or follow a user across devices, such as saved documents or preferences, belongs in your own database, loaded in `Mount`.

</details>

## Fields that follow the other tabs

```go
type TodoState struct {
    // Survives a reload, and is the same in every open tab
    ShowDone bool `json:"show_done" lvt:"persist,sync"`

    // Survives a reload, and each tab keeps its own
    Filter string `json:"filter" lvt:"persist"`
}
```

When an action changes a `sync` field, each open tab of the group on the same path takes the saved `sync` fields and runs `Mount` again. The app has no code for it.

Leave the word out for a value that belongs to one tab, such as a search, a page number, or the row that a delete dialog is about to delete.

<details class="more">
<summary>Two tabs at the same time</summary>

When two tabs change the same `sync` field at the same time, the last write wins.

A group has one saved copy of each field, not one per tab. So after a reload, a tab shows the filter that the last active tab saved.

</details>

## When a user signs out

```go
func logout(w http.ResponseWriter, r *http.Request) {
	http.SetCookie(w, &http.Cookie{Name: "login", Path: "/", MaxAge: -1})
	livetemplate.EndSession(w, r)
	http.Redirect(w, r, "/", http.StatusSeeOther)
}
```

A sign-out ends the session of the browser. Each open tab of this browser then loads its page again and starts fresh. So the next person at the same computer cannot see or use a page of the last user. The other devices of the user stay signed in.

A login that runs out is not a sign-out. The open tabs stay, and your methods run without a user ID.

If the same user signs in again, the open tabs keep their page and the typed text. If a different user signs in, they load again. LiveTemplate asks your [`Authenticator`](/reference/authentication) for the user ID. While it asks, the tab hides for a moment and sends nothing.

| How your app signs users in and out | What ends the session |
|---|---|
| `CookieAuthenticator` | `SignOut` and `SignIn` do it. You write nothing |
| A LiveTemplate action of your own | `ctx.EndSession()` |
| Your own HTTP handler, as above | `livetemplate.EndSession(w, r)` |

If you use the function in a handler, keep this order: first remove the login, also in your database, then end the session, and then redirect to a page of your app.

Call it in your login handler too. The tabs that a guest had open then show the user:

```go
func login(w http.ResponseWriter, r *http.Request) {
	// Check the password and create a token first.
	http.SetCookie(w, &http.Cookie{Name: "login", Value: token, Path: "/", HttpOnly: true})
	livetemplate.EndSession(w, r)
	http.Redirect(w, r, "/", http.StatusSeeOther)
}
```

<details class="more">
<summary>What goes away with a session</summary>

- Text that somebody typed in an open tab and did not send. The tabs of a user who signs in again keep it.
- The saved fields of the group, if you call `ctx.EndSession()` or `livetemplate.EndSession`. `SignIn` and `SignOut` keep the saved fields of a user.
- The saved fields of a guest who signs in, because a user has a different group. Keep the cart of a guest in your database, under a cookie of your own.

</details>

<details class="more">
<summary>Several apps, and several servers</summary>

- Two apps on one host share the session of the browser. A sign-out in one of them also ends the session in the other one. A user with a login there keeps the login and the page. A guest there starts fresh. On `localhost`, all ports are one host.
- A page at `http` and a page at `https` have two sessions, so a sign-out in one does not close the other.
- If the WebSocket is at a different host than the page, it does not get the session cookie. A sign-out then closes it only if your login cookie goes to both hosts.
- With a [broadcaster](/guides/scaling), the tabs on all servers close. Without one, the tabs of the browser tell each other when one of them shows a page of the new session.
- To sign a user out on every device, use `handler.Close`, as [Login](/recipes/login/#sign-out-everywhere) shows.

</details>

## Session stores

| Store | Where groups live | Use it for |
|---|---|---|
| `MemorySessionStore` (default) | The process's memory. It removes idle groups after 24 hours | One instance |
| `RedisSessionStore` | Redis | Several instances, or groups that outlive a restart |

```go
store := livetemplate.NewRedisSessionStore(redisClient)
tmpl, err := livetemplate.New("app", livetemplate.WithSessionStore(store))
```

[Scaling](/guides/scaling) covers running Redis with several instances. The [session reference](/reference/session#session-store-interface) lists each store's options and the contract a custom store must keep.

## Next steps

- [Sync across tabs and users](/recipes/pubsub): reach other users, and share data outside the state.

## Recipes and patterns

- [Shared Notepad](/recipes/shared-notepad/): one group per user, behind `BasicAuthenticator`.
- [Login](/recipes/login/): a sign-in cookie set from an action.
- [Reconnection Recovery](/recipes/ui-patterns/realtime/reconnection): persisted fields after a dropped connection.

## Reference

- [Session](/reference/session): store options, the persistence schedule and connection limits.
- [Authentication](/reference/authentication): sign-in, cookies and redirects from actions.
