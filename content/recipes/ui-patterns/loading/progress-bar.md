---
title: "Progress Bar"
description: "Drive a determinate progress bar from the server — a goroutine ticks the percentage over the live connection, no client polling."
source_repo: "https://github.com/livetemplate/docs"
source_path: "examples/patterns/templates/loading/progress-bar.tmpl"
---

# Progress Bar

A progress bar that the server moves forward over the WebSocket, with no polling.

```embed-lvt path="/apps/ui-patterns/loading/progress-bar" upstream="http://localhost:9091" height="360px"
```

## Template

```html include="/examples/patterns/templates/loading/progress-bar.tmpl"
```

A native `<progress>` reads `.Progress` while the job runs or after it finishes. The success flash and the **Run Again** button sit in the `{{if .Done}}` branch.

## Handler & state

```go include="/examples/patterns/handlers_loading.go" region="progress-bar"
```

```go include="/examples/patterns/state_loading.go" region="progress-bar-state"
```

`Start` launches a goroutine that sends `updateProgress` with [`session.TriggerAction`](/recipes/server-push#pushing-from-a-goroutine) every 500ms, 10% at a time. `UpdateProgress` writes the value and, at 100%, sets `Done` and a success flash.

<details class="more">
<summary>What happens on a flaky connection</summary>

`tickWithRetry` retries each tick for about five seconds, so a phone that briefly backgrounds the page doesn't lose one. `Progress` and `Done` carry [`lvt:"persist"`](/guides/sessions#fields-that-survive-a-reload), so a finished run survives a reconnect. `Running` doesn't: a spinner with no goroutine behind it would never clear.

</details>

## When to use

- A long server job with a percentage to show: file processing, a batch import, a multi-step export.

## Next steps

- [Async Operations](/recipes/ui-patterns/loading/async-operations) — loading, success and error, with no percentage.
- [Lazy Loading](/recipes/ui-patterns/loading/lazy-loading) — content that arrives after first paint.
