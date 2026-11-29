---
title: "Reset User Input"
description: "Clear a form automatically after a successful submit — no extra attributes."
source_repo: "https://github.com/livetemplate/docs"
source_path: "examples/patterns/templates/forms/reset-input.tmpl"
---

# Reset User Input

Send a message and the input clears, ready for the next one.

```embed-lvt path="/apps/ui-patterns/forms/reset-input" upstream="http://localhost:9091" height="300px"
```

## Template

```html include="/examples/patterns/templates/forms/reset-input.tmpl"
```

A plain form and the list of messages, with no reset attribute. The client calls `form.reset()` after each successful submit. With no JavaScript the page reloads, and the input has no `value`, so it comes back empty.

## Handler & state

```go include="/examples/patterns/handlers_forms.go" region="reset-input"
```

```go include="/examples/patterns/state_forms.go" region="reset-input-state"
```

`Submit` appends the message to `Messages`. It has nothing to clear.

## When to use

- Append-style inputs, such as chat, comments and tags.

## Next steps

- [Preserving File Inputs](/recipes/ui-patterns/forms/preserve-inputs): `lvt-form:preserve` turns the reset off.
