---
title: "Large Table"
description: "10k-row table with filter, sort, append, update, delete, reset (streaming range)."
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

Each `<tr>` carries `data-key="{{.ID}}"`, so a change patches that one row instead of redrawing the table. The sort buttons carry their column in `value`. The filter has no button: typing runs `Change` after a 300 ms pause.

## Handler & state

```go include="/examples/patterns/handlers_lists.go" region="large-table"
```

```go include="/examples/patterns/state_lists.go" region="large-table-state"
```

Every action changes the shared rows or the session's filter and sort, then calls `refreshView`, which filters and sorts a fresh snapshot.

<details class="more">
<summary>Shared rows, a view per session</summary>

The rows live on the controller, behind a mutex, for the life of the process. `Filter`, `SortKey` and `SortDir` live in each session's state. So one visitor's filter never changes what another sees, but a deleted row is gone for everyone. `LARGE_TABLE_SIZE` overrides the 10,000-row seed.

</details>

## When to use

- Data grids with thousands of rows that need live filter, sort and edits on one route.
- A shared dataset where each user keeps their own filter and sort.

## Next steps

- [Delete Row](/recipes/ui-patterns/lists/delete-row): removing one row at a time.
- [Click to Load](/recipes/ui-patterns/lists/click-to-load): growing a list on demand.
