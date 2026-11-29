---
title: "Your First App"
description: "Build a counter in about ten minutes: a plain HTML form, then live updates, then sync across tabs."
source_repo: https://github.com/livetemplate/docs
source_path: content/getting-started/your-first-app.md
---

# Your First App

Build a counter in about ten minutes: a plain HTML form first, then live updates, then sync across your tabs.

> Prerequisite: Go 1.22 or later.

## Step 1 — Create the project

```bash
mkdir counter && cd counter
go mod init counter
go get github.com/livetemplate/livetemplate
```

You'll add three files: `counter.go`, `main.go` and `counter.tmpl`.

## Step 2 — Write the state and actions

In `counter.go`, add the state and a controller with two actions:

```go include="/examples/counter-basic/counter.go" region="state"
```

```go include="/examples/counter-basic/counter.go" region="actions"
```

Each exported method is an action the template can call by name.

<details class="more">
<summary>Why the state is a value, not a pointer</summary>

Each action receives a copy of the state and returns the updated copy, and the library swaps it in. Returning an error leaves the old state in place.

</details>

Start the server in `main.go`:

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

`Handle` pairs the controller with the state each new session starts with.

## Step 3 — Write the template

Create `counter.tmpl`:

```html include="/examples/counter/counter.tmpl"
```

`<button name="increment">` calls `Increment`.

## Step 4 — Run it

```bash
go run .
```

Open `http://localhost:9090`, or use the copy running here:

```embed-lvt path="/apps/counter-basic/" upstream="http://localhost:9091"
```

Each click updates the count in place, without a page reload.

## Step 5 — Turn JavaScript off

Remove the two client tags from the template:

```html
<link rel="stylesheet" href="{{lvtClientStyleURL}}">
<script defer src="{{lvtClientScriptURL}}"></script>
```

The counter still works: each click submits the form and reloads the page.

<details class="more">
<summary>What the client changes</summary>

With the tags in, the client opens a WebSocket. A click sends a message instead of a form POST. The server compares the new render with the previous one and sends back only the text that changed: `Counter: 1` becomes `Counter: 2`.

The Go code and the template are the same either way. This is Tier 1 of [progressive complexity](/guides/progressive-complexity): plain forms that work with no JavaScript.

</details>

## Step 6 — Sync across tabs

Add a `Mount` method and one line per action to `counter.go` (highlighted):

```go include="/examples/counter/counter.go" region="actions" highlight="19,28,37"
```

```mermaid
%%{init: {"theme": "base", "themeVariables": {"primaryColor": "#FBFAF8", "primaryBorderColor": "#DCD8D0", "primaryTextColor": "#1B1A17", "lineColor": "#6B6862", "fontFamily": "IBM Plex Sans, sans-serif", "fontSize": "15px"}}}%%
flowchart TD
    a["Tab A: Increment()"] e1@-- "Publish(SelfTopic(), Increment)" --> topic(("Your session's topic"))
    topic e2@--> b["Tab B runs Increment()"]
    topic e3@--> c["Tab C runs Increment()"]
    e1@{ animate: true }
    e2@{ animate: true }
    e3@{ animate: true }
    classDef you fill:#E3EAF2,stroke:#2F5D8A,stroke-width:2px,color:#1B1A17
    classDef seen fill:#FFFFFF,stroke:#2F5D8A,stroke-width:2px,color:#1B1A17
    class a you
    class b,c seen
```

<div class="firstapp-side-by-side" style="display: grid; grid-template-columns: 1fr 1fr; gap: 1rem;">

```embed-lvt path="/apps/counter/" upstream="http://localhost:9091" session="counter-tour" height="200px"
```

```embed-lvt path="/apps/counter/" upstream="http://localhost:9091" session="counter-tour" height="200px"
```

</div>

Click `+1` in one counter, and the other follows. `Subscribe` in `Mount` signs the tab up for `SelfTopic()`, a topic only your tabs share. `Publish` in each action runs the same action in your other tabs.

<details class="more">
<summary>Why only your tabs sync</summary>

By default (`AnonymousAuthenticator`), each browser gets its own session through a cookie, and the two counters above share yours. Another browser, or a private window, gets a different cookie and its own counter. On a public site that's the right default: every visitor starts fresh.

You need both calls. Without `Subscribe` no tab receives the update, and without `Publish` none is sent. [Counter (Deep Dive)](/recipes/counter/) covers sessions and scaling, and [Pubsub](/recipes/pubsub) covers topics.

</details>

## Next steps

- [Progressive Complexity](/guides/progressive-complexity) — when to add `lvt-*` attributes and when plain HTML is enough.
- [UI patterns](/recipes/ui-patterns/) — 33 small examples to copy: forms, lists, search, navigation, real-time updates and feedback.
- [Pubsub](/recipes/pubsub) and [Server push](/recipes/server-push) — syncing other sessions, and sending updates from the server.
- [App recipes](/recipes/apps/) — complete apps: chat, todos, file uploads and login.
