---
title: "Counter"
description: "A small LiveTemplate counter app demonstrating controller actions, per-session state, DOM patches, and optional realtime sync."
source_repo: "https://github.com/livetemplate/docs"
source_path: "content/recipes/apps/counter.md"
---

# Counter

Build a counter whose buttons call Go methods, and whose count stays in step across your tabs.

## Try it

```embed-lvt path="/apps/counter/" upstream="http://localhost:9091" height="180px"
```

Click `+1` or `-1`. Open this page in a second tab and click there: both tabs follow.

## The state and the actions

```go include="/examples/counter/counter.go" region="state"
```

```go include="/examples/counter/counter.go" region="actions"
```

The state is one number. Each exported method on the controller is an action: it gets a copy of the state and returns the new one. `Mount` subscribes the connection to `SelfTopic()`, and each action publishes itself there, so your other tabs run it too.

<details class="more">
<summary>Controller or state</summary>

The controller is one value for the whole process and holds dependencies, such as a database or a logger. The state is plain data. Each session gets its own copy, which the library can serialize.

</details>

## The template

```html include="/examples/counter/counter.tmpl" lines="11-16"
```

A button's `name` picks the method: `increment` runs `Increment`. The `{{lvtClientScriptURL}}` script tag in the `<head>` loads the client. Without JavaScript the form still posts and the server renders the new page.

## The handler

```go include="/examples/counter/handler.go" lines="57-64"
```

`AnonymousAuthenticator` gives each browser its own session through a cookie. Your tabs share it, and other visitors get their own count.

<details class="more">
<summary>What a click sends</summary>

After a click the server re-renders and sends only the values that changed. The library's own counter test template has six dynamic values. On the second increment the update carries two of them, the count and the timestamp (`testdata/e2e/counter/update_02_large_increment.golden.json`):

```json
{
  "1": "25",
  "4": "2023-01-01 10:10:00"
}
```

The browser keeps the static HTML from the first render and fills in the new values.

</details>

## Next steps

- [Counter (Deep Dive)](/recipes/counter/) — session groups, pubsub and scaling, on this same app.
- [Progressive Complexity](/guides/progressive-complexity) — when to add `lvt-*` attributes, for what plain HTML can't express.
- [Chat](/recipes/apps/chat) — the same pattern with a shared message list.

## Appendix

### Run it

```bash
go run ./examples/counter/cmd          # from the repo root
PORT=8081 go run ./examples/counter/cmd
go run ./examples/counter/cmd --dev    # or LVT_DEV_MODE=true
```

Open <http://localhost:8080>. The app listens on `PORT`, 8080 by default. `--dev` relaxes the WebSocket origin check for any localhost port. Without it, only the docs hosts and a few localhost ports may connect.

This app reads only `PORT` and `LVT_DEV_MODE`. An app that calls `livetemplate.LoadEnvConfig()` also reads the `LVT_*` variables in the [Configuration reference](/reference/configuration). To serve a local build of the client instead of the CDN, see [Install](/getting-started/install#host-the-client-yourself).
