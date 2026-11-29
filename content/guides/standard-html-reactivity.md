---
title: "Forms and actions"
description: "A button's name picks the Go method that runs, and the form's fields arrive through ctx: how a plain HTML form drives a LiveTemplate app with no lvt-* attributes."
---

# Forms and actions

Wire a form to Go. The button's `name` picks the method that runs, and the form's fields reach that method through `ctx`. The markup is ordinary HTML.

## A button calls a method

```embed-lvt path="/apps/greet/" upstream="http://localhost:9091" height="230px"
```

```html include="/examples/greet/greet.tmpl" lines="13-16"
```

```go include="/examples/greet/greet.go" lines="19-24"
```

The button is `name="greet"`, so pressing it runs `Greet`. The method reads the `name` field, returns the new state, and the page shows the change. Nothing in the markup is specific to LiveTemplate.

```mermaid
%%{init: {"theme": "base", "themeVariables": {"primaryColor": "#FBFAF8", "primaryBorderColor": "#DCD8D0", "primaryTextColor": "#1B1A17", "lineColor": "#6B6862", "fontFamily": "IBM Plex Sans, sans-serif", "fontSize": "15px"}}}%%
flowchart TD
    press["Press Say hi"] e1@--> send["Form sends greet and name=Ada"]
    send e2@--> run["Greet runs on the server"]
    run e3@--> state["Greet returns Name: Ada"]
    state e4@--> seen["Heading reads Hello, Ada"]
    e1@{ animate: true }
    e2@{ animate: true }
    e3@{ animate: true }
    e4@{ animate: true }
    classDef browser fill:#E3EAF2,stroke:#2F5D8A,stroke-width:2px,color:#1B1A17
    classDef server fill:#FBF1DC,stroke:#A8741A,stroke-width:2px,color:#1B1A17
    classDef result fill:#E4F0E6,stroke:#3B7A4A,stroke-width:2px,color:#1B1A17
    class press,send browser
    class run,state server
    class seen result
```

The same form works over a WebSocket, over plain HTTP, and with JavaScript turned off. [Transports and no JavaScript](/recipes/progressive-enhancement/) covers each one.

## Reading the form's fields

```go
func (c *Controller) Save(s State, ctx *livetemplate.Context) (State, error) {
    s.Title = ctx.GetString("title")   // <input name="title">
    s.Qty = ctx.GetInt("qty")          // <input name="qty" type="number">
    s.Urgent = ctx.GetBool("urgent")   // <input name="urgent" type="checkbox">
    if ctx.Has("note") {               // was the field sent at all?
        s.Note = ctx.GetString("note")
    }
    return s, nil
}
```

Every field the form submits is in `ctx`, keyed by its `name`. `ctx.Bind(&v)` fills a struct in one call.

<details class="more">
<summary>Sending an id with the button</summary>

```html
<button name="delete" value="{{.ID}}">Delete</button>
```

With JavaScript, the button's `value` arrives as `ctx.GetString("value")`, and each `data-*` attribute on the button arrives under its own key. That covers most lists.

Without JavaScript it doesn't. The server finds the pressed button as the one field with an empty value, so a button that carries a value isn't recognised. For a form that must work with no JavaScript, put the id in `<input type="hidden" name="id" value="{{.ID}}">` and leave the button's value empty.

</details>

## Which method runs

| You write | Method |
|---|---|
| `<button name="save">` in a form | `Save` |
| `<button name="save-draft">` | `SaveDraft` |
| A form whose submit button has no `name` | `Submit` |
| `<form name="search">` | `Search`, with JavaScript only |
| `<button name="refresh">` outside any form | `Refresh`, with JavaScript only |

The name matches the method in camelCase, snake_case, kebab-case or exact Go spelling, so `saveDraft`, `save_draft`, `save-draft` and `SaveDraft` all reach `SaveDraft`. It is not case-insensitive. `savedraft` reaches nothing.

The catch is that a name with no matching method fails quietly: nothing runs and no error shows. Check the spelling first when a button seems dead.

## Why no `lvt-*` attribute

A form already says what to send and the pressed button already names itself. So the server reads both, and the markup needs nothing extra. An `lvt-*` attribute is for behaviour HTML has no word for, such as a debounce or a key filter, and [When HTML isn't enough](/guides/progressive-complexity) lists them.

There is a cost. Every form in the app talks to the server, so the markup doesn't show which elements are live. htmx and LiveView mark each one, and that reads more plainly. The [comparison on the home page](/#compare) says where each is the better fit.

## Next steps

- [Controller and state](/reference/controller-pattern) — what a method receives, and when `Mount` runs.
- [Validation and errors](/reference/error-handling) — check the fields and show an error next to each one.
- [Transports and no JavaScript](/recipes/progressive-enhancement/) — the same form over WebSocket, HTTP and no JavaScript.
- [Sync across tabs and users](/recipes/pubsub) — make one tab's action update the others.

## Recipes and patterns

- [Click to Edit](/recipes/ui-patterns/forms/click-to-edit) — switch between a view and a form.
- [Edit Row](/recipes/ui-patterns/forms/edit-row) — edit one row of a table in place.
- [Bulk Update](/recipes/ui-patterns/forms/bulk-update) — one form, many checkboxes.
- [Delete Row](/recipes/ui-patterns/lists/delete-row) — a button that carries an id.
- [Todos](/recipes/todos/) — these forms in a complete app.

## Reference

- [Reading fields](/reference/api#data-extraction) — every `ctx.Get*` method, `Has` and `Bind`.
- [Client Attributes](/reference/client-attributes) — how the client picks the action for a form or button.
