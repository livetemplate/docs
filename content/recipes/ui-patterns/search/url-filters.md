---
title: "URL-Preserved Filters"
description: "Bookmarkable filter state via query params."
source_repo: "https://github.com/livetemplate/docs"
source_path: "examples/patterns/templates/search/url-filters.tmpl"
---

# URL-Preserved Filters

The filter and sort links write the choice into the URL, so a bookmark or a reload shows the same view.

```embed-lvt path="/apps/ui-patterns/search/url-filters" upstream="http://localhost:9091" height="400px"
```

## Template

```html include="/examples/patterns/templates/search/url-filters.tmpl"
```

Each link carries the full query string, keeping the other parameter as it is. The active one gets `aria-current="page"`.

## Handler & state

```go include="/examples/patterns/handlers_search.go" region="url-filters"
```

```go include="/examples/patterns/state_search.go" region="url-filters-state"
```

[`Mount`](/reference/controller-pattern#mount) reads `status` and `sort` from the URL query. A value outside the allowlists keeps the current one, so a stale bookmark still renders. Back and Forward re-run `Mount`, which reads the query again.

## When to use

- A filtered view people share or bookmark.
- Back and Forward should step through filter changes.

## Next steps

- [Active Search](/recipes/ui-patterns/search/active-search): filter by typed text instead of fixed links.
- [Tabs](/recipes/ui-patterns/navigation/tabs): the same query-string links, used to switch panels.
