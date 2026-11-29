---
title: "Active Search"
description: "Debounced live search."
source_repo: "https://github.com/livetemplate/docs"
source_path: "examples/patterns/templates/search/active-search.tmpl"
---

# Active Search

Type in the box and the server filters the contact list as you go.

```embed-lvt path="/apps/ui-patterns/search/active-search" upstream="http://localhost:9091" height="400px"
```

## Template

```html include="/examples/patterns/templates/search/active-search.tmpl"
```

Because the controller has a `Change` method, the client wires every named field whose `value` comes from the template, as the [Controller pattern](/reference/controller-pattern) describes. Here that's the input's `value="{{.Query}}"`. The client sends a `change` action with `query` 300 ms after typing stops, and the table re-renders.

## Handler & state

```go include="/examples/patterns/handlers_search.go" region="active-search"
```

```go include="/examples/patterns/state_search.go" region="active-search-state"
```

`Mount` shows the whole directory on the first render. `Change` re-runs `searchContacts` when the message carries `query`.

## When to use

- A list that's easier to filter by typing than to page through.
- Matching that belongs on the server: a database query, normalising input, ranking.

## Next steps

- [URL-Preserved Filters](/recipes/ui-patterns/search/url-filters): filter state that survives a reload.
