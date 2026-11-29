---
title: "Infinite Scroll"
description: "Auto-load on scroll with IntersectionObserver."
source_repo: "https://github.com/livetemplate/docs"
source_path: "examples/patterns/templates/lists/infinite-scroll.tmpl"
---

# Infinite Scroll

The next page of rows loads when the reader scrolls to the end of the list.

```embed-lvt path="/apps/ui-patterns/lists/infinite-scroll" upstream="http://localhost:9091" height="440px"
```

## Template

```html include="/examples/patterns/templates/lists/infinite-scroll.tmpl"
```

The client watches `<div lvt-scroll-sentinel>` with an IntersectionObserver. When the sentinel scrolls into view, the client sends `load_more`, which runs `LoadMore`. Once `HasMore` is false, "End of list" takes its place.

## Handler & state

```go include="/examples/patterns/handlers_lists.go" region="infinite-scroll"
```

```go include="/examples/patterns/state_lists.go" region="infinite-scroll-state"
```

`LoadMore` bumps the page, appends the next ten rows and sets `HasMore`. It matches [Click to Load](/recipes/ui-patterns/lists/click-to-load) except for the dataset, which has 100 rows here so the pages keep coming.

<details class="more">
<summary>How the client avoids double loads</summary>

Only one `load_more` is in flight at a time. The client waits for its response before it sends another, and stops waiting after 30 seconds.

</details>

## When to use

- Feeds and long lists where scrolling matters more than a page control.
