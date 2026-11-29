---
title: "Reconnection Recovery"
description: "Keep state across WebSocket drops and page reloads with the lvt:\"persist\" tag."
source_repo: "https://github.com/livetemplate/docs"
source_path: "examples/patterns/templates/realtime/reconnection.tmpl"
---

# Reconnection Recovery

Keep a counter and a note across a dropped WebSocket or a page reload.

```embed-lvt path="/apps/ui-patterns/realtime/reconnection" upstream="http://localhost:9091" height="400px"
```

```mermaid
%%{init: {"theme": "base", "themeVariables": {"primaryColor": "#FBFAF8", "primaryBorderColor": "#DCD8D0", "primaryTextColor": "#1B1A17", "lineColor": "#6B6862", "fontFamily": "IBM Plex Sans, sans-serif", "fontSize": "15px"}}}%%
flowchart TD
    drop["Socket drops"] e1@--> retry["Client opens a new socket"]
    retry e2@--> load["Server loads persisted fields and renders"]
    load e3@--> seen["Counter and notes come back"]
    e1@{ animate: true }
    e2@{ animate: true }
    e3@{ animate: true }
    classDef browser fill:#E3EAF2,stroke:#2F5D8A,stroke-width:2px,color:#1B1A17
    classDef server fill:#FBF1DC,stroke:#A8741A,stroke-width:2px,color:#1B1A17
    classDef result fill:#E4F0E6,stroke:#3B7A4A,stroke-width:2px,color:#1B1A17
    class drop,retry browser
    class load server
    class seen result
```

The client retries on its 20-second heartbeat, or when the tab becomes visible or the network returns. The server finds the persisted fields by the session cookie's group.

## Template

```html include="/examples/patterns/templates/realtime/reconnection.tmpl"
```

The notes form carries `lvt-form:preserve`, so the client doesn't reset it after Save Notes succeeds.

## Handler & state

```go include="/examples/patterns/handlers_realtime.go" region="reconnection"
```

```go include="/examples/patterns/state_realtime.go" region="reconnection-state"
```

The actions are ordinary. The `lvt:"persist"` tags do the work.

<details class="more">
<summary>Surviving a server restart</summary>

The default session store lives in memory, so a restart loses it. The [Session reference](/reference/session) covers a store that outlives the process.

</details>

## When to use

- Drafts, half-filled forms and running counts.
- State that should survive a deploy, with a store that outlives the process.

## Next steps

- [Pubsub](/recipes/ui-patterns/realtime/pubsub) — per-connection state that does not persist across tabs.
