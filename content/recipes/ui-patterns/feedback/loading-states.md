---
title: "Loading States"
description: "Show that a slow action is in flight: automatic aria-busy, custom button text, or a reactive attribute toggle."
---

# Loading States

Three ways to show that a slow action is running. All three forms call the same two-second `slowSave` action.

```embed-lvt path="/apps/ui-patterns/feedback/loading-states" upstream="http://localhost:9091" height="340px"
```

## Template

```html include="/examples/patterns/templates/feedback/loading-states.tmpl"
```

While the action runs, the client marks the form `aria-busy="true"` and disables its `<fieldset>`.

## Handler & state

```go include="/examples/patterns/handlers_feedback.go" region="loading-states"
```

```go include="/examples/patterns/state_feedback.go" region="loading-states-state"
```

## When to use

- Any action the user waits on: saving, uploading, calling a slow upstream.

## Next steps

- [Which call to use](/recipes/server-push#which-call-to-use): when the slow work needs more than a waiting state.
- [Async Operations](/recipes/ui-patterns/loading/async-operations): run the slow work without blocking the rest of the page.
