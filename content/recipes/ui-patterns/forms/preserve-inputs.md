---
title: "Preserving File Inputs"
description: "Keep a file selection (and other inputs) across server re-renders with lvt-form:preserve."
source_repo: "https://github.com/livetemplate/docs"
source_path: "examples/patterns/templates/forms/preserve-inputs.tmpl"
---

# Preserving File Inputs

`lvt-form:preserve` keeps what the user typed and picked in a form after a successful submit.

```embed-lvt path="/apps/ui-patterns/forms/preserve-inputs" upstream="http://localhost:9091" height="360px"
```

## Template

```html include="/examples/patterns/templates/forms/preserve-inputs.tmpl"
```

The client resets a form after each successful submit. `lvt-form:preserve` skips that reset, so the name, the description and the chosen file stay. The server can't put a file back into an input, so without the attribute the user picks the file again.

## Handler & state

```go include="/examples/patterns/handlers_forms.go" region="preserve-inputs"
```

```go include="/examples/patterns/state_forms.go" region="preserve-inputs-state"
```

`Submit` validates the form and flashes the saved name. A failed validation never resets the form, with or without the attribute.

## When to use

- Forms the user submits more than once with the same values, a file included.

## Next steps

- [Reset User Input](/recipes/ui-patterns/forms/reset-input): the default reset, for append-style inputs.
- [Inline Validation](/recipes/ui-patterns/forms/inline-validation): errors next to each field.
