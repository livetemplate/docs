---
title: "Pubsub"
description: "Share a multi-author message log across browsers by publishing to a named topic."
source_repo: "https://github.com/livetemplate/docs"
source_path: "examples/patterns/templates/realtime/pubsub.tmpl"
---

# Pubsub

Send a message in one browser, and it appears in every other browser on the page.

```embed-lvt path="/apps/ui-patterns/realtime/pubsub" upstream="http://localhost:9091" height="400px"
```

## Template

```html include="/examples/patterns/templates/realtime/pubsub.tmpl" region="pubsub"
```

The join form gives way to the message list once the user picks a name.

## Handler & state

```go include="/examples/patterns/handlers_realtime.go" region="pubsub-controller"
```

`Mount` subscribes to the shared `patterns/pubsub` topic and copies the log into state. Other browsers get the update too; `SelfTopic()` would reach only one browser's tabs.

```go include="/examples/patterns/handlers_realtime.go" region="pubsub-send"
```

`Send` appends under the lock, releases it, then publishes ([the mutex rules](/recipes/pubsub#sending-a-message)).

```go include="/examples/patterns/handlers_realtime.go" region="pubsub-newmessage"
```

```go include="/examples/patterns/state_realtime.go" region="pubsub-state"
```

`NewMessage` re-reads the log on every other connection. `Username` doesn't persist, so each tab keeps its own name.

## When to use

- Chat, an activity log or live comments.
- A shared log read by visitors who each keep their own name.

## Next steps

- [Presence Tracking](/recipes/ui-patterns/realtime/presence) — when you only need to know who is connected.
