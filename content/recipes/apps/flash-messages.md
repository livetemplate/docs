---
title: "Flash Messages"
description: "A runnable app demonstrating LiveTemplate flash message lifecycle, display helpers, and form feedback patterns."
source_repo: "https://github.com/livetemplate/docs"
source_path: "content/recipes/apps/flash-messages.md"
---

# Flash Messages

Show page-level notices next to field errors, in an app that adds and removes items.

## Setting a flash

```go include="/examples/flash-messages/main.go" lines="27-52"
```

`ctx.SetFlash(key, message)` sets a notice under any string key. An empty name returns a `FieldError` instead.

## Showing a flash

```html include="/examples/flash-messages/flash.tmpl" lines="22-33"
```

`.lvt.HasFlash` checks a key and `.lvt.Flash` reads it. `.lvt.FlashTag` does both in one call.

## Flash or field error

| | Flash | Field error |
|---|---|---|
| Sets `Success: false` | No | Yes |
| Template | `.lvt.Flash "key"` | `.lvt.Error "field"` |
| Lasts | Until `ClearFlash` or `FlashExpiry` over WebSocket; one request over HTTP | Until the next action |

Flash belongs to one connection, so another tab doesn't see it.

<details class="more">
<summary>Clearing a flash</summary>

On a WebSocket connection a flash stays across renders. Call `ctx.ClearFlash("success")` in a later action, `ctx.ClearAllFlash()` to drop every key, or set an expiry with `ctx.SetFlash("success", "Saved!", livetemplate.FlashExpiry(5*time.Second))`. Over HTTP each request starts empty, so a flash shows once. A flash set in an action that also calls `ctx.Redirect()` doesn't survive the redirect.

</details>

## Next steps

- [Error handling reference](/reference/error-handling) — field errors and `FieldError`.
- [Flash helpers](/reference/error-handling#flash-helpers) — every `.lvt` flash helper, including `HasAnyFlash` and `AllFlash`.

## Appendix

### Running the example

```bash
cd examples/flash-messages
go run .
```

Open <http://localhost:8080>.
