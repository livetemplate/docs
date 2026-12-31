---
title: "Navigate"
---

# Navigate

A click on a link to the same path with a different query string does not reload the page. The client sends a `__navigate__` message over the open WebSocket, and the server runs `Mount` again with the link's query. [SPA navigation](/recipes/ui-patterns/navigation/spa-navigation) shows it running.

## When the client sends it

```json
{"action": "__navigate__", "data": {"q": "shoes", "page": "2"}}
```

`data` is the link's query string as a flat map. If a key repeats (`?tag=a&tag=b`), the last value wins and the client logs a warning.

The client only looks at links inside the app's wrapper element.

| The link or event | What the client does |
|---|---|
| Click: same path, different query, WebSocket open | Sends `__navigate__`, then adds the new address to the history |
| Click: the address that the page shows, WebSocket open | Sends `__navigate__`, so `Mount` runs again. The history gets no new entry |
| Click: only a different `#hash` | Nothing. The browser scrolls |
| Click: different path | Leaves the link to the browser, which [loads the page](#a-link-to-a-different-path) |
| Click: same path, WebSocket not open or HTTP-only mode | Leaves the link to the browser |
| Back or Forward to a different query of the same path | [Loads the page](#back-and-forward) |
| Back or Forward to a different `#hash` only | Nothing. The browser scrolls |
| Back or Forward to a different path | Nothing. The browser shows the page |
| Click with Ctrl, Cmd, Shift or Alt | Leaves the link to the browser. Ctrl or Cmd opens a new tab |
| Click that a [script of the page cancelled](/reference/client-attributes#cancel-a-click-with-a-script), or No to [`data-confirm`](/reference/client-attributes#ask-before-an-action) | Nothing |
| Another origin, `target` other than `_self`, `download`, `mailto:` and other non-HTTP links, [`lvt-nav:no-intercept`](/reference/client-attributes) | Leaves the link to the browser |

## Back and Forward

Back to a different query loads the page, because the state of the open page can have more than the new address says. For example, `Mount` reads `q` only if the address has it. After Back from `?q=shoes` to the address without a query, the page then starts without a search. The page keeps its scroll position, or shows the part after `#` if the address has one. Typed text and open dialogs go away.

If a save still waits for its answer, the client first waits for it, but at most 1 second.

Back to a page that is the answer to a form does not send the form again. The reload button there also loads the page with GET.

**A script of your page can work against Back.** If it adds a query with `history.pushState` at each load, Back never leaves the page. If it writes a different query at each load and then changes the part after `#`, the page loads without end. To prevent both, use `history.replaceState` with a fixed value.

## A link to a different path

The browser loads the page. Back then shows the old page at its scroll position. It also has the typed text, if the browser kept the page.

A page without LiveTemplate can come back with the data of the user before, after a sign-in or a sign-out. To prevent this, send the header `Cache-Control: no-store` with each private page. The sign-in and the sign-out must change the login cookie. A LiveTemplate page needs no header. It asks the server again as soon as it comes back, and shows the old data only for that moment.

**A link must not change data.** The browser, or a [speculation rule](https://developer.mozilla.org/en-US/docs/Web/API/Speculation_Rules_API) of your app, can load a page that nobody opens. Use a form with `method="post"` to change data.

LiveTemplate answers such an early request with the status 503, and `Mount` does not run. The browser then loads the page at the click. In a log, this 503 is no error. So a rule of your app does not make a LiveTemplate page faster.

A middleware that writes the header `Vary` must add its value and keep the one of LiveTemplate. Else the browser can show the 503 at the click.

If a script of your app takes over each navigation with `event.intercept()`, it must also load the page of a link that changes the query.

If a proxy removes the headers `Sec-Purpose` or `Sec-Fetch-Dest`, LiveTemplate cannot see that a request is early. The same is true for a prerendered page over plain HTTP, but not on `localhost`. The page can then show the user from before for a moment, until it connects. To prevent this, let the proxy pass both headers, and use HTTPS.

A page without LiveTemplate can still load early. If the user signs in or out before the click, the browser can show the page from before. To prevent this, leave private pages out of your rule, or answer a request with `Sec-Purpose: prefetch` with 503 too.

## What Mount sees

```go
func (c *ProductsController) Mount(state ProductsState, ctx *livetemplate.Context) (ProductsState, error) {
    state.Query = ctx.GetString("q")
    state.Results = c.DB.Search(ctx, state.Query)
    return state, nil
}
```

The same `Mount` serves the page load and the navigate.

| Inside `Mount` on a navigate | Value |
|---|---|
| `state` | The connection's current state, not a fresh one |
| `ctx.GetString`, `ctx.GetInt`, ... | The link's query, and nothing else. A key the page's first URL had and the link does not is absent |
| `ctx.Action()` | `""`, as in every `Mount` |
| `ctx.IsInitialMount()` | `false` |
| `ctx.IsNewConnect()`, `ctx.IsReconnect()` | The values this WebSocket got at connect. A navigate does not change them |
| `ctx.Publish` | Works, and reaches subscribers after `Mount` returns |
| `livetemplate.Async` | Works. The slow work of the page before ends, and `.lvt.Pending` is true until the new result ([Async in Mount](/reference/api#async-in-mount)) |
| `ctx.Redirect`, `ctx.SetCookie` | Return `ErrNoHTTPContext`. There is no HTTP response to write to |

Work behind `ctx.IsInitialMount()` runs once per page load ([Controller and state](/reference/controller-pattern#mount)). Everything outside it runs on each navigate, so keep `Mount` cheap and put a slow call into `Async`.

## What the server does next

| `Mount` returns | Result |
|---|---|
| No error | Saves the state, then sends the values that changed ([How a page updates](/getting-started/mental-model)) |
| `FieldError` or `MultiError` | Keeps the old state and renders with those field errors |
| `ErrNotFound`, or the error of a refused [`Subscribe`](/reference/api#a-refused-subscribe) | The browser loads the page again, and shows the 404 or the 403 |
| Any other error | Keeps the old state and renders with a general error ([Validation and errors](/reference/error-handling)) |

- After any other error, the address bar shows the new query and the page shows the old state.
- Flash messages stay. A flash set before the navigate is still there after it, until its [lifecycle](/reference/error-handling#flash-message-lifecycle) clears it.
- No controller method: `__navigate__` is a reserved name. A method called `Navigate` has nothing to do with it.
- WebSocket only. An HTTP POST carrying `__navigate__` gets a 400.

## Appendix

### The other reserved action

`__ping__` is the client's check that the socket is still alive. The server answers `{"pong":true}` and runs nothing else. A ping does count against the message rate limit.

The default interval is 20 seconds. [`data-lvt-heartbeat-ms`](/reference/client-attributes#data-attributes-the-client-reads) changes it.

## Next steps

- [Controller and state](/reference/controller-pattern): when `Mount` runs, and the other lifecycle methods.
- [Forms and actions](/guides/standard-html-reactivity): why a plain link needs no attribute.
- [Client attributes](/reference/client-attributes): `lvt-nav:no-intercept` and the rest.
