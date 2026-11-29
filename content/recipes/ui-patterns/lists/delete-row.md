---
title: "Delete Row"
description: "Animated row removal."
source_repo: "https://github.com/livetemplate/docs"
source_path: "examples/patterns/templates/lists/delete-row.tmpl"
---

# Delete Row

Each row has a Delete button, and clicking it removes the row from a table every visitor shares.

```embed-lvt path="/apps/ui-patterns/lists/delete-row" upstream="http://localhost:9091" height="380px"
```

## Template

```html include="/examples/patterns/templates/lists/delete-row.tmpl"
```

The Delete button's `value` is the row's ID, and `data-key` on each `<tr>` lets the update drop only that row. `lvt-fx:animate="slide"` animates rows as they enter, which here means after Restore.

## Handler & state

```go include="/examples/patterns/handlers_lists.go" region="delete-row"
```

```go include="/examples/patterns/state_lists.go" region="delete-row-state"
```

`Delete` removes the item under a mutex and copies a fresh snapshot into the session's state. `Mount` copies the same snapshot on every connect, so deletions survive a reload.

## When to use

- Lists where rows go one at a time and the rest should stay put.

## Next steps

- [Large Table](/recipes/ui-patterns/lists/large-table): delete alongside filter, sort and append on 10,000 rows.
