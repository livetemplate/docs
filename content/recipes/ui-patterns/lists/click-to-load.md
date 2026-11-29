---
title: "Click to Load"
description: "Append-only pagination."
source_repo: "https://github.com/livetemplate/docs"
source_path: "examples/patterns/templates/lists/click-to-load.tmpl"
---

# Click to Load

Load More appends the next page of rows to the list.

```embed-lvt path="/apps/ui-patterns/lists/click-to-load" upstream="http://localhost:9091" height="420px"
```

## Template

```html include="/examples/patterns/templates/lists/click-to-load.tmpl"
```

The button's `name="loadMore"` picks the action. `{{if .HasMore}}` swaps it for "End of list" after the last page.

## Handler & state

```go include="/examples/patterns/handlers_lists.go" region="click-to-load"
```

```go include="/examples/patterns/state_lists.go" region="click-to-load-state"
```

`LoadMore` bumps `CurrentPage`, appends that page and sets `HasMore` from whether a full page came back. Because each row has a `data-key`, the update adds the new rows and leaves the rest alone.

## When to use

- Pagination the user controls, with no requests they didn't ask for.

## Next steps

- [Infinite Scroll](/recipes/ui-patterns/lists/infinite-scroll): pages load as the user scrolls.
