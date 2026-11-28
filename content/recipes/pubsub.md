---
title: "Pubsub"
description: "Sync an action across tabs and users with Subscribe and Publish: the model, a shared message log as the worked example, the mutex rules and Redis scaling."
source_repo: https://github.com/livetemplate/docs
source_path: content/recipes/pubsub.md
---

# Pubsub

Make one connection's action update other connections: the same user's other tabs, or other users in a room. Then build a message log that several authors share.

## How an update reaches another tab

```mermaid
%%{init: {"theme": "base", "themeVariables": {"primaryColor": "#FBFAF8", "primaryBorderColor": "#DCD8D0", "primaryTextColor": "#1B1A17", "lineColor": "#6B6862", "fontFamily": "IBM Plex Sans, sans-serif", "fontSize": "15px"}}}%%
flowchart TD
    press["Tab A: click Save"] e1@--> save["Save runs on the server"]
    save e2@--> seenA["Tab A shows the new list"]
    save e3@--> pub["Publish to SelfTopic()"]
    pub e4@--> find["Server finds Tab B on the topic"]
    find e5@--> refresh["RefreshTodos runs for Tab B"]
    refresh e6@--> seenB["Tab B shows the new list"]
    e1@{ animate: true }
    e2@{ animate: true }
    e3@{ animate: true }
    e4@{ animate: true }
    e5@{ animate: true }
    e6@{ animate: true }
    classDef tabA fill:#E3EAF2,stroke:#2F5D8A,stroke-width:2px,color:#1B1A17
    classDef server fill:#FBF1DC,stroke:#A8741A,stroke-width:2px,color:#1B1A17
    classDef tabB fill:#E4F0E6,stroke:#3B7A4A,stroke-width:2px,color:#1B1A17
    class press,seenA tabA
    class save,pub,find,refresh server
    class seenB tabB
```

```go
func (c *TodosController) Mount(state State, ctx *livetemplate.Context) (State, error) {
    // Sign this connection up for updates from the session's other tabs.
    _ = ctx.Subscribe(ctx.SelfTopic())
    return state, nil
}

func (c *TodosController) Save(state State, ctx *livetemplate.Context) (State, error) {
    c.DB.Save(ctx.UserID(), ctx.GetString("title"))
    state.Items = c.DB.List(ctx.UserID())
    ctx.Publish(ctx.SelfTopic(), "RefreshTodos", nil)
    return state, nil
}

func (c *TodosController) RefreshTodos(state State, ctx *livetemplate.Context) (State, error) {
    state.Items = c.DB.List(ctx.UserID())
    return state, nil
}
```

`Subscribe` in `Mount` signs a connection up for a topic. `Publish` runs the named action on every other subscribed connection, which re-renders and gets a patch like any other action. `SelfTopic()` is a topic only the user's own tabs share.

<details class="more">
<summary>Which topic to use</summary>

- **`ctx.SelfTopic()`** reaches the same user's tabs. For a signed-in user it resolves to `lvt:user:<userID>`, which spans their devices. For an anonymous visitor it resolves to `lvt:session:<groupID>`, and the browser cookie puts every tab in one group.
- **A topic you name**, such as `"announcements"`, reaches other sessions too: rooms, global feeds. Admit it in `WithTopicACL` first.

Nothing crosses connections unless an action publishes to a topic, and a tab that never subscribed gets nothing. Check that first when a tab doesn't follow.

</details>

## Two tabs, one counter

<div class="recipe-pubsub-grid" style="display: grid; grid-template-columns: 1fr 1fr; gap: 1rem;">

```embed-lvt path="/apps/counter/" upstream="http://localhost:9091" session="recipe-pubsub" height="200px"
```

```embed-lvt path="/apps/counter/" upstream="http://localhost:9091" session="recipe-pubsub" height="200px"
```

</div>

Click `+1` in either counter, and the other follows. Both use the `Subscribe` and `Publish` pair above.

<details class="more">
<summary>Why both counters share a session</summary>

The `session=` attribute only groups the embeds on the page. They sync because the default `AnonymousAuthenticator` puts every tab of one browser in the same session group; [Counter (Deep Dive)](/recipes/counter/#how-session-groups-work) explains how.

</details>

## Pubsub or server push

| Need | Use |
|---|---|
| An action should update the user's other tabs | `Subscribe(ctx.SelfTopic())` in `Mount`, `Publish` from the action |
| An action should reach other sessions | `Subscribe` to a named topic admitted in `WithTopicACL`, `Publish` to it |
| Background work should update one session | [Server push](/recipes/server-push): `session.TriggerAction` |
| Background work should update many sessions | `Subscribe` to a topic in `Mount`, `handler.Publish` from the goroutine |
| The action should update only its own connection | Return the new state |

## A shared message log

```embed-lvt path="/apps/ui-patterns/realtime/pubsub" upstream="http://localhost:9091" height="380px"
```

Open the page in a second tab, join with a different name, and send a message from either side. Both tabs show it, and each keeps its own name.

<details class="more">
<summary>Sharing the log with every visitor</summary>

To share one log across browsers and machines, publish to a named topic such as `"announcements"` admitted in `WithTopicACL`, or change the authenticator: [Counter (Deep Dive)](/recipes/counter/#how-session-groups-work) explains how. The `Publish` call stays the same.

</details>

### The state

```go include="/examples/patterns/state_realtime.go" region="pubsub-state"
```

`Username` has no `lvt:"persist"` tag. Every tab in a browser shares a persisted field, and each tab here keeps its own name.

<details class="more">
<summary>When to persist a field</summary>

`ReconnectionState`, in the same file, does persist its fields with `lvt:"persist"`. It reaches the same session group, and every connection sees the same value after a dropped connection.

</details>

### The controller

```go include="/examples/patterns/handlers_realtime.go" region="pubsub-controller"
```

The log lives on the controller, shared by every connection; state is per connection (see the [Controller+State pattern](/reference/controller-pattern)).

`Mount` subscribes and also copies the current log into state, so a tab opened late shows the messages sent before it.

### Sending a message

```go include="/examples/patterns/handlers_realtime.go" region="pubsub-send"
```

`Send` appends and takes a snapshot under the lock, releases it, then publishes.

<details class="more">
<summary>The mutex rules</summary>

1. **Release the lock, then publish.** Holding the registry mutex while queuing publishes can deadlock with dispatches to other connections that take the same mutex from the other side.
2. **Hold the lock when calling `snapshotLocked()`.** A bare `slices.Clone(c.messages)` races with `Send`'s append. The `Locked` suffix names the rule, and `-race` in the test suite catches a break.
3. **Cap the log in production.** `c.messages` grows without a limit here. A real app would use a ring buffer, pagination or a store with a TTL.

</details>

### Receiving a message

```go include="/examples/patterns/handlers_realtime.go" region="pubsub-newmessage"
```

`NewMessage` runs on every subscribed connection. It reads the log under `RLock` and copies it into state, and each tab receives a patch for one new message, not the full list.

<details class="more">
<summary>Running on several replicas</summary>

On one process, the mutex orders the appends and pubsub runs in memory.

On several replicas, pass Redis to [`WithPubSubBroadcaster`](/reference/pubsub). `Mount`, `Send` and `NewMessage` stay the same. Two things change. `c.messages` moves to a shared store. Each publish goes to Redis on `livetemplate:topic_action:<topic>`, and every replica runs `NewMessage` on its own subscribed connections. For wildcard topics, the library drops the duplicate delivery its two Redis subscriptions would cause.

</details>

## Next steps

- [Pubsub pattern](/recipes/ui-patterns/realtime/pubsub) — the message log above, on its own page.
- [Server push](/recipes/server-push) — updates from work the server starts on its own.
- [Reconnection pattern](/apps/ui-patterns/realtime/reconnection) — state that survives a dropped WebSocket.
