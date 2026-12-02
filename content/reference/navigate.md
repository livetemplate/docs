---
title: "Navigate"
---

# Navigate

A link to the same path with a different query string doesn't reload the page. The client sends a `__navigate__` message over the open WebSocket, and the server runs `Mount` again with the link's query. This page lists when the client sends that message, what `Mount` sees, and what the server does with the result. [SPA navigation](/recipes/ui-patterns/navigation/spa-navigation) shows it running.

## When the client sends it

```json
{"action": "__navigate__", "data": {"q": "shoes", "page": "2"}}
```

`data` is the link's query string as a flat map. If a key repeats (`?tag=a&tag=b`), the last value wins and the client logs a warning.

The client only looks at links inside the app's wrapper element.

| The link or event | What the client does |
|---|---|
| Click: same path, different query, WebSocket open | Sends `__navigate__`, then pushes the new URL to history |
| Click: same path and query, different `#hash` | Nothing. The browser scrolls |
| Click: different path | Fetches the page and swaps it in |
| Click: same path, WebSocket not open or HTTP-only mode | Fetches the page and swaps it in |
| Back or Forward | Fetches the page. Never `__navigate__` |
| Another origin, `target` other than `_self`, `download`, `mailto:` and other non-HTTP links, [`lvt-nav:no-intercept`](/reference/client-attributes) | Leaves the link to the browser |

A fetch that fails falls back to a full page load.

## What Mount sees

```go
func (c *ProductsController) Mount(state ProductsState, ctx *livetemplate.Context) (ProductsState, error) {
    state.Query = ctx.GetString("q")
    state.Results = c.DB.Search(ctx, state.Query)
    return state, nil
}
```

The same `Mount` serves the page load and the navigate. It reads the query the same way in both.

| Inside `Mount` on a navigate | Value |
|---|---|
| `state` | The connection's current state, not a fresh one |
| `ctx.GetString`, `ctx.GetInt`, ... | The link's query, and nothing else. A key the page's first URL had and the link doesn't is absent |
| `ctx.Action()` | `""`, as in every `Mount` |
| `ctx.IsInitialMount()` | `false` |
| `ctx.IsNewConnect()`, `ctx.IsReconnect()` | The values this WebSocket got at connect. A navigate doesn't change them |
| `ctx.Publish` | Works, and reaches subscribers after `Mount` returns |
| `livetemplate.Async` | Ignored, with a warning in the server log |
| `ctx.Redirect`, `ctx.SetCookie` | Return `ErrNoHTTPContext`. There is no HTTP response to write to |

Because `ctx.IsInitialMount()` is false on a navigate, work behind it runs once per page load ([Controller and state](/reference/controller-pattern#mount)). Everything outside it runs on each navigate, so keep `Mount` cheap.

## What the server does next

| `Mount` returns | Result |
|---|---|
| No error | Saves the state, then sends the values that changed ([How a page updates](/getting-started/mental-model)) |
| `FieldError` or `MultiError` | Keeps the old state and renders with those field errors |
| Any other error | Keeps the old state and renders with a general error ([Validation and errors](/reference/error-handling)) |

- **`Mount` can't refuse a navigate.** The client pushes the new URL as soon as it sends the message. After an error the address bar shows the new query and the page shows the old state.
- **Flash messages stay.** A flash set before the navigate is still there after it, until its [lifecycle](/reference/error-handling#flash-message-lifecycle) clears it.
- **No controller method.** `__navigate__` is a reserved name. A method called `Navigate` has nothing to do with it.
- **WebSocket only.** An HTTP POST carrying `__navigate__` gets a 400.

## Appendix

### The other reserved action

`__ping__` is the client's check that the socket is still alive. The server answers `{"pong":true}` and runs nothing else. A ping does count against the message rate limit.

The client pings every 20 seconds and reconnects when no pong comes back. A phone can leave a socket reporting open after its network has gone, and no close event fires for that. Set `data-lvt-heartbeat-ms` on the wrapper or the `<body>` to change the interval, or to `0` to turn it off.

## Next steps

- [Controller and state](/reference/controller-pattern) — when `Mount` runs, and the other lifecycle methods.
- [Forms and actions](/guides/standard-html-reactivity) — why a plain link needs no attribute.
- [Client attributes](/reference/client-attributes) — `lvt-nav:no-intercept` and the rest.
