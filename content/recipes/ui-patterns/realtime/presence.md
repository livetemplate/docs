---
title: "Presence Tracking"
description: "Show who's online with explicit Join/Leave actions and a shared, mutex-guarded user map."
source_repo: "https://github.com/livetemplate/docs"
source_path: "examples/patterns/templates/realtime/presence.tmpl"
---

# Presence Tracking

Show how many users are online, with explicit Join and Leave buttons.

```embed-lvt path="/apps/ui-patterns/realtime/presence" upstream="http://localhost:9091" height="400px"
```

## Template

```html include="/examples/patterns/templates/realtime/presence.tmpl"
```

A live count, and a join form that becomes a Leave button once you're in.

## Handler & state

```go include="/examples/patterns/handlers_realtime.go" region="presence"
```

```go include="/examples/patterns/state_realtime.go" region="presence-state"
```

`Join` and `Leave` change a shared user map under a mutex, then publish `PresenceChanged` to the shared `patterns/presence` topic. Every other connection recounts from the map. `Username` and `Joined` stay per connection, so a publish never overwrites another tab's identity.

<details class="more">
<summary>Why a named topic</summary>

`ctx.SelfTopic()` would reach only one browser's tabs, because the site gives each browser its own anonymous session. A named topic reaches every visitor. The library denies it until `WithTopicACL` admits it, which `allowTopic` in `examples/patterns/handler.go` does. [Pubsub](/recipes/pubsub) covers both.

</details>

## When to use

- An online count or a who's-here list.
- Join and Leave the user chooses, not inferred from connections.

## Next steps

- [Pubsub](/recipes/ui-patterns/realtime/pubsub) — exchange messages, not just presence.
