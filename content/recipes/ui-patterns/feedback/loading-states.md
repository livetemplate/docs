---
title: "Loading States"
description: "Show that a slow action is in flight — automatic aria-busy, custom button text, or a reactive attribute toggle."
source_repo: "https://github.com/livetemplate/docs"
source_path: "examples/patterns/templates/feedback/loading-states.tmpl"
---

# Loading States

Three ways to show that a slow action is running. All three forms call the same two-second `slowSave` action.

```embed-lvt path="/apps/ui-patterns/feedback/loading-states" upstream="http://localhost:9091" height="340px"
```

## Template

```html include="/examples/patterns/templates/feedback/loading-states.tmpl"
```

The first form has no attributes: while the action runs, the client marks the form `aria-busy="true"` and disables its `<fieldset>`. The second swaps the button text with `lvt-form:disable-with`, and the third toggles an attribute with `lvt-el:setAttr:on:pending` and `:on:done`.

The waiting state lives in the browser and clears on `done`. Since `@livetemplate/client` v0.18.1 the client re-applies `lvt-el:` classes and attributes after each server re-render, so they survive it.

## Handler & state

```go include="/examples/patterns/handlers_feedback.go" region="loading-states"
```

```go include="/examples/patterns/state_feedback.go" region="loading-states-state"
```

`SlowSave` sleeps two seconds so the wait is visible, then records the time.

## When to use

- Any action the user waits on: saving, uploading, calling a slow upstream.

## Choosing an approach

| Need | Reach for |
|---|---|
| Visual feedback only, single action | the three forms on this page |
| Slow work off the event loop | [`Async` + `{{.lvt.Pending}}`](/reference/api#async), no state field |
| Spinner must survive a reconnect, or fan out to peers | `Async` plus a `Loading bool` field tagged `lvt:"persist"` |
| Work starts in `Mount`/`OnConnect`, or reports progress repeatedly | the manual two-action pattern, as in [`greet-loading-server`](/apps/greet-loading-server/) — `Async` is action-handler-only and one-shot |

## Next steps

- [Async Operations](/recipes/ui-patterns/loading/async-operations) — run the slow work without blocking the rest of the page.
