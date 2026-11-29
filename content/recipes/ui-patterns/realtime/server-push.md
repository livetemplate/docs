---
title: "Server Push"
description: "Push updates to the browser from a background goroutine with session.TriggerAction."
source_repo: "https://github.com/livetemplate/docs"
source_path: "examples/patterns/templates/realtime/server-push.tmpl"
---

# Server Push

Update the page from a background goroutine, with no polling from the browser.

```embed-lvt path="/apps/ui-patterns/realtime/server-push" upstream="http://localhost:9091" height="400px"
```

## Template

```html include="/examples/patterns/templates/realtime/server-push.tmpl"
```

A Start button that becomes a running timer while the server pushes each tick.

## Handler & state

```go include="/examples/patterns/handlers_realtime.go" region="server-push"
```

```go include="/examples/patterns/state_realtime.go" region="server-push-state"
```

`StartTimer` starts a goroutine that calls `session.TriggerAction("tick", …)` once a second. `Tick` and `TimerDone` run like any action, on every tab in the session.

<details class="more">
<summary>When the goroutine stops</summary>

On one instance, `TriggerAction` returns an error once the session has no open tab, and the loop returns on it. With a cross-instance broadcaster it returns nil, because a tab may be open on another instance. So the loop also stops after ten ticks. Give a long-running goroutine its own bound or a context you cancel.

</details>

## When to use

- Countdowns, job status and live metrics.
- Updates where the browser has nothing to send.

## Next steps

- [Multi-User Sync](/recipes/ui-patterns/realtime/multi-user-sync) — when another tab's action is the trigger.
