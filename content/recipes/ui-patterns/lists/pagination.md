---
title: "Loading more rows"
description: "Load the next page of a list with a button, or when the reader scrolls to the end."
---

# Loading more rows

A list shows its first page, and the next one arrives on a button click or when the reader scrolls to the end.

```embed-lvt path="/apps/ui-patterns/lists/click-to-load" upstream="http://localhost:9091" height="420px"
```

```embed-lvt path="/apps/ui-patterns/lists/infinite-scroll" upstream="http://localhost:9091" height="440px"
```

## Template

```html include="/examples/patterns/templates/lists/click-to-load.tmpl"
```

Each row has a [`data-key`](/getting-started/mental-model#lists-and-keys).

```html include="/examples/patterns/templates/lists/infinite-scroll.tmpl"
```

## Handler & state

```go include="/examples/patterns/handlers_lists.go" region="click-to-load"
```

```go include="/examples/patterns/state_lists.go" region="click-to-load-state"
```

The scroll demo's `LoadMore` has the same body.

## When to use

- A button, for pagination the user controls, with no requests they did not ask for.
- Scrolling, for feeds and long lists where a page control would get in the way.

## Next steps

- [Large Table](/recipes/ui-patterns/lists/large-table): 10,000 rows on one page, with filter and sort.
- [Active Search](/recipes/ui-patterns/search/active-search): narrow a list by typing instead of paging through it.
- [Lazy Loading](/recipes/ui-patterns/loading/lazy-loading): load slow content after the page appears.
