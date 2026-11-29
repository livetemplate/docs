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

Each `FlashTag` slot renders one key (`success`, `error`, `info`) as an `<output>` element, with `role="alert"` for `error` and `role="status"` for the rest. An unset key renders nothing. A flash belongs to the connection that set it, so another tab doesn't show it.

## Handler & state

```go include="/examples/patterns/handlers_feedback.go" region="flash-messages"
```

```go include="/examples/patterns/state_feedback.go" region="flash-messages-state"
```

`Save` sets an error, or a success that `FlashExpiry` removes after five seconds. `Notify` and `DismissNotify` set and clear the notice.

<details class="more">
<summary>Removing an expired flash</summary>

The library checks a flash's expiry when the page renders, not on a timer, as the [flash message lifecycle](/reference/error-handling#flash-message-lifecycle) describes. So `nudgeFlashExpiry`, just above the region, starts a goroutine that calls `session.TriggerAction("refresh", nil)` at the deadline, and the no-op `Refresh` action re-renders the page without the expired toast.

</details>

## When to use

- Confirmations and errors that belong to one response, not to the page's state: "Saved", "Name is required", "Copied".
- Notices that leave after a moment, or stay until dismissed.

## Next steps

- [Loading States](/recipes/ui-patterns/feedback/loading-states) — feedback while a slow action runs, before the result arrives.
