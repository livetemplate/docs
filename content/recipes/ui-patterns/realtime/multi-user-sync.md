---
title: "Multi-User Sync"
description: "Keep a shared counter in sync across browsers by publishing a refresh action to a named topic."
source_repo: "https://github.com/livetemplate/docs"
source_path: "examples/patterns/templates/realtime/multi-user-sync.tmpl"
---

# Multi-User Sync

Click Increment in one tab, and the counter ticks up in your other tabs.

```embed-lvt path="/apps/ui-patterns/realtime/multi-user-sync" upstream="http://localhost:9091" height="400px"
```

## Template

```html include="/examples/patterns/templates/realtime/multi-user-sync.tmpl"
```

One button and one counter. The sync happens on the server.

## Handler & state

```go include="/examples/patterns/handlers_realtime.go" region="multi-user-sync"
```

```go include="/examples/patterns/state_realtime.go" region="multi-user-sync-state"
```

`Mount` subscribes to the shared `patterns/multi-user-sync` topic and reads the current count. `Increment` bumps it, then publishes `RefreshCounter`, which runs on every other connection, in any browser.

<details class="more">
<summary>Why a named topic</summary>

`ctx.SelfTopic()` would reach only one browser's tabs, because the site gives each browser its own anonymous session. A named topic reaches every visitor. The library denies it until `WithTopicACL` admits it, which `allowTopic` in `examples/patterns/handler.go` does. [Pubsub](/recipes/pubsub) covers both.

</details>

## When to use

- A shared counter, toggle or status flag.
- Refreshing other tabs at a moment the handler picks.

## Next steps

- [Pubsub](/recipes/ui-patterns/realtime/pubsub) — share a growing log instead of one value.
