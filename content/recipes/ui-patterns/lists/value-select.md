---
title: "Value Select"
description: "Cascading dependent selects."
---

# Value Select

```embed-lvt path="/apps/ui-patterns/lists/value-select" upstream="http://localhost:9091" height="340px"
```

## Template

```html include="/examples/patterns/templates/lists/value-select.tmpl"
```

Changing either select runs [`Change`](/reference/controller-pattern#live-input-with-change).

## Handler & state

```go include="/examples/patterns/handlers_lists.go" region="value-select"
```

```go include="/examples/patterns/state_lists.go" region="value-select-state"
```

## When to use

- Dependent dropdowns: country and state, make and model.
- Option sets too large to send to the browser up front.

## Next steps

- [Active Search](/recipes/ui-patterns/search/active-search): `Change` on a text input.
- [Inline Validation](/recipes/ui-patterns/forms/inline-validation): `Change` that returns field errors.
