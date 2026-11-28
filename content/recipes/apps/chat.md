---
title: "Chat"
description: "A runnable realtime chat app showing LiveTemplate actions, shared state, server push, and scroll behavior."
source_repo: "https://github.com/livetemplate/docs"
source_path: "content/recipes/apps/chat.md"
---

# Chat

Build a chat room in two files, `main.go` and `chat.tmpl`, where a message sent in one tab shows up in the browser's other tabs.

## How a message reaches the other tabs

```mermaid
%%{init: {"theme": "base", "themeVariables": {"primaryColor": "#FBFAF8", "primaryBorderColor": "#DCD8D0", "primaryTextColor": "#1B1A17", "lineColor": "#6B6862", "fontFamily": "IBM Plex Sans, sans-serif", "fontSize": "15px"}}}%%
flowchart TD
    a["You send a message in tab 1"] e1@--> b["Send appends it to the shared list"]
    b e2@--> c["Tab 1 shows the message"]
    b e3@--> d["Publish NewMessage to SelfTopic"]
    d e4@--> e["NewMessage runs in tab 2"]
    e e5@--> f["Tab 2 shows the message"]
    e1@{ animate: true }
    e2@{ animate: true }
    e3@{ animate: true }
    e4@{ animate: true }
    e5@{ animate: true }
    classDef you fill:#E3EAF2,stroke:#2F5D8A,stroke-width:2px,color:#1B1A17
    classDef seen fill:#FFFFFF,stroke:#2F5D8A,stroke-width:2px,color:#1B1A17
    class a you
    class c,f seen
```

Tabs in one browser share a session cookie, so they share `SelfTopic()`. Another browser gets its own cookie and its own room.

## The controller and the state

```go include="/examples/chat/main.go" lines="16-37"
```

The controller is a single value shared by every tab. It holds what they must agree on, the messages and who is online, behind a mutex. The state is per connection, so `CurrentUser` can differ between two tabs.

<details class="more">
<summary>What goes where</summary>

Put dependencies and shared data on the controller, and serializable UI data in the state. Each connection gets its own copy of the state, so a mutex on the state struct guards nothing.

</details>

## Subscribe, send, publish

```go include="/examples/chat/main.go" lines="41-51"
```

```go include="/examples/chat/main.go" lines="101-135"
```

`Mount` subscribes the connection to its own topic. `Send` appends to the shared list and publishes. `Publish` sends no state: it runs `NewMessage` on every other subscribed connection, and each one reloads its view from the controller.

```go include="/examples/chat/main.go" lines="55-63"
```

`OnConnect` runs on every WebSocket connection, so a second tab starts logged out instead of taking the first tab's user.

## Wire it up

```go include="/examples/chat/main.go" lines="179-198"
```

Method names are action names, so `<form name="send">` reaches `Send` with nothing to register.

## The template

```html include="/examples/chat/chat.tmpl" lines="26-54"
```

The join form shows until the tab has a user. `lvt-fx:scroll="bottom-sticky"` keeps the message list scrolled to the newest message.

## Next steps

- [Counter](/recipes/apps/counter) — the same subscribe-and-publish pair with one number.
- [Todos](/recipes/todos/) — create, edit and delete rows.
- [Seat Picker](/recipes/apps/seat-picker) — sync across users on a shared topic.
- [Pubsub](/recipes/pubsub) — topics and the ACL.
- [Server push](/recipes/server-push) — updates the server starts on its own.
- [PubSub reference](/reference/pubsub) and [Server API reference](/reference/api).
- [LiveTemplate API](https://pkg.go.dev/github.com/livetemplate/livetemplate) and [Go template syntax](https://pkg.go.dev/html/template).

## Appendix

### Run it

```bash
cd examples/chat
GOWORK=off go run main.go
```

Open <http://localhost:8090> in two or more tabs and join in each. A message sent in one tab shows up in the others.

To start from scratch with the `simple` kit, which generates `main.go`, `chat.tmpl`, `go.mod` and `README.md`:

```bash
lvt new chat --kit simple
cd chat
```

For an app that needs a database, use `lvt new myapp --kit multi`.

### Add persistence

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

The store belongs on the controller. Every connection copies the state and round-trips it through JSON.

### Add chat rooms

A room is a topic. Subscribe to the room instead of `SelfTopic()`, and every member of the room gets the publish, other people included:

```go
func (c *ChatController) JoinRoom(state ChatState, ctx *livetemplate.Context) (ChatState, error) {
    state.CurrentRoom = ctx.GetString("room")
    return state, ctx.Subscribe("room/" + state.CurrentRoom)
}
```

A subscription made in an action lasts only for that connection. After a reconnect only `Mount` runs again, so keep the room in persisted state and subscribe to it in `Mount`. A topic you name stays denied until `WithTopicACL` in `main` admits it; the [topic grammar](/reference/pubsub#topic-grammar) lists the allowed names.

### Before production

**Rate-limit sends.** Keep the clock on the controller, keyed by session group. A field on the state resets whenever someone opens a new tab:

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

**Cap the message list.** In `Send`, under the lock:

```go
if len(c.messages) > 100 {
    c.messages = c.messages[len(c.messages)-100:]  // Keep last 100
}
```

**Add sign-in.** Replace the typed username with real credentials:

```go
auth := livetemplate.NewBasicAuthenticator(func(username, password string) (bool, error) {
    return validateUser(username, password)
})

tmpl := livetemplate.New("chat",
    livetemplate.WithDevMode(false),
    livetemplate.WithAuthenticator(auth),
)
```

**Share one room across browsers.** The default authenticator gives each browser its own session group, and so its own room. To put everyone in one room, return the same group for every request:

```go
// Custom authenticator that puts everyone in same session group
type GlobalChatAuthenticator struct{}

func (a *GlobalChatAuthenticator) Identify(r *http.Request) (string, error) {
    return "", nil // Anonymous
}

func (a *GlobalChatAuthenticator) GetSessionGroup(r *http.Request, userID string) (string, error) {
    return "global-chat-room", nil // Everyone shares same group!
}

// Use it:
tmpl := livetemplate.New("chat",
    livetemplate.WithDevMode(true),
    livetemplate.WithAuthenticator(&GlobalChatAuthenticator{}),
)
```
