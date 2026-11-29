---
title: "Value Select"
description: "Cascading dependent selects."
source_repo: "https://github.com/livetemplate/docs"
source_path: "examples/patterns/templates/lists/value-select.tmpl"
---

# Value Select

Pick a make, and the server refills the model list and selects the first model.

```embed-lvt path="/apps/ui-patterns/lists/value-select" upstream="http://localhost:9091" height="340px"
```

## Template

```html include="/examples/patterns/templates/lists/value-select.tmpl"
```

Both selects sit in one form, and changing either runs [`Change`](/reference/controller-pattern#live-input-with-change). The model options come from `.Models`, and the model select stays `disabled` until the user picks a make.

## Handler & state

```go include="/examples/patterns/handlers_lists.go" region="value-select"
```

```go include="/examples/patterns/state_lists.go" region="value-select-state"
```

`Change` checks which field arrived. A new `make` reloads `Models` and selects the first one; a new `model` replaces `Model`. `Mount` fills the make list, and the models too when the state already holds a make.

## When to use

- Dependent dropdowns: country and state, make and model.
- Option sets too large to send to the browser up front.

## Next steps

- [Active Search](/recipes/ui-patterns/search/active-search): `Change` on a text input.
- [Inline Validation](/recipes/ui-patterns/forms/inline-validation): `Change` that returns field errors.
