---
title: "Reconnection Recovery"
description: "Keep state across WebSocket drops and page reloads with the lvt:\"persist\" tag."
---

# Reconnection Recovery

Keep a counter and a note across a dropped WebSocket or a page reload.

```embed-lvt path="/apps/ui-patterns/realtime/reconnection" upstream="http://localhost:9091" height="400px"
```

```mermaid
%%{init: {"theme": "base", "themeVariables": {"primaryColor": "#FFFFFF", "primaryBorderColor": "#CED6DF", "primaryTextColor": "#0F1A2B", "lineColor": "#5A6472", "fontFamily": "Go, sans-serif", "fontSize": "15px"}}}%%
flowchart TD
    drop["Socket drops"] e1@--> retry["Client opens a new socket"]
    retry e2@--> load["Server loads persisted fields and renders"]
    load e3@--> seen["Counter and notes come back"]
    e1@{ animate: true }
    e2@{ animate: true }
    e3@{ animate: true }
    classDef browser fill:#DDF4FB,stroke:#00ADD8,stroke-width:2px,color:#0F1A2B
    classDef server fill:#FFF4B8,stroke:#C79A00,stroke-width:2px,color:#0F1A2B
    classDef result fill:#DDF5E6,stroke:#1F9D63,stroke-width:2px,color:#0F1A2B
    class drop,retry browser
    class load server
    class seen result
```

<details class="more">
<summary>When the client reconnects</summary>

The client retries on its 20-second heartbeat, or when the tab becomes visible or the network returns.

</details>

## Template

```html include="/examples/patterns/templates/realtime/reconnection.tmpl"
```

The notes form carries [`lvt-form:preserve`](/guides/progressive-complexity#forms-and-links), so the client doesn't reset it after Save Notes succeeds.

## Handler & state

```go include="/examples/patterns/handlers_realtime.go" region="reconnection"
```

```go include="/examples/patterns/state_realtime.go" region="reconnection-state"
```

Neither action does anything about the reconnect. `Counter` and `Notes` carry [`lvt:"persist"`](/guides/sessions#fields-that-survive-a-reload), so the server saves them after each action and restores them on the next connection.

The demo keeps them in the default [session store](/guides/sessions#session-stores), which lives in memory. So a server restart loses both.

## When to use

- Drafts, half-filled forms and running counts.
- State that should survive a deploy, with a store that outlives the process.

## Next steps

- [Progress Bar](/recipes/ui-patterns/loading/progress-bar) — persisted fields on a job that is still running.
- [Presence and Sync](/recipes/ui-patterns/realtime/presence) — state that every user shares.
