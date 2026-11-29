---
title: "Bulk Update"
description: "Toggle many checkboxes and commit them in one submit, with a summary flash."
source_repo: "https://github.com/livetemplate/docs"
source_path: "examples/patterns/templates/forms/bulk-update.tmpl"
---

# Bulk Update

One form holds a checkbox for every row, and one submit saves them all.

```embed-lvt path="/apps/ui-patterns/forms/bulk-update" upstream="http://localhost:9091" height="360px"
```

## Template

```html include="/examples/patterns/templates/forms/bulk-update.tmpl"
```

Each checkbox's `name` is `active-<id>`, so the form carries every row's state in one request.

## Handler & state

```go include="/examples/patterns/handlers_forms.go" region="bulk-update"
```

```go include="/examples/patterns/state_forms.go" region="bulk-update-state"
```

`BulkUpdate` reads each `active-<id>` with `ctx.GetBool`, counts the rows that changed, and flashes the count or "No changes".

## When to use

- Boolean flags across many rows, where one commit is clearer than a save per row.
