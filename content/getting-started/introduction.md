---
title: "Introduction"
description: "What LiveTemplate is, shown by building a counter: a plain HTML form, a Go controller, live updates, then sync across tabs."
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

Start `counter.go` with the package and the import:

```go
package main

import "github.com/livetemplate/livetemplate"
```

Below them, add the state:

```go include="/examples/counter-basic/counter.go" region="state"
```

Then add the controller and its two actions:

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

Remove the two client tags from `counter.tmpl`:

```html
<link rel="stylesheet" href="{{lvtClientStyleURL}}">
<script defer src="{{lvtClientScriptURL}}"></script>
```

The server reads the template when it starts, so stop it and run `go run .` again.

The counter still works, with a page reload per click. Each click is now a request of its own, and the `lvt:"persist"` tag on `Counter` [keeps the number](/guides/sessions#fields-that-survive-a-reload) between requests.

Put the two tags back. With the tags, only the [changed text](/getting-started/mental-model) comes back.

## Sync across tabs

Each tab has its own number so far. In `counter.go`, add the word `sync` to the tag:

```go include="/examples/counter/counter.go" region="state" highlight="8"
```

Run `go run .` again and open the page in two tabs:

<div class="firstapp-side-by-side" style="display: grid; grid-template-columns: repeat(auto-fit, minmax(min(100%, 240px), 1fr)); gap: 1rem;">

```embed-lvt path="/apps/counter/" upstream="http://localhost:9091" session="counter-tour" height="200px"
```

```embed-lvt path="/apps/counter/" upstream="http://localhost:9091" session="counter-tour" height="200px"
```

</div>

Click `+1` in one, and the other follows. The word `persist` saves the number in your [session](/guides/sessions), and `sync` sends it to your other open tabs.

To reach other users, [publish](/recipes/pubsub) from the action.

## When to use it

Use it for Go apps with live forms, dashboards and views shared between users. Canvas editors and offline-first apps keep their logic in the browser, so a client framework suits them better.

## Next steps

- **[How a page updates](/getting-started/mental-model)** — what happened between the click and the new number.
- [Install](/getting-started/install) — the client tags, and the `lvt` CLI.

## Recipes and patterns

- [UI patterns](/recipes/ui-patterns/) — one idiom per page, each with a live demo.
- [App recipes](/recipes/apps/) — complete apps to run.

## Reference

- [Server API (Go)](/reference/api) — `New`, `Handle`, `Context` and the rest of the Go API.
