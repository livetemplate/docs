---
title: "Loading more rows"
description: "Load the next page of a list with a button, or when the reader scrolls to the end."
source_repo: "https://github.com/livetemplate/docs"
source_path: "content/recipes/ui-patterns/lists/pagination.md"
---

# Loading more rows

A list shows its first page, and the next one arrives on a button click or when the reader scrolls to the end.

```embed-lvt path="/apps/ui-patterns/lists/click-to-load" upstream="http://localhost:9091" height="420px"
```

Load More appends the next ten rows.

```embed-lvt path="/apps/ui-patterns/lists/infinite-scroll" upstream="http://localhost:9091" height="440px"
```

Here the next ten load when the end of the list scrolls into view.

## Template

```html include="/examples/patterns/templates/lists/click-to-load.tmpl"
```

`{{if .HasMore}}` shows the Load More button, and "End of list" after the last page. Each row has a [`data-key`](/getting-started/mental-model#lists-and-keys), so the update adds the new rows and leaves the rest alone.

```html include="/examples/patterns/templates/lists/infinite-scroll.tmpl"
```

The scroll version puts `<div lvt-scroll-sentinel>` where the button was. The client watches it with an IntersectionObserver. When the sentinel scrolls into view, the client sends `load_more`, which runs `LoadMore`.

<details class="more">
<summary>How the client avoids double loads</summary>

Only one `load_more` is in flight at a time. The client waits for its response before it sends another, and stops waiting after 30 seconds.

</details>

## Handler & state

```go include="/examples/patterns/handlers_lists.go" region="click-to-load"
```

```go include="/examples/patterns/state_lists.go" region="click-to-load-state"
```

`LoadMore` bumps `CurrentPage`, appends that page and sets `HasMore` from whether a full page came back.

The scroll demo's `LoadMore` has the same body. It reads a list of 100 rows instead of 25, so the pages keep coming.

## When to use

- A button, for pagination the user controls, with no requests they didn't ask for.
- Scrolling, for feeds and long lists where a page control would get in the way.

## Next steps

- [Large Table](/recipes/ui-patterns/lists/large-table): 10,000 rows on one page, with filter and sort.
- [Active Search](/recipes/ui-patterns/search/active-search): narrow a list by typing instead of paging through it.
- [Lazy Loading](/recipes/ui-patterns/loading/lazy-loading): load slow content after the page appears.
