---
title: "Chat"
description: "A chat room in two files: the message list lives on the controller, a publish carries each message to the browser's other tabs, and the list stays scrolled to the newest one."
---

# Chat

Build a chat room in two files, `main.go` and `chat.tmpl`, where a message sent in one tab shows up in the browser's other tabs. The full source is [`examples/chat/`](https://github.com/livetemplate/docs/tree/main/examples/chat).

## The controller and the state

```go include="/examples/chat/main.go" lines="16-37"
```

The messages and the list of who is online sit on the [controller](/reference/controller-pattern), behind a mutex, because every tab has to agree on them. `CurrentUser` is in the state, so two tabs can join under two names.

## Subscribe, send, publish

```go include="/examples/chat/main.go" lines="41-51"
```

```go include="/examples/chat/main.go" lines="101-135"
```

`Send` appends to the shared list, then [publishes](/recipes/pubsub) `NewMessage` to `ctx.SelfTopic()`. Each other tab of the browser runs `NewMessage` and reloads its messages from the controller. Another browser is another session, with its own topic and so its own room.

```go include="/examples/chat/main.go" lines="55-63"
```

`OnConnect` clears `CurrentUser` on every WebSocket connection. So a second tab starts logged out instead of taking the first tab's name.

## The template

```html include="/examples/chat/chat.tmpl" lines="26-54"
```

The join form shows until the tab has a user. `lvt-fx:scroll="bottom-sticky"` keeps the message list scrolled to the newest message.

## The tab title counts the messages

```html include="/examples/chat/chat.tmpl" lines="7"
```

The `<title>` reads `TotalMessages`, so after three messages the tab says "(3) Chat". When another tab sends a message, the update that brings it also brings the new title. The browser changes the tab title with no reload. A title with no template action never changes, so LiveTemplate never sends it.

## Rooms other people can join

A room is a [named topic](/recipes/pubsub#allowing-a-named-topic). Subscribe to one instead of `SelfTopic()`, and every member of the room gets the publish, other people included:

```go
func (c *ChatController) JoinRoom(state ChatState, ctx *livetemplate.Context) (ChatState, error) {
    state.CurrentRoom = ctx.GetString("room")
    return state, ctx.Subscribe("room/" + state.CurrentRoom)
}
```

The catch is the reconnect. A subscription made in an action ends when the connection drops. On the reconnect `Mount` runs again and `JoinRoom` doesn't. So tag `CurrentRoom` with [`lvt:"persist"`](/guides/sessions#fields-that-survive-a-reload) and subscribe to it in `Mount` too. The room topics also need an entry in the topic ACL.

For real usernames in place of the typed one, swap in an [authenticator](/guides/sessions#choosing-an-authenticator) that checks credentials.

## Keeping messages after a restart

Messages live on the controller and are gone when the process restarts. Give the controller a store and read it in `Mount`:

```go
type ChatController struct {
    mu       sync.RWMutex
    store    MessageStore   // your database, file, whatever
    users    map[string]bool
}

func (c *ChatController) Mount(state ChatState, ctx *livetemplate.Context) (ChatState, error) {
    if err := ctx.Subscribe(ctx.SelfTopic()); err != nil {
        return state, err
    }
    msgs, err := c.store.Recent(ctx, 50) // *livetemplate.Context is a context.Context
    if err != nil {
        return state, err
    }
    state.Messages = msgs
    return state, nil
}
```

## Limiting sends and the list

Keep the rate-limit clock on the controller, keyed by `ctx.GroupID()`. The state is per connection, so a clock kept there starts over in every new tab:

```go
func (c *ChatController) Send(state ChatState, ctx *livetemplate.Context) (ChatState, error) {
    c.mu.Lock()
    last := c.lastSend[ctx.GroupID()]
    if time.Since(last) < time.Second {
        c.mu.Unlock()
        return state, nil
    }
    c.lastSend[ctx.GroupID()] = time.Now()
    c.mu.Unlock()
    // ... append and publish
}
```

Cap the message list in `Send` too, under the same lock:

```go
if len(c.messages) > 100 {
    c.messages = c.messages[len(c.messages)-100:]
}
```

## Next steps

- [Seat Picker](/recipes/apps/seat-picker) — a named topic that every visitor shares.
- [Todos](/recipes/todos/) — sign-in and a database.
- [Server push](/recipes/server-push) — updates the server starts on its own.

## Appendix

### Run it

```bash
cd examples/chat
GOWORK=off go run main.go
```

Open <http://localhost:8090> in two or more tabs and join in each.
