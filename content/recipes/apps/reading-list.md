---
title: "Reading List"
description: "The app on the landing page: a plain form adds a title, and a search box with two lvt-* attributes filters the list."
---

# Reading List

Build a list that a visitor adds to with a plain form and filters as they type. This is the app on the [landing page](/).

## Try it

```embed-lvt path="/apps/reading-list/" upstream="http://localhost:9091" height="270px"
```

Add a title, then type in the search box. The list changes 300 ms after the last key.

## The template

```html include="/examples/reading-list/list.tmpl" lines="12-21"
```

The form is plain HTML. The button has the name `add`, so a press calls the Go method `Add`. The `required` attribute stops an empty title in the browser.

HTML cannot express "wait until the typing stops", so the search box has two [`lvt-*` attributes](/reference/client-attributes). `lvt-on:input="search"` calls `Search` when the text changes. `lvt-mod:debounce="300"` holds that call until 300 ms after the last key.

## The state

```go include="/examples/reading-list/list.go" lines="10-26"
```

`State` holds the titles and the text in the search box. The template ranges over `Shown`, a method on the state that returns the titles that contain the search text.

A search never changes `Books`. When the visitor clears the search box, the full list comes back.

## The two actions

```go include="/examples/reading-list/list.go" lines="39-62"
```

A request can reach the server without the browser's check, so `Add` calls `ctx.ValidateForm()`, which runs `required` again on the server. If the title is empty, `Add` returns the error, and `{{.lvt.ErrorTag "title"}}` shows it below the input.

`Add` also cuts a long title to 60 characters and keeps only the last 12 titles. The list is on a public page, so the app limits its size.

`Search` stores the text. It does not filter, because `Shown` filters on each render.

## One list for each browser

```go include="/examples/reading-list/handler.go" lines="28-35"
```

`AnonymousAuthenticator` gives each browser its own [session](/guides/sessions), so each visitor has their own list. `AsState` supplies the four titles that a new visitor starts with.

## Next steps

- [Forms and actions](/guides/standard-html-reactivity) explains how a button name becomes a method call.
- [Validation and errors](/reference/error-handling) explains `ValidateForm` and the error tags.
- [Client attributes](/reference/client-attributes) lists each `lvt-*` attribute.

## Appendix

### Run it

Run this command from the root of the `docs` repository:

```bash
GOWORK=off go run ./examples/reading-list/cmd --dev
```

Open `http://localhost:8096`. The full source is in [`examples/reading-list/`](https://github.com/livetemplate/docs/tree/main/examples/reading-list).
