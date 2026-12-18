---
title: "Sync across tabs and users"
description: "How an action updates other tabs and other users: fields with the sync word, Subscribe and Publish for everything else, the topic ACL, and a shared message log as the worked example."
---

# Sync across tabs and users

Make one connection's action update other connections: the same user's other tabs, or other users in a room. Then build a message log that several authors share.

## Two tabs, one counter

<div class="recipe-pubsub-grid" style="display: grid; grid-template-columns: repeat(auto-fit, minmax(min(100%, 240px), 1fr)); gap: 1rem;">

```embed-lvt path="/apps/counter/" upstream="http://localhost:9091" session="recipe-pubsub" height="200px"
```

```embed-lvt path="/apps/counter/" upstream="http://localhost:9091" session="recipe-pubsub" height="200px"
```

</div>

Click `+1` in either counter, and the other follows. The number is a field tagged `lvt:"persist,sync"`, and the `sync` word makes it [follow the session's other tabs](/guides/sessions#fields-that-follow-the-other-tabs).

Use `Subscribe` and `Publish` for the rest: rows in a database, data on the controller, and other users.

## How a publish reaches another tab

```mermaid
%%{init: {"theme": "base", "themeVariables": {"primaryColor": "#FFFFFF", "primaryBorderColor": "#CED6DF", "primaryTextColor": "#0F1A2B", "lineColor": "#5A6472", "fontFamily": "Go, sans-serif", "fontSize": "15px"}}}%%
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
    classDef tabA fill:#DDF4FB,stroke:#00ADD8,stroke-width:2px,color:#0F1A2B
    classDef server fill:#FFF4B8,stroke:#C79A00,stroke-width:2px,color:#0F1A2B
    classDef tabB fill:#EAE4FA,stroke:#6B4FC8,stroke-width:2px,color:#0F1A2B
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

`Publish` skips the connection that called it. Because Tab A gets no `RefreshTodos`, `Save` sets `state.Items` itself, and Tab A re-renders from the state `Save` returns.

<details class="more">
<summary>Which topic to use</summary>

- **`ctx.SelfTopic()`** reaches the same user's tabs. For a signed-in user it resolves to `lvt:user:<userID>`, which spans their devices. For an anonymous visitor it resolves to `lvt:session:<groupID>`, the tabs of one browser ([Sessions](/guides/sessions) covers how a browser gets its group). It needs no ACL, and a connection can't subscribe to anyone else's `lvt:` topic.
- **A topic you name**, such as `"announcements"` or `"room/42"`, reaches other sessions too: rooms, global feeds. Segments are letters, digits, `_` and `-`, separated by `/`. Admit it in the [topic ACL](#allowing-a-named-topic) first.

Apart from `sync` fields, nothing crosses connections unless an action publishes to a topic, and a tab that never subscribed gets nothing. Check that first when a tab doesn't follow.

</details>

<details class="more">
<summary>Where to subscribe and publish</summary>

Subscribe in `Mount`. `Mount` runs again when a WebSocket reconnects, so the subscription comes back. A `Subscribe` inside an action lasts only until the connection drops.

Publish from actions, not `Mount`. `Mount` runs on every page load, so a `Publish` there fans out each time; guard it with `ctx.IsInitialMount()` if you need one.

A publish goes one hop. An action that runs because of a `Publish` can't publish again: the library drops that call and logs it, which stops one message from bouncing between peers forever.

</details>

## Allowing a named topic

Named topics are refused until you allow them, because anyone who subscribes can read what is published there. Pass the rule to `New`:

```go
tmpl := livetemplate.Must(livetemplate.New("chat",
    livetemplate.WithTopicACL(func(topic, userID string, r *http.Request) (bool, error) {
        return topic == "announcements", nil
    }),
))
```

The function runs once per `Subscribe` and gets the user's ID (`""` for anonymous visitors), so a room can check membership. A refused `Subscribe` returns `ErrTopicForbidden`. Return that error from `Mount`, and the user gets a failed page instead of a page that never updates.

<details class="more">
<summary>Wildcards, open topics and publishing</summary>

- **Wildcards.** A `*` segment matches exactly one segment, so `room/*` matches `room/42` but not `room/42/chat`. The ACL sees the literal `room/*`, not each room. Wildcards are for `Subscribe` only; `Publish` needs a concrete topic.
- **Open topics.** `WithOpenTopics()` admits every topic. It and `WithTopicACL` can't both be set; `New` returns an error.
- **Publishing runs no ACL.** The ACL decides who receives. Any action can publish to any valid topic.
- **A refusal in `Mount` on the first page load** shows as an HTTP 500, since the ACL runs before the WebSocket opens.

</details>

## Reload pages after an outside change

```embed-lvt path="/apps/remount-board/" upstream="http://localhost:9091" height="300px"
```

Open the [admin page](/apps/remount-board/admin) in another tab and set the status of `api`. The board above updates. A page of the [web board](/apps/remount-board/?board=web) gets nothing.

The admin page is a plain `net/http` form, outside livetemplate. After it saves, it calls `Remount` on the board's topic:

```go include="/examples/remount-board/handler.go" region="admin"
```

`Remount` runs `Mount` again on every page subscribed to the topic and sends each page its diff. So `Mount` is the only code that loads the board, and the app needs no refresh action:

```go include="/examples/remount-board/handler.go" region="mount"
```

A remount keeps the page's query params, so `ctx.GetString("board")` still returns the board. A full dispatch queue never drops a remount. Use livetemplate v0.29.1 or later when a topic ACL guards the topic.

## Close every page of a user

`handler.Close(topic, reason)` ends every connection on the topic with WebSocket close code 4000 and your reason. For `livetemplate.UserTopic(id)`, that is every page signed in as the user, whether or not it subscribed. Use it after a password change or a revoked session. Revoke the session first: the client reconnects at once, and the reconnect must arrive signed out. [Login](/recipes/login/#sign-out-everywhere) has a "Sign out everywhere" button that does this.

## Pubsub or server push

| Need | Use |
|---|---|
| A state field should be the same in the session's other tabs | An [`lvt:"persist,sync"`](/guides/sessions#fields-that-follow-the-other-tabs) tag on the field |
| An action changed other data, such as a database row, and the user's other tabs show it | `Subscribe(ctx.SelfTopic())` in `Mount`, `Publish` from the action |
| An action should reach other sessions | `Subscribe` to a named topic the ACL admits, `Publish` to it |
| The action should update only its own connection | Return the new state |
| Data that `Mount` loads changed outside livetemplate | `Subscribe` in `Mount`, `handler.Remount(topic)` |
| Every page of a user must close | `handler.Close(livetemplate.UserTopic(id), reason)`, with no `Subscribe` |
| The update comes from work the server starts: a timer, a job, a slow call | [Server push and slow work](/recipes/server-push#which-call-to-use) |

## A shared message log

```embed-lvt path="/apps/ui-patterns/realtime/pubsub" upstream="http://localhost:9091" height="380px"
```

Open the page in a second browser, join with a different name, and send a message from either side. Both show it, and each keeps its own name. The same shape fits a chat, an activity log or live comments.

<details class="more">
<summary>Why the log reaches other browsers</summary>

The demo publishes to the named topic `patterns/pubsub`, which its ACL admits. `ctx.SelfTopic()` would reach only one browser's tabs, because each browser gets its own anonymous session.

</details>

### The page

```html include="/examples/patterns/templates/realtime/pubsub.tmpl" region="pubsub"
```

The join form gives way to the message list once the user picks a name.

### The state

```go include="/examples/patterns/state_realtime.go" region="pubsub-state"
```

`Username` has no `lvt:"persist"` tag, because a session has one saved copy of each field. With the tag, a reload of one tab would show the name that the other tab saved ([Sessions](/guides/sessions#fields-that-survive-a-reload)).

### The controller

```go include="/examples/patterns/handlers_realtime.go" region="pubsub-controller"
```

The log lives on the controller, shared by every connection; state is per connection (see [Controller and state](/reference/controller-pattern)).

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

`NewMessage` runs on every subscribed connection except the sender's. It reads the log under `RLock` and copies it into state, and each tab receives a patch for one new message, not the full list.

The mutex works on one process. On several replicas `c.messages` moves to a shared store, and a Redis broadcaster passed to `WithPubSubBroadcaster` carries each publish to the other replicas ([Scaling](/guides/scaling)). `Mount`, `Send` and `NewMessage` stay the same.

## Next steps

- [Server push and slow work](/recipes/server-push) — updates from work the server starts on its own.

## Recipes and patterns

- [Presence and Sync](/recipes/ui-patterns/realtime/presence) — who is here, and one value refreshed in every browser.
- [Reconnection Recovery](/recipes/ui-patterns/realtime/reconnection) — state that survives a dropped WebSocket.
- [Chat](/recipes/apps/chat) — a message log your tabs share.
- [Seat Picker](/recipes/apps/seat-picker) — one seat map, many users.

## Reference

- [Topics](/reference/api#topics) — topic names, wildcards and what a refused `Subscribe` returns.
- [Scaling](/guides/scaling) — sync across several server instances.
