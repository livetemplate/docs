---
title: "Edit Row"
description: "Inline-edit one row of a table in place while the others stay read-only."
source_repo: "https://github.com/livetemplate/docs"
source_path: "examples/patterns/templates/forms/edit-row.tmpl"
---

# Edit Row

Any row of the table turns into an edit form in place, one row at a time.

```embed-lvt path="/apps/ui-patterns/forms/edit-row" upstream="http://localhost:9091" height="360px"
```

## Template

```html include="/examples/patterns/templates/forms/edit-row.tmpl"
```

`{{if eq $.EditingID .ID}}` renders the form for the open row and plain cells for the rest. The Edit and Save buttons carry the row ID in [`value`](/guides/standard-html-reactivity#reading-the-forms-fields).

## Handler & state

```go include="/examples/patterns/handlers_forms.go" region="edit-row"
```

```go include="/examples/patterns/state_forms.go" region="edit-row-state"
```

`Edit` stores the clicked ID in `EditingID`. `Save` writes the fields to that contact and clears it, and `Cancel` only clears it. One ID means no per-row flags.

## When to use

- Tables where users edit rows in place, one at a time.

## Next steps

- [Click to Edit](/recipes/ui-patterns/forms/click-to-edit): the same idea for a single record.
- [Bulk Update](/recipes/ui-patterns/forms/bulk-update): change a flag on many rows in one submit.
- [Delete Row](/recipes/ui-patterns/lists/delete-row): remove a row instead of editing it.
