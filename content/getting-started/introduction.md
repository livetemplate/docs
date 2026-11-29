---
title: "Introduction"
description: "What LiveTemplate is, shown by building a counter: a plain HTML form, a Go controller, live updates, then sync across tabs."
source_repo: https://github.com/livetemplate/docs
source_path: content/getting-started/introduction.md
---

# Introduction

You write an `html/template` and a small Go controller. A button in the template calls the controller method with the same name, and the page shows the new state, which stays on the server.

This page builds a counter that way, then syncs it across your tabs. You need Go 1.26 or later.

## Create the project

```bash
mkdir counter && cd counter
go mod init counter
go get github.com/livetemplate/livetemplate
```

## Write the state and actions

In `counter.go`, add the state and a controller with two actions:

```go include="/examples/counter-basic/counter.go" region="state"
```

```go include="/examples/counter-basic/counter.go" region="actions"
```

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

`Handle` pairs the controller with the starting state.

## Write the template

Create `counter.tmpl`:

```html include="/examples/counter/counter.tmpl"
```

`<button name="increment">` calls `Increment`.

## Run it

```bash
go run .
```

Open `http://localhost:9090`, or click this copy:

```embed-lvt path="/apps/counter-basic/" upstream="http://localhost:9091"
```

## Turn JavaScript off

Remove the two client tags:

```html
<link rel="stylesheet" href="{{lvtClientStyleURL}}">
<script defer src="{{lvtClientScriptURL}}"></script>
```

The counter still works, with a page reload per click. With the tags, only the [changed text](/getting-started/mental-model) comes back.

## Sync across tabs

Add `Mount` and one `Publish` per action (highlighted):

```go include="/examples/counter/counter.go" region="actions" highlight="19,28,37"
```

<div class="firstapp-side-by-side" style="display: grid; grid-template-columns: 1fr 1fr; gap: 1rem;">

```embed-lvt path="/apps/counter/" upstream="http://localhost:9091" session="counter-tour" height="200px"
```

```embed-lvt path="/apps/counter/" upstream="http://localhost:9091" session="counter-tour" height="200px"
```

</div>

Click `+1` in one, and the other follows. `Subscribe` joins your [session's](/guides/sessions) topic, and `Publish` runs the action in your other tabs ([pubsub](/recipes/pubsub)).

## When to use it

Use it for Go apps with live forms, dashboards and views shared between users. Canvas editors and offline-first apps keep their logic in the browser, so a client framework suits them better ([comparison](/#compare)).

## Next steps

- **[How a page updates](/getting-started/mental-model)** — what happened between the click and the new number.
- [Install](/getting-started/install) — the client tags, and the `lvt` CLI.

## Recipes and patterns

- [Counter](/recipes/apps/counter) — this counter, with its full source.
- [UI patterns](/recipes/ui-patterns/) — one idiom per page, each with a live demo.
- [App recipes](/recipes/apps/) — complete apps to run.

## Reference

- [Server API (Go)](/reference/api) — `New`, `Handle`, `Context` and the rest of the Go API.
