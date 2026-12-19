---
title: "Large Table"
description: "A 10,000-row table that loads in pages: the server pushes rows without scrolling, and scrolling loads more."
---

# Large Table

```embed-lvt path="/apps/ui-patterns/lists/large-table" upstream="http://localhost:9091" height="480px"
```

## Template

```html include="/examples/patterns/templates/lists/large-table.tmpl"
```

Each `<tr>` carries a [`data-key`](/getting-started/mental-model#lists-and-keys). The filter has no button: typing runs [`Change`](/reference/controller-pattern#live-input-with-change).

## Handler & state

```go include="/examples/patterns/handlers_lists.go" region="large-table"
```

```go include="/examples/patterns/state_lists.go" region="large-table-state"
```

The rows live on the [controller](/reference/controller-pattern#controller-and-state-types), and `Filter`, `SortKey` and `SortDir` in each session's state. So one visitor's filter never changes what another sees, but a deleted row is gone for everyone.

The page renders the first 100 rows. When the WebSocket connects, `OnConnect` starts a push that adds 100 rows every 100 ms until 500 are shown. The count then waits for the reader. Scrolling to the sentinel below the table calls `LoadMore`, which adds 100 more. See [Scroll Sentinel](/reference/client-attributes#scroll-sentinel-and-scroll-away). Sort, filter and reset rework every rendered row in the browser, so a small rendered set keeps them fast.

## When to use

- Data grids with thousands of rows that need live filter, sort and edits on one route.
- A shared dataset where each user keeps their own filter and sort.

## Next steps

- [Delete Row](/recipes/ui-patterns/lists/delete-row): removing one row at a time.
- [Loading more rows](/recipes/ui-patterns/lists/pagination): send a page at a time instead of every row.
- [Active Search](/recipes/ui-patterns/search/active-search): the filter by itself.
