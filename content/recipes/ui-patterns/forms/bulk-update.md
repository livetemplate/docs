---
title: "Bulk Update"
description: "Toggle many checkboxes and commit them in one submit, with a summary flash."
---

# Bulk Update

One form holds a checkbox for every row, and one submit saves them all.

```embed-lvt path="/apps/ui-patterns/forms/bulk-update" upstream="http://localhost:9091" height="360px"
```

## Template

```html include="/examples/patterns/templates/forms/bulk-update.tmpl"
```

## Handler & state

```go include="/examples/patterns/handlers_forms.go" region="bulk-update"
```

```go include="/examples/patterns/state_forms.go" region="bulk-update-state"
```

The boxes have one `name`, and the `value` says which row each one is for. `ctx.Bind` puts the values of the ticked boxes in a list. The list is empty if no box has a tick.

## When to use

- One yes-or-no value across many rows, where one commit is clearer than a save per row.

## Next steps

- [Edit Row](/recipes/ui-patterns/forms/edit-row): edit one row's fields in place.
- [Flash Messages](/recipes/ui-patterns/feedback/flash-messages): the message a submit leaves behind.
