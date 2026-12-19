---
title: "Active Search"
description: "Debounced live search."
---

# Active Search

```embed-lvt path="/apps/ui-patterns/search/active-search" upstream="http://localhost:9091" height="400px"
```

## Template

```html include="/examples/patterns/templates/search/active-search.tmpl"
```

The controller's [`Change`](/reference/controller-pattern#live-input-with-change) method receives `query` 300 ms after typing stops.

## Handler & state

```go include="/examples/patterns/handlers_search.go" region="active-search"
```

```go include="/examples/patterns/state_search.go" region="active-search-state"
```

## When to use

- A list that is easier to filter by typing than to page through.
- Matching that belongs on the server: a database query, normalising input, ranking.

## Next steps

- [URL-Preserved Filters](/recipes/ui-patterns/search/url-filters): filter state that survives a reload.
- [Large Table](/recipes/ui-patterns/lists/large-table): the same filter over 10,000 rows, with sort and edits.
- [Live Preview](/recipes/ui-patterns/realtime/live-preview): `Change` that renders what the user types.
