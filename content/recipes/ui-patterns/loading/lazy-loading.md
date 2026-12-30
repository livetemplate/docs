---
title: "Lazy Loading"
description: "Show the page at once, then push slow content from a goroutine that you start yourself. For a slow query, Async in Mount is less code."
---

# Lazy Loading

Send the page at once with a spinner, then push the slow part from a goroutine that you start yourself.

For a slow query or a slow API, use [`Async` in `Mount`](/recipes/apps/slow-page) in place of this pattern. It is one call, and it also works without a WebSocket and without JavaScript.

```embed-lvt path="/apps/ui-patterns/loading/lazy-loading" upstream="http://localhost:9091" height="360px"
```

## Template

```html include="/examples/patterns/templates/loading/lazy-loading.tmpl"
```

With no JavaScript there is no WebSocket, so the spinner never clears.

## Handler & state

```go include="/examples/patterns/handlers_loading.go" region="lazy-loading"
```

```go include="/examples/patterns/state_loading.go" region="lazy-loading-state"
```

For how a goroutine pushes the content, see [server push](/recipes/server-push#pushing-from-a-goroutine).

<details class="more">
<summary>Reconnects and Reload</summary>

`Mount` runs again each time the WebSocket connects, so a reconnect shows the spinner and loads the data once more.
</details>

## When to use

- The content comes from a source that calls your code, such as a job queue or a webhook.
- The same content goes to all tabs of the session. `Async` updates only its own page.

## Next steps

- [Slow Page](/recipes/apps/slow-page): slow data for a page, with one call in `Mount`.
- [Async Operations](/recipes/ui-patterns/loading/async-operations): a load the user starts, which can fail.
- [Progress Bar](/recipes/ui-patterns/loading/progress-bar): a push for each step of a long job.
