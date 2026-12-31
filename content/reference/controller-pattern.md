---
title: "Controller and state"
description: "Split an app into a controller shared by every user and a state copied for each session, then hook into page loads, connects and closes with Mount, OnConnect and OnDisconnect."
---

# Controller and state

Split an app into two values: a controller that every user shares, and a state that each open page gets its own copy of. Then run code when a page loads, when its WebSocket connects, and when it closes.

## Controller and state types

```go
// One controller for every user: database handles, loggers, clients.
type TodoController struct {
    DB     *sql.DB
    Logger *slog.Logger
}

// One state per open page: plain data the templates render.
type TodoState struct {
    Items  []Todo
    Filter string
}

func (c *TodoController) Add(state TodoState, ctx *livetemplate.Context) (TodoState, error) {
    state.Items = append(state.Items, Todo{Title: ctx.GetString("title")})
    return state, nil
}

handler := tmpl.Handle(&TodoController{DB: db, Logger: logger}, livetemplate.AsState(&TodoState{}))
http.Handle("/", handler)
```

`Handle` keeps the controller as it is and clones `TodoState` for each page that opens. Return an error and the state stays as it was before the action ([Validation and errors](/reference/error-handling)).

<details class="more">
<summary>What goes where</summary>

Anything that holds a connection, a lock or a pointer to a service goes on the controller. Anything a template renders goes on the state. Data every user sees, such as a shared list, lives on the controller behind a `sync.Mutex`, and each action copies what it needs into the state.

A test catches the usual slip:

```go
func TestState(t *testing.T) {
    livetemplate.AssertPureState[TodoState](t) // fails if TodoState holds a *sql.DB, *slog.Logger and so on
}
```

It is a heuristic. It knows the common dependency types, not every type that will not serialise.

</details>

## The action signature

```go
func (c *TodoController) Add(state TodoState, ctx *livetemplate.Context) (TodoState, error) {
    if err := c.DB.InsertTodo(ctx, todo); err != nil { // ctx is a context.Context
        return state, err
    }
    return state, nil
}
```

`ctx` embeds `context.Context`, so pass it to the database and to outbound calls. When the request ends or the connection drops, the context cancels them.

Use `context.Background()` only for work that has to outlive the request, such as a goroutine the action starts.

## When each method runs

```mermaid
%%{init: {"theme": "base", "themeVariables": {"primaryColor": "#FFFFFF", "primaryBorderColor": "#CED6DF", "primaryTextColor": "#0F1A2B", "lineColor": "#5A6472", "fontFamily": "Go, sans-serif", "fontSize": "15px"}}}%%
flowchart TD
    get["Browser loads the page"] e1@--> m1["Mount"]
    m1 e2@--> html["Page arrives as HTML"]
    html e3@--> ws["WebSocket opens"]
    ws e4@--> m2["Mount, then OnConnect"]
    m2 e5@--> act["Button press: the action runs"]
    act e6@--> patch["Page is patched"]
    patch e7@--> bye["Tab closes: OnDisconnect"]
    e1@{ animate: true }
    e2@{ animate: true }
    e3@{ animate: true }
    e4@{ animate: true }
    e5@{ animate: true }
    e6@{ animate: true }
    e7@{ animate: true }
    classDef browser fill:#DDF4FB,stroke:#00ADD8,stroke-width:2px,color:#0F1A2B
    classDef server fill:#FFF4B8,stroke:#C79A00,stroke-width:2px,color:#0F1A2B
    classDef result fill:#DDF5E6,stroke:#1F9D63,stroke-width:2px,color:#0F1A2B
    class get,ws browser
    class m1,m2,act,bye server
    class html,patch result
```

| What happens | Methods that run | Helper that is true |
|---|---|---|
| Page load (HTTP GET) | `Mount` | `ctx.IsInitialMount()` |
| Form POST over HTTP, with or without JavaScript | `Mount`, then the action | none |
| WebSocket connects | `Mount`, then `OnConnect` | `ctx.IsNewConnect()` or `ctx.IsReconnect()` |
| Action over the WebSocket | the action only | none |
| Another tab of the session changed an `lvt:"persist,sync"` field ([Sessions](/guides/sessions#fields-that-follow-the-other-tabs)) | `Mount` | The one that was true when this WebSocket connected |
| Navigate to a new query string ([Navigation](/reference/navigate)) | `Mount` | The one that was true when this WebSocket connected |
| WebSocket closes | `OnDisconnect` | none |

All three lifecycle methods are optional. `Mount` runs most often, so keep it cheap.

### Mount

```go
func (c *TodoController) Mount(state TodoState, ctx *livetemplate.Context) (TodoState, error) {
    items, err := c.DB.GetTodosForUser(ctx, ctx.UserID())
    if err != nil {
        return state, fmt.Errorf("load todos: %w", err)
    }
    state.Items = items

    if ctx.IsInitialMount() {
        // First page load only: not on POSTs, not on WebSocket connects.
        c.Metrics.PageViews.Inc()
    }
    return state, nil
}
```

The browser waits for `Mount`, so a slow query there holds the page. Put it into `Async`, and the page shows at once ([Slow Page](/recipes/apps/slow-page)).

A `Mount` error on a page load answers with HTTP 500, and `ErrNotFound` with a 404.

`Mount` is also where a connection subscribes to a topic ([Sync across tabs and users](/recipes/pubsub)). Return the error of `Subscribe`, and a user without the right gets a 403. Call `Subscribe` in each `Mount`, without a check of `ctx.IsInitialMount()`. A page load that skips it can show the data to a person without the right.

<details class="more">
<summary>Why not check ctx.Action() == ""</summary>

Inside `Mount`, `ctx.Action()` is always `""`: on a page load, on a form POST, on a WebSocket connect and on a navigate. The form POST's action runs after `Mount`, with its own context. So `if ctx.Action() == ""` in `Mount` is always true and guards nothing. Use `ctx.IsInitialMount()` for page-load-only work.

</details>

### OnConnect

```go
func (c *ChatController) OnConnect(state ChatState, ctx *livetemplate.Context) (ChatState, error) {
    if ctx.IsNewConnect() {
        c.metrics.NewSessions.Inc() // no saved state for this session yet
    }
    return state, nil
}
```

The server logs an error from here and the connection carries on. Background work that pushes updates usually starts here ([Server push and slow work](/recipes/server-push)).

<details class="more">
<summary>What IsReconnect means</summary>

`ctx.IsReconnect()` is true when the server restored the session's saved state for this connect. Saving needs at least one state field marked to persist ([Sessions](/guides/sessions)). Without one, there is nothing to restore and `IsReconnect()` is always false.

The first WebSocket after a page load restores what the page load saved, and sees `IsReconnect() == true` too. `IsNewConnect()` is true only when no saved state existed, and the two never hold at once. No pair of helpers tells the first WebSocket after a page load from one that came back after a dropped network. When that matters, keep a flag in the state.

</details>

### OnDisconnect

```go
func (c *TodoController) OnDisconnect() {
    c.Logger.Info("websocket closed")
}
```

`OnDisconnect` takes no arguments and runs on the shared controller, so it cannot tell which session closed. Work that belongs to one connection is better cancelled through that connection's context.

## State methods in templates

```go
func (s TodoState) ActiveCount() int {
    n := 0
    for _, t := range s.Items {
        if !t.Done { n++ }
    }
    return n
}
```

```html
<p>{{.ActiveCount}} left</p>
```

A method without arguments renders like a field. It runs one time in an update, when the first part of the page needs it. If it returns an error, the page load or the update stops, and the browser keeps the last correct page.

Give a method arguments to compute something for each row:

```go
func (s BoardState) Class(id string) string {
    if s.Selected[id] {
        return "row selected"
    }
    return "row"
}
```

```html
{{range .Rows}}
  <div data-key="{{.ID}}" class="{{$.Class .ID}}">{{.Label}}</div>
{{end}}
```

`$` is the state, also inside a range. A method must only read the state. Do slow work, such as a database query, in an action.

## Live input with Change

```go
func (c *Controller) Change(state State, ctx *livetemplate.Context) (State, error) {
    if ctx.Has("name") {
        state.Name = ctx.GetString("name")
    }
    return state, nil
}
```

If the controller has a `Change` method, each field with a `name` calls it when the user changes the field. A text waits for a pause of 300 ms in the typing. A checkbox, a radio button and a `<select>` go at once. Set `lvt-mod:debounce="500"` on a text field to change its pause.

Each call has only the field that changed, so ask with `ctx.Has`. It needs JavaScript. Without it, the fields arrive at the submit.

These fields do not go to `Change`:

- A field with its own `lvt-on:input` or `lvt-on:change`. It runs only that action.
- A password, also while the page shows it as text, and a file.
- A field with `autocomplete="current-password"`, `autocomplete="one-time-code"` or a name for card data, such as `autocomplete="cc-number"`.
- A field with [`data-lvt-redact`](/reference/client-attributes#redacted-fields).
- A field inside `lvt-ignore`, or in a form with `lvt-form:no-intercept`.

### Keep secrets out of Change

```html
<input type="password" name="pin">
<input name="card" autocomplete="cc-number">
<input name="passport" data-lvt-redact>
```

The client cannot know that a plain text field has a secret in it. So a field for a card number, a PIN or an access token goes to `Change` while the user types, if nothing marks it. A text field that shows a password under a name of its own, such as `password_text`, goes there too. Mark each such field:

| Your action | Mark the field with |
|---|---|
| needs the value at the submit | `type="password"`, or the `autocomplete` name from the list above |
| must never get the value | `data-lvt-redact`. The submit then sends a placeholder too |

[Autosave](/recipes/ui-patterns/forms/autosave) shows which fields arrive in `Change` and which at the submit.

## Next steps

- [Validation and errors](/reference/error-handling): return an error from an action and show it by the field.
- [Sessions](/guides/sessions): which tabs share a state, and which fields survive a reload.
- [Server push and slow work](/recipes/server-push): update the page from a goroutine.

## Recipes and patterns

- [Live Preview](/recipes/ui-patterns/realtime/live-preview): `Change()` updates the page as you type.
- [Slow Page](/recipes/apps/slow-page): load slow data after the page shows.
- [Login](/recipes/login/): sign-in as a controller action, with a push from `OnConnect`.
- [Todos](/recipes/todos/): a controller backed by a database.

## Reference

- [Context](/reference/api#context): every `ctx` method.
- [Lifecycle methods](/reference/api#lifecycle-methods): the signatures of `Mount`, `OnConnect` and `OnDisconnect`.

## Appendix

### Static files next to the app

```go
http.Handle("/assets/", http.StripPrefix("/assets/", http.FileServer(http.Dir("assets"))))
http.Handle("/", handler)
```

The handler at `/` catches every path no other pattern claims, the WebSocket upgrade included. A longer prefix such as `/assets/` wins, so the files go there.

When pages reference files at arbitrary top-level paths, a prefix cannot separate them from the app's routes. Write a small wrapper in `main` that serves the file if it exists under a safe root and otherwise calls the handler.