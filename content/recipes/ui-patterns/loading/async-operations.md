---
title: "Async Operations"
description: "A loading → success / error state machine for any async server call, driven entirely by server state."
---

# Async Operations

A slow server call with four states: idle, loading, success and error. The demo fails about one fetch in three.

```embed-lvt path="/apps/ui-patterns/loading/async-operations" upstream="http://localhost:9091" height="360px"
```

```mermaid
%%{init: {"theme": "base", "themeVariables": {"primaryColor": "#FFFFFF", "primaryBorderColor": "#CED6DF", "primaryTextColor": "#0F1A2B", "lineColor": "#5A6472", "fontFamily": "Go, sans-serif", "fontSize": "15px"}}}%%
flowchart TD
    press["User clicks Fetch"] e1@--> fetch["Fetch sets loading"]
    fetch e2@--> work["Goroutine does the work"]
    work e3@--> apply["FetchResult sets success or error"]
    apply e4@--> shown["Result or error, with a flash"]
    e1@{ animate: true }
    e2@{ animate: true }
    e3@{ animate: true }
    e4@{ animate: true }
    classDef browser fill:#DDF4FB,stroke:#00ADD8,stroke-width:2px,color:#0F1A2B
    classDef server fill:#FFF4B8,stroke:#C79A00,stroke-width:2px,color:#0F1A2B
    classDef result fill:#DDF5E6,stroke:#1F9D63,stroke-width:2px,color:#0F1A2B
    class press browser
    class fetch,work,apply server
    class shown result
```

## Template

```html include="/examples/patterns/templates/loading/async-operations.tmpl"
```

## Handler & state

```go include="/examples/patterns/handlers_loading.go" region="async-operations"
```

```go include="/examples/patterns/state_loading.go" region="async-operations-state"
```

[`Async`](/recipes/server-push#which-call-to-use) would take one action, but its `apply` function gets no `*Context` for the flash, so the demo uses two.

## When to use

- A user-triggered server call that can fail, with a loading state and then success or error.
- One-shot work with no progress to report.
- Loading and outcome kept as plain server state.

## Next steps

- [Progress Bar](/recipes/ui-patterns/loading/progress-bar): when the work has a percentage to report.
- [Lazy Loading](/recipes/ui-patterns/loading/lazy-loading): when content loads after first paint, without a click.
