---
title: "Presence and Sync"
description: "Several users on one page: a counter everyone changes and a count of who is online, both kept in step through a named pubsub topic."
source_repo: "https://github.com/livetemplate/docs"
source_path: "examples/patterns/templates/realtime/presence.tmpl"
---

# Presence and Sync

Every visitor to this page shares one counter and one online count. Open the page in a second browser, click Increment or Join in one, and the other follows.

```embed-lvt path="/apps/ui-patterns/realtime/multi-user-sync" upstream="http://localhost:9091" height="400px"
```

```embed-lvt path="/apps/ui-patterns/realtime/presence" upstream="http://localhost:9091" height="400px"
```

## Template

```html include="/examples/patterns/templates/realtime/multi-user-sync.tmpl"
```

```html include="/examples/patterns/templates/realtime/presence.tmpl"
```

Neither template has anything for the sync. The counter is one button and one number. The presence demo is a count, and a join form that becomes a Leave button once you're in.

## Handler & state

```go include="/examples/patterns/handlers_realtime.go" region="multi-user-sync"
```

```go include="/examples/patterns/state_realtime.go" region="multi-user-sync-state"
```

The count lives on the controller, which every connection shares. `Mount` subscribes to `patterns/multi-user-sync` and reads the count. `Increment` bumps it under the mutex, then publishes `RefreshCounter`, which runs on every other connection and reads the count again.

The topic is a named one, so it reaches every visitor, and `allowTopic` has to [admit it](/recipes/pubsub#allowing-a-named-topic) first.

```go include="/examples/patterns/handlers_realtime.go" region="presence"
```

```go include="/examples/patterns/state_realtime.go" region="presence-state"
```

Presence has the same three steps, with a map of names in place of the count. `Join` and `Leave` change the map, then publish `PresenceChanged`, and every other connection recounts.

`Username` and `Joined` belong to one connection. `PresenceChanged` leaves them alone, so a publish never overwrites another tab's identity.

## When to use

- A shared counter, toggle or status flag.
- An online count or a who's-here list.
- Join and Leave the user chooses, not inferred from connections.

## Next steps

- [Seat Picker](/recipes/apps/seat-picker) — one seat map for many users, with a rule for who gets a seat.
- [Reconnection Recovery](/recipes/ui-patterns/realtime/reconnection) — state that survives a dropped WebSocket.
