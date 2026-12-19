---
title: "Progress Bar"
description: "Drive a determinate progress bar from the server. A goroutine ticks the percentage over the live connection, with no client polling."
---

# Progress Bar

A progress bar that the server moves forward over the WebSocket, with no polling.

```embed-lvt path="/apps/ui-patterns/loading/progress-bar" upstream="http://localhost:9091" height="360px"
```

## Template

```html include="/examples/patterns/templates/loading/progress-bar.tmpl"
```

## Handler & state

```go include="/examples/patterns/handlers_loading.go" region="progress-bar"
```

```go include="/examples/patterns/state_loading.go" region="progress-bar-state"
```

`Start` runs a goroutine that calls [`session.TriggerAction`](/recipes/server-push#pushing-from-a-goroutine).

<details class="more">
<summary>What happens on a flaky connection</summary>

`Progress` and `Done` carry [`lvt:"persist"`](/guides/sessions#fields-that-survive-a-reload), so a finished run survives a reconnect. `Running` does not carry it, because a spinner with no goroutine behind it would never clear.

</details>

## When to use

- A long server job with a percentage to show: file processing, a batch import, a multi-step export.

## Next steps

- [Async Operations](/recipes/ui-patterns/loading/async-operations): loading, success and error, with no percentage.
- [Lazy Loading](/recipes/ui-patterns/loading/lazy-loading): content that arrives after first paint.
