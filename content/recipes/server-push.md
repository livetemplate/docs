---
title: "Server push and slow work"
description: "Keep the page responsive while slow work runs with Async and .lvt.Pending, push updates from background goroutines with session.TriggerAction, and reach many sessions at once with handler.Publish."
---

# Server push and slow work

Keep a page responsive while a slow call runs, and update live pages from work the server starts on its own: a timer, a background job, a webhook.

## Slow work from a click

```embed-lvt path="/apps/greet-async/" upstream="http://localhost:9091" height="130px"
```

Type a name and press the button.

```go include="/examples/greet-async/greet.go"
```

```html
<button {{if .lvt.Pending}}type="button" aria-busy="true" disabled{{else}}name="greet"{{end}}>
    {{if .lvt.Pending}}Loading...{{else}}Say hi{{end}}
</button>
```

`.lvt.Pending` is true on the render that follows the action and false once `apply` has run.

<details class="more">
<summary>What Async does for you, and its limits</summary>

- The connection closing cancels it: `work` gets a `context.Context` that ends when the connection closes, and `apply` then never runs.
- `apply` sees the latest state, including edits from actions that ran while `work` did. Change only the fields it owns.
- Only the connection that clicked re-renders. For the session's other tabs, take `session := ctx.Session()` in the action and call `session.TriggerAction` from `apply` ([below](#pushing-from-a-goroutine)).
- It works in actions, in `Mount` and in `OnConnect`. The library ignores and logs `Async` in an action that a `Publish` or `TriggerAction` started.
- In an action, it needs a WebSocket. Without one the work is dropped, and the page shows only what the action itself changed ([Transports and no JavaScript](/recipes/progressive-enhancement/)). In `Mount`, it works without a WebSocket too ([below](#slow-data-when-the-page-opens)).
- `apply` has no `*Context`, so it cannot set a flash, a cookie or a redirect. Use two actions and `TriggerAction` for that, as [Async operations](/recipes/ui-patterns/loading/async-operations) does.

</details>

## Slow data when the page opens

Call `Async` in `Mount`. The browser shows the page at once, and the report comes 3 seconds later:

```go include="/examples/slow-page/slow_page.go" region="mount"
```

[Slow Page](/recipes/apps/slow-page) has the full app, with an error, a "Try again" and a page without JavaScript.

## Pushing from a goroutine

```mermaid
%%{init: {"theme": "base", "themeVariables": {"primaryColor": "#FFFFFF", "primaryBorderColor": "#CED6DF", "primaryTextColor": "#0F1A2B", "lineColor": "#5A6472", "fontFamily": "Go, sans-serif", "fontSize": "15px"}}}%%
flowchart TD
    press["Click Start Timer"] e1@--> start["StartTimer starts a goroutine"]
    start e2@--> trig["Each second: TriggerAction(tick)"]
    trig e3@--> tick["Tick runs on each tab of the session"]
    tick e4@--> seen["Every tab shows the new count"]
    e1@{ animate: true }
    e2@{ animate: true }
    e3@{ animate: true }
    e4@{ animate: true }
    classDef browser fill:#DDF4FB,stroke:#00ADD8,stroke-width:2px,color:#0F1A2B
    classDef server fill:#FFF4B8,stroke:#C79A00,stroke-width:2px,color:#0F1A2B
    classDef result fill:#DDF5E6,stroke:#1F9D63,stroke-width:2px,color:#0F1A2B
    class press browser
    class start,trig,tick server
    class seen result
```

```embed-lvt path="/apps/ui-patterns/realtime/server-push" upstream="http://localhost:9091" height="400px"
```

```go include="/examples/patterns/handlers_realtime.go" region="server-push"
```

```go include="/examples/patterns/state_realtime.go" region="server-push-state"
```

`session.TriggerAction("tick", data)` runs `Tick` as if the client had sent it, on every connection in the session, so a second tab of the same browser counts along ([Sessions](/guides/sessions) says which tabs share one).

<details class="more">
<summary>When the goroutine stops</summary>

On one instance, `TriggerAction` returns an error once the session has no open tab, and the loop returns on it.

With [several instances](/guides/scaling#pubsub-across-instances) and a shared broadcaster, it returns nil, because a tab may be open on another instance. It also returns nil while the broadcaster is down. Give a long-running goroutine its own bound, or a context you cancel.

</details>

## Updating many sessions

```embed-lvt path="/apps/live-dashboard/" upstream="http://localhost:9091" height="420px"
```

Every connection subscribes to the `"dashboard"` topic in `Mount`, and one ticker publishes to it:

```go include="/examples/live-dashboard/handler.go" region="ticker"
```

`handler` is the value `tmpl.Handle` returns. Its `Publish` needs no `Context`, is safe to call from any goroutine, and reaches every subscriber. The topic needs an [ACL entry](/recipes/pubsub#allowing-a-named-topic) like any named topic.

## A channel of events for each page

```embed-lvt path="/apps/stream-ticker/" upstream="http://localhost:9091" height="360px"
```

```go include="/examples/stream-ticker/feed.go" region="feed"
```

`livetemplate.Stream` connects the channel to the page. Call it in `Mount`:

```go include="/examples/stream-ticker/handler.go" region="mount"
```

livetemplate runs `apply` for each event. It stops when the page closes or when the channel closes. If `Mount` runs again with the same key, the new stream replaces the old one. On a plain HTTP request, `Stream` does nothing.

Use a stream when each page has its own source, such as a filter or an account. When every page gets the same update, a topic and `handler.Publish` are less code.

## Which call to use

| Who starts the work | Use |
|---|---|
| A click, with one result for the same tab | `Async`, with `{{.lvt.Pending}}` in the template |
| A click, and the result needs a flash, a cookie or a redirect | Two actions: start a goroutine, finish with `TriggerAction` |
| `Mount`, for slow data of the page | `Async`, with `{{.lvt.Pending}}` in the template |
| `OnConnect`, a timer or a webhook, for one session | `session.TriggerAction` from a goroutine |
| A click, with progress reported more than once | `session.TriggerAction` from a goroutine, once per step |
| Background work for many sessions | `Subscribe` to a topic in `Mount`, `handler.Publish` from the goroutine |
| A source of events for each page, such as a channel | `livetemplate.Stream` in `Mount` |
| Data that `Mount` loads changed outside livetemplate | `Subscribe` in `Mount`, `handler.Remount(topic)` ([Reload pages after an outside change](/recipes/pubsub#reload-pages-after-an-outside-change)) |
| An action, for the user's other tabs or other users | `ctx.Publish` ([Sync across tabs and users](/recipes/pubsub)) |

## Next steps

- [When HTML is not enough](/guides/progressive-complexity): when to add an `lvt-*` attribute, and which one.

## Recipes and patterns

- [Async Operations](/recipes/ui-patterns/loading/async-operations): a loading, success and error state for a slow call.
- [Progress Bar](/recipes/ui-patterns/loading/progress-bar): a server-driven bar, one `TriggerAction` per step.
- [Slow Page](/recipes/apps/slow-page): load slow data after the page shows, with an error and "Try again".
- [Login](/recipes/login/): `OnConnect` pushes a welcome message with `TriggerAction`.

## Reference

- [Async](/reference/api#async): the `Async` signature and its rules.
- [Server Actions](/reference/server-actions): `Session`, `TriggerAction`, `Stream`, and what happens on disconnect.
