---
title: "Large Table"
description: "A 10,000-row table with filter, sort, append, update, delete and reset."
source_repo: "https://github.com/livetemplate/docs"
source_path: "examples/patterns/templates/lists/large-table.tmpl"
---

# Large Table

A 10,000-row table you can filter, sort, append to, edit and delete from while it stays responsive.

```embed-lvt path="/apps/ui-patterns/lists/large-table" upstream="http://localhost:9091" height="480px"
```

## Template

```html include="/examples/patterns/templates/lists/large-table.tmpl"
```

Each `<tr>` carries a [`data-key`](/getting-started/mental-model#lists-and-keys), so a change patches that one row instead of redrawing the table. The sort buttons carry their column in `value`. The filter has no button: typing runs [`Change`](/reference/controller-pattern#live-input-with-change).

## Handler & state

```go include="/examples/patterns/handlers_lists.go" region="large-table"
```

```go include="/examples/patterns/state_lists.go" region="large-table-state"
```

The rows live on the [controller](/reference/controller-pattern#controller-and-state-types), and `Filter`, `SortKey` and `SortDir` in each session's state. So one visitor's filter never changes what another sees, but a deleted row is gone for everyone.

Every action changes the shared rows or the session's filter and sort, then calls `refreshView`, which filters and sorts a fresh snapshot.

## When to use

- Data grids with thousands of rows that need live filter, sort and edits on one route.
- A shared dataset where each user keeps their own filter and sort.

## Next steps

- [Delete Row](/recipes/ui-patterns/lists/delete-row): removing one row at a time.
- [Loading more rows](/recipes/ui-patterns/lists/pagination): send a page at a time instead of every row.
- [Active Search](/recipes/ui-patterns/search/active-search): the filter by itself.
