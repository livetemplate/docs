---
title: "Your First App"
description: "Build a counter in about ten minutes: a plain HTML form, then the browser client, then sync across tabs."
source_repo: https://github.com/livetemplate/docs
source_path: content/getting-started/your-first-app.md
---

# Your First App

Build a counter in about ten minutes: first as a plain HTML form, then with the
browser client, then synced across your tabs. The finished counter runs further
down this page.

> Prerequisite: Go 1.22 or later.

## Step 1 — Create the project

```bash
mkdir counter && cd counter
go mod init counter
go get github.com/livetemplate/livetemplate
```

You now have a `go.mod` in an empty directory. You'll add three files: `counter.go` for the state and actions, `main.go` to start the server, and `counter.tmpl` for the HTML.

## Step 2 — Write the state and actions

Create `counter.go` and add the state:

```go include="/examples/counter-basic/counter.go" lines="5-12"
```

State is a plain value, not a pointer. Each action receives a copy and returns the updated copy.

Then add a controller with two actions:

```go include="/examples/counter-basic/counter.go" lines="14-31"
```

An action is an exported method on the controller, and its name is what the template refers to: `Increment` and `Decrement`. Step 6 adds sync across tabs to this same file.

Next, start the server in `main.go`:

```go
package main

import (
	"log"
	"net/http"

	"github.com/livetemplate/livetemplate"
)

func main() {
	tmpl := livetemplate.Must(livetemplate.New("counter",
		livetemplate.WithParseFiles("counter.tmpl"),
	))
	handler := tmpl.Handle(&CounterController{}, livetemplate.AsState(&CounterState{}))

	mux := http.NewServeMux()
	mux.Handle("/", handler)
	log.Fatal(http.ListenAndServe(":9090", mux))
}
```

`WithParseFiles` loads `counter.tmpl`. `tmpl.Handle(controller, AsState(initial))` returns an `http.Handler`: the controller handles actions, and the initial state is what each new session starts with.

Each browser gets its own counter, through a session cookie. Step 6 explains how that lets your tabs sync.

## Step 3 — Write the template

Create `counter.tmpl`:

```html include="/examples/counter/counter.tmpl"
```

Clicking `<button name="increment">` submits the form, and the server calls `Increment`. The `<link>` and `<script>` tags in `<head>` load the browser client; step 5 shows what changes without them.

## Step 4 — Run it

```bash
go run .
```

Open `http://localhost:9090` to see your counter. The same files also run here, served by this docs site:

```embed-lvt path="/apps/counter-basic/" upstream="http://localhost:9091"
```

Each click updates the count without reloading the page. The browser client sends the click over a WebSocket and applies the change the server sends back.

## Step 5 — Turn JavaScript off

Remove the two client tags from the template:

```html
<link rel="stylesheet" href="{{lvtClientStyleURL}}">
<script defer src="{{lvtClientScriptURL}}"></script>
```

The counter still works. Each click submits the form, and the browser reloads the page with the new count; you'll see a brief flash. This is Tier 1 of [progressive complexity](/guides/progressive-complexity): plain forms that work with no JavaScript.

Put the two tags back and the client opens a WebSocket. A click then sends a message instead of a form POST. The server compares the new render with the previous one and sends back only the text that changed: `Counter: 1` becomes `Counter: 2`.

The Go code and the template don't change. The two tags decide whether a click reloads the page or patches it in place.

## Step 6 — Sync across tabs

So far each tab updates on its own. To keep every tab in the same browser in sync, go back to `counter.go` and add a `Mount` method and one line in each action (highlighted):

```go include="/examples/counter/counter.go" lines="17-45" highlight="20,32,41"
```

`Mount` runs when a tab connects. `SelfTopic()` names a topic that only your own tabs share, and `ctx.Subscribe(ctx.SelfTopic())` signs the tab up for it. In each action, `ctx.Publish(ctx.SelfTopic(), "Increment", nil)` runs the same action in every other tab that signed up. You need both: without `Subscribe` no tab receives the update, and without `Publish` none is sent. [Pubsub](/recipes/pubsub) covers topics in detail.

Here are two counters on the same session:

<div class="firstapp-side-by-side" style="display: grid; grid-template-columns: 1fr 1fr; gap: 1rem;">

```embed-lvt path="/apps/counter/" upstream="http://localhost:9091" session="counter-tour" height="200px"
```

```embed-lvt path="/apps/counter/" upstream="http://localhost:9091" session="counter-tour" height="200px"
```

</div>

Click `+1` in one, and the other updates. On a narrow screen they stack.

> **Why do only your tabs sync?** By default (`AnonymousAuthenticator`), each browser gets its own session through a cookie, and the two counters above share yours. Another browser, or a private window, gets a different cookie and its own counter. On a public site that's the right default: every visitor starts fresh. [Counter (Deep Dive)](/recipes/counter/) explains sessions and scaling.

## What you built

A counter in about 50 lines of Go and HTML that:

- works with JavaScript turned off
- updates in place once the browser client loads
- stays in sync across your tabs

It has no build step, and the template language is the one in Go's standard library.

## Next steps

- [Progressive Complexity](/guides/progressive-complexity) — when to add `lvt-*` attributes and when plain HTML is enough.
- [How a LiveTemplate Update Flows](/recipes/architecture-flow) — what happens between your click and the DOM patch.
- [UI patterns](/recipes/ui-patterns/) — 33 small examples to copy: forms, lists, search, navigation, real-time updates and feedback.
- [Server API reference](/reference/api) — `New`, `Handle`, `Context` and action dispatch.
- [Pubsub](/recipes/pubsub) and [Server push](/recipes/server-push) — syncing other sessions, and sending updates from the server.
- [App recipes](/recipes/apps/) — complete apps: chat, todos, file uploads and login.
