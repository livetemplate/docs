---
title: "Flash Messages"
description: "Toast-style notifications set on the server with ctx.SetFlash and rendered as accessible output tags."
source_repo: "https://github.com/livetemplate/docs"
source_path: "examples/patterns/templates/feedback/flash-messages.tmpl"
---

# Flash Messages

Set a message on the server with `ctx.SetFlash` and render it with `{{.lvt.FlashTag "key"}}`.

```embed-lvt path="/apps/ui-patterns/feedback/flash-messages" upstream="http://localhost:9091" height="340px"
```

## Template

```html include="/examples/patterns/templates/feedback/flash-messages.tmpl"
```

Each [`FlashTag`](/reference/error-handling#flash-messages) slot renders one key: `success`, `error` or `info`.

## Handler & state

```go include="/examples/patterns/handlers_feedback.go" region="flash-messages"
```

```go include="/examples/patterns/state_feedback.go" region="flash-messages-state"
```

`Save` sets an error, or a success that `FlashExpiry` removes after five seconds. `Notify` and `DismissNotify` set and clear the notice.

<details class="more">
<summary>Removing an expired flash</summary>

An expired flash goes on the next render, not on a timer ([flash message lifecycle](/reference/error-handling#flash-message-lifecycle)). So `Save` calls `nudgeFlashExpiry`, a helper in the same file. It starts a goroutine that calls `session.TriggerAction("refresh", nil)` at the deadline, and the no-op `Refresh` action re-renders the page without the expired message.

</details>

## When to use

- Confirmations and errors that belong to one response, not to the page's state: "Saved", "Name is required", "Copied".
- Notices that leave after a moment, or stay until dismissed.

## Next steps

- [Loading States](/recipes/ui-patterns/feedback/loading-states) — feedback while a slow action runs, before the result arrives.
