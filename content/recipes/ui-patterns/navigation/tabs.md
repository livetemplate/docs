---
title: "Tabs"
description: "Server-driven tabs as query-param links, routed over the WebSocket with no HTTP round-trip."
source_repo: "https://github.com/livetemplate/docs"
source_path: "examples/patterns/templates/navigation/tabs.tmpl"
---

# Tabs

Each tab is a link to `?tab=…`, and the server renders the panel the URL names.

```embed-lvt path="/apps/ui-patterns/navigation/tabs" upstream="http://localhost:9091" height="360px"
```

## Template

```html include="/examples/patterns/templates/navigation/tabs.tmpl"
```

The tabs are plain links, and the active one gets `aria-current="page"`. Switching tabs re-renders the template, and the click travels the way [SPA Navigation](/recipes/ui-patterns/navigation/spa-navigation) shows for same-path links.

## Handler & state

```go include="/examples/patterns/handlers_navigation.go" region="tabs"
```

```go include="/examples/patterns/state_navigation.go" region="tabs-state"
```

`Mount` reads `tab` from the URL query on the first load and on every tab click. So a bookmark of `?tab=settings` opens on Settings. A value outside `validTabs` resets to Overview.

## When to use

- Sections that each need a URL someone can bookmark or share.
- A small, known set of tabs, where an allowlist keeps stale links safe.

## Next steps

- [URL Filters](/recipes/ui-patterns/search/url-filters): a search form whose filters live in the query string.
- [Navigate Action Reference](/reference/navigate): what `Mount` must handle when it runs again.
