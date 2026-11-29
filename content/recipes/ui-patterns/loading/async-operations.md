---
title: "Async Operations"
description: "A loading → success / error state machine for any async server call, driven entirely by server state."
source_repo: "https://github.com/livetemplate/docs"
source_path: "examples/patterns/templates/loading/async-operations.tmpl"
---

# Async Operations

A slow server call with four states: idle, loading, success and error. The demo fails about one fetch in three.

```embed-lvt path="/apps/ui-patterns/loading/async-operations" upstream="http://localhost:9091" height="360px"
```

```mermaid
%%{init: {"theme": "base", "themeVariables": {"primaryColor": "#FBFAF8", "primaryBorderColor": "#DCD8D0", "primaryTextColor": "#1B1A17", "lineColor": "#6B6862", "fontFamily": "IBM Plex Sans, sans-serif", "fontSize": "15px"}}}%%
flowchart TD
    press["User clicks Fetch"] e1@--> fetch["Fetch sets loading"]
    fetch e2@--> work["Goroutine does the work"]
    work e3@--> apply["FetchResult sets success or error"]
    apply e4@--> shown["Result or error, with a flash"]
    e1@{ animate: true }
    e2@{ animate: true }
    e3@{ animate: true }
    e4@{ animate: true }
    classDef browser fill:#E3EAF2,stroke:#2F5D8A,stroke-width:2px,color:#1B1A17
    classDef server fill:#FBF1DC,stroke:#A8741A,stroke-width:2px,color:#1B1A17
    classDef result fill:#E4F0E6,stroke:#3B7A4A,stroke-width:2px,color:#1B1A17
    class press browser
    class fetch,work,apply server
    class shown result
```

## Template

```html include="/examples/patterns/templates/loading/async-operations.tmpl"
```

Every branch reads `.Status`. While it is `loading`, the button reads "Fetching..." and can't be pressed. The error string sits in an `aria-live` `<mark>` beside the `FlashTag` alert.

## Handler & state

```go include="/examples/patterns/handlers_loading.go" region="async-operations"
```

```go include="/examples/patterns/state_loading.go" region="async-operations-state"
```

`Fetch` ignores a second click while one fetch runs and checks the session before it changes state. The goroutine then sends `fetchResult` with `session.TriggerAction`.

`FetchResult` sets a flash on both outcomes, and a flash needs the `*Context`. The `apply` function of `Async` gets none, so the demo uses two actions where [`Async`](/recipes/server-push#which-call-to-use) would take one.

## When to use

- A user-triggered server call that can fail, with a loading state and then success or error.
- One-shot work with no progress to report.
- Loading and outcome kept as plain server state.

## Next steps

- [Progress Bar](/recipes/ui-patterns/loading/progress-bar) — when the work has a percentage to report.
- [Lazy Loading](/recipes/ui-patterns/loading/lazy-loading) — when content loads after first paint, without a click.
