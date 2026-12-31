---
title: "Navigate"
---

# Navigate

A link to the same path with a different query string does not reload the page. The client sends a `__navigate__` message over the open WebSocket, and the server runs `Mount` again with the link's query. [SPA navigation](/recipes/ui-patterns/navigation/spa-navigation) shows it running.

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
| Back or Forward between two queries of the same path, WebSocket open | Sends `__navigate__` |
| Back or Forward to a different path | Nothing. The browser shows the page |
| Click with Ctrl, Cmd, Shift or Alt | Leaves the link to the browser. Ctrl or Cmd opens a new tab |
| Click that a [script of the page cancelled](/reference/client-attributes#cancel-a-click-with-a-script), or No to [`data-confirm`](/reference/client-attributes#ask-before-an-action) | Nothing |
| Another origin, `target` other than `_self`, `download`, `mailto:` and other non-HTTP links, [`lvt-nav:no-intercept`](/reference/client-attributes) | Leaves the link to the browser |

## A link to a different path

The browser loads the page. Back then shows the old page at its scroll position. It also has the typed text, if the browser kept the page.

The page shows sooner in Chrome and Edge, because the client lets them fetch it when the mouse button goes down. This works on `https` and on `localhost`.

**A link must not change data.** `Mount` runs also for a page that nobody opens: a user can press the button and move away, or start a scroll on the link. Use a form with `method="post"` to change data.

The browser does not fetch these links before the click:

- a link with `rel="nofollow"`, `download`, `target`, `data-confirm`, `onclick` or `lvt-nav:no-intercept`
- an address with `logout`, `signout`, `log-out` or `sign-out`

If a link with a different address signs the user out, add `rel="nofollow"`:

```html
<a href="/bye" rel="nofollow">Sign out</a>
```

**Your own sign-in and sign-out handlers** tell the browser to forget the pages that it fetched for the user before. `ctx.EndSession()` over HTTP and `SignIn` and `SignOut` of `CookieAuthenticator` do this for you:

```go
w.Header().Add("Clear-Site-Data", `"prefetchCache"`)
```

**Some pages load at the click.** The server answers the early fetch with the status 503, if a flash waits, if the state has a field with `lvt:"persist"`, or if `Mount` sets a cookie. In a log, this 503 is no error.

A link to a plain `http.Handler` that sets a cookie needs `rel="nofollow"`.

**To count page views on the server**, count this fetch too. If the user opens the fetched page, no second request comes. The fetch has these headers:

```
Sec-Purpose: prefetch
Sec-Speculation-Tags: "lvt"
```

The second header comes from version 136 of Chrome and Edge on. The number is a little too high, because some users press a link and do not open it.

**A Content Security Policy** stops the early fetch, if your scripts have no nonce. The browser writes this to its console, and loads the page at the click. Add `'inline-speculation-rules'` to `script-src` to permit it. Without it, a policy with `report-uri` or `report-to` sends one more report for each page.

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
