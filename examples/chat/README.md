# Chat

A chat room in two files, `main.go` and `chat.tmpl`. A message that you send in one browser tab shows up in the other tabs of that browser.

The [Chat recipe](https://livetemplate.fly.dev/recipes/apps/chat) explains the code step by step.

## Run it

```bash
cd examples/chat
GOWORK=off go run main.go
```

1. Open <http://localhost:8090> in two tabs of one browser.
2. Join with a different name in each tab.
3. Send a message in one tab. The other tab shows it without a reload.

Another browser has its own session, so your new messages do not reach it until it reloads the page.

To use another port, set `PORT`.

## How it works

- **`ChatController`** holds the messages and the names of the people online. One controller serves every tab, so all tabs show the same list.
- **`ChatState`** holds what one tab shows. `CurrentUser` is in the state, so two tabs can join under two names.
- **`Mount`** subscribes the tab to `ctx.SelfTopic()`, which reaches the tabs of the same browser.
- **`Join` and `Send`** change the controller and then publish. The other tabs run `UserJoined` or `NewMessage`, and read the new data from the controller.
- **`chat.tmpl`** shows the join form until the tab has a user. The `name` of a form picks the method: `<form name="send">` calls `Send`.

The messages are in memory. They are gone when the server stops.

## Test it

```bash
go test ./examples/chat/
```

The tests start the server and drive Chrome. Run them from the root of the repository.
