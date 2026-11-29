---
title: "Lazy Loading"
description: "Render the page instantly, then let the server push slow content in over the live connection — no client fetch, no loading route."
source_repo: "https://github.com/livetemplate/docs"
source_path: "examples/patterns/templates/loading/lazy-loading.tmpl"
---

# Lazy Loading

Send the page at once with a spinner, then push the slow part in when its data is ready.

```embed-lvt path="/apps/ui-patterns/loading/lazy-loading" upstream="http://localhost:9091" height="360px"
```

## Template

```html include="/examples/patterns/templates/loading/lazy-loading.tmpl"
```

One `{{if .Loading}}` branch shows an `aria-busy` spinner, then the content. With no JavaScript there is no WebSocket, so the spinner never clears.

## Handler & state

```go include="/examples/patterns/handlers_loading.go" region="lazy-loading"
```

```go include="/examples/patterns/state_loading.go" region="lazy-loading-state"
```

`Mount` sets `Loading`, so the page arrives with the spinner. When the WebSocket opens, `OnConnect` starts a goroutine that sends `dataLoaded` with [`session.TriggerAction`](/recipes/server-push#pushing-from-a-goroutine), and `DataLoaded` writes the content.

<details class="more">
<summary>Reconnects and Reload</summary>

`Mount` runs again each time the WebSocket connects, so a reconnect shows the spinner and loads the data once more. `Reload` starts the same goroutine on demand, and does nothing while a load is running.

</details>

## When to use

- A fast page with a slow part, such as a feed, that shouldn't hold up first paint.
- A slow query or upstream API, pushed to the page without a fetch endpoint.

## Next steps

- [Async Operations](/recipes/ui-patterns/loading/async-operations) — a load the user starts, which can fail.
- [Progress Bar](/recipes/ui-patterns/loading/progress-bar) — a push for each step of a long job.
