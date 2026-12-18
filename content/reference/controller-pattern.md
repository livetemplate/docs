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

`Handle` keeps the controller as it is and clones `TodoState` for each page that opens. An action gets that page's state by value and returns the next one. Return an error and the state stays as it was before the action ([Validation and errors](/reference/error-handling)).

<details class="more">
<summary>What goes where</summary>

Anything that holds a connection, a lock or a pointer to a service goes on the controller. Anything a template renders goes on the state. Data every user sees, such as a shared list, lives on the controller behind a `sync.Mutex`, and each action copies what it needs into the state.

A test catches the usual slip:

```go
func TestState(t *testing.T) {
    livetemplate.AssertPureState[TodoState](t) // fails if TodoState holds a *sql.DB, *slog.Logger and so on
}
```

It is a heuristic. It knows the common dependency types, not every type that won't serialise.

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

Every action has this shape: pointer receiver, state by value, `*livetemplate.Context`, then the state and an error back. `ctx` embeds `context.Context`, so pass it to the database and to outbound calls. When the request ends or the connection drops, they are cancelled with it.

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

The page loads over HTTP, then the client opens a WebSocket ([Transports and no JavaScript](/recipes/progressive-enhancement/)). `Mount` runs for both.

| What happens | Methods that run | Helper that is true |
|---|---|---|
| Page load (HTTP GET) | `Mount` | `ctx.IsInitialMount()` |
| Form POST over HTTP, with or without JavaScript | `Mount`, then the action | none |
| WebSocket connects | `Mount`, then `OnConnect` | `ctx.IsNewConnect()` or `ctx.IsReconnect()` |
| Action over the WebSocket | the action only | none |
| Another tab of the session changed an `lvt:"persist,sync"` field ([Sessions](/guides/sessions#fields-that-follow-the-other-tabs)) | `Mount` | The one that was true when this WebSocket connected |
| Navigate to a new query string ([Navigation](/reference/navigate)) | `Mount` | The one that was true when this WebSocket connected |
| WebSocket closes | `OnDisconnect` | — |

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
        state.Loading = true
    }
    return state, nil
}
```

Load what the page needs here. A `Mount` error on a page load answers with HTTP 500. `Mount` is also where a connection subscribes to a topic ([Sync across tabs and users](/recipes/pubsub)).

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

`OnConnect` runs after `Mount` each time a WebSocket connects, reconnects included. The server logs an error from here and the connection carries on. Background work that pushes updates usually starts here ([Server push and slow work](/recipes/server-push)).

<details class="more">
<summary>What IsReconnect means</summary>

`ctx.IsReconnect()` is true when the server restored the session's saved state for this connect. Saving needs at least one state field marked to persist ([Sessions](/guides/sessions)). Without one, there is nothing to restore and `IsReconnect()` is always false.

So it is not "a WebSocket existed before". The first WebSocket after a page load restores what the page load saved, and sees `IsReconnect() == true` too. `IsNewConnect()` is true only when no saved state existed, and the two never hold at once. No pair of helpers tells the first WebSocket after a page load from one that came back after a dropped network. When that matters, keep a flag in the state.

</details>

### OnDisconnect

```go
func (c *TodoController) OnDisconnect() {
    c.Logger.Info("websocket closed")
}
```

`OnDisconnect` takes no arguments and runs on the shared controller, so it can't tell which session closed. Work that belongs to one connection is better cancelled through that connection's context.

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

A zero-argument method on the state renders like a field. It runs before each render, and only if a template names it. A method that returns `(T, error)` and fails is left out, with a warning in the log.

<details class="more">
<summary>Conditional references and side effects</summary>

- **A name in the template is enough to run it.** `{{if .Show}}{{.Expensive}}{{end}}` calls `Expensive()` on every render even while `.Show` is false. Keep slow work in an action.
- **Keep them free of side effects.** When the library calls them is its own business. A state method should compute a view of the state, not write anything.

Methods that take an argument work differently; the [appendix](#methods-that-take-arguments-view-helpers) has them.

</details>

## Live input with Change

```go
func (c *Controller) Change(state State, ctx *livetemplate.Context) (State, error) {
    if ctx.Has("name") {
        state.Name = ctx.GetString("name")
    }
    return state, nil
}
```

Give the controller a `Change` method and every input whose value comes from the template (`value="{{.Name}}"`) calls it as the user types, debounced 300 ms. The method reads whichever fields arrived. It needs JavaScript; without it, input arrives on submit.

## Next steps

- [Validation and errors](/reference/error-handling) — return an error from an action and show it by the field.
- [Sessions](/guides/sessions) — which tabs share a state, and which fields survive a reload.
- [Server push and slow work](/recipes/server-push) — update the page from a goroutine.

## Recipes and patterns

- [Live Preview](/recipes/ui-patterns/realtime/live-preview) — `Change()` updates the page as you type.
- [Lazy Loading](/recipes/ui-patterns/loading/lazy-loading) — load slow data after the page shows.
- [Login](/recipes/login/) — sign-in as a controller action, with a push from `OnConnect`.
- [Todos](/recipes/todos/) — a controller backed by a database.

## Reference

- [Context](/reference/api#context) — every `ctx` method.
- [Lifecycle methods](/reference/api#lifecycle-methods) — the signatures of `Mount`, `OnConnect` and `OnDisconnect`.

## Appendix

### Methods that take arguments (view helpers)

```go
type RowViews struct{ selected map[string]bool }

func (v RowViews) Class(id string) string {
    if v.selected[id] {
        return "row selected"
    }
    return "row"
}

type BoardState struct {
    Rows  []Row
    Views RowViews
}
```

```html
{{range .Rows}}
  <div class="{{$.Views.Class .ID}}">{{.Label}}</div>
{{end}}
```

Put a method that takes an argument on a struct field, not on the state itself, and call it through the field. The library turns the state into a map before rendering, and `html/template` can't call an argument-taking method on a map entry: `{{.Class .ID}}` on the state fails with "Class is not a method but has arguments". A struct field keeps its methods. The error helpers, such as `{{.lvt.AriaInvalid "field"}}` ([Validation and errors](/reference/error-handling#showing-errors)), work the same way.

### Static files next to the app

```go
http.Handle("/assets/", http.StripPrefix("/assets/", http.FileServer(http.Dir("assets"))))
http.Handle("/", handler)
```

The handler at `/` catches every path no other pattern claims, the WebSocket upgrade included. A longer prefix such as `/assets/` wins, so the files go there. This is plain `net/http`.

When pages reference files at arbitrary top-level paths, a prefix can't separate them from the app's routes. Write a small wrapper in `main` that serves the file if it exists under a safe root and otherwise calls the handler. Which files to serve is the app's policy, so the library leaves it to you.
