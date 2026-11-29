---
title: "Click to Edit"
description: "Swap a record between a read-only view and an inline edit form — all server-rendered, no client state."
source_repo: "https://github.com/livetemplate/docs"
source_path: "examples/patterns/templates/forms/click-to-edit.tmpl"
---

# Click to Edit

A record shows read-only until the user clicks Edit, and then the same region becomes a form.

```embed-lvt path="/apps/ui-patterns/forms/click-to-edit" upstream="http://localhost:9091" height="340px"
```

## Template

```html include="/examples/patterns/templates/forms/click-to-edit.tmpl"
```

One `{{if .Editing}}` picks the branch: a table and an Edit button, or the form with Save and Cancel. Each button [calls the method it's named for](/guides/standard-html-reactivity#a-button-calls-a-method).

## Handler & state

```go include="/examples/patterns/handlers_forms.go" region="click-to-edit"
```

```go include="/examples/patterns/state_forms.go" region="click-to-edit-state"
```

`Edit` and `Cancel` only flip `Editing`. `Save` also stores the submitted fields.

## When to use

- A record people read often and edit now and then, without a separate edit page.

## Next steps

- [Edit Row](/recipes/ui-patterns/forms/edit-row): inline editing for many rows in a table.
- [Inline Validation](/recipes/ui-patterns/forms/inline-validation): check the fields before `Save` stores them.
