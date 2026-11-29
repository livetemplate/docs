---
title: "Counter (Deep Dive)"
description: "How the counter syncs across tabs with Subscribe and Publish, why AnonymousAuthenticator gives each browser its own session group, and where the pattern stops scaling."
source_repo: https://github.com/livetemplate/docs
source_path: content/recipes/counter/index.md
---

# Counter (Deep Dive)

Learn how the counter from [Your First App](/getting-started/your-first-app) syncs across tabs in one browser, why a second browser gets its own count, and what changes before production.

```embed-lvt path="/apps/counter/" upstream="http://localhost:9091" height="180px"
```

## The handler

```go include="/examples/counter/counter.go" region="state"
```

```go include="/examples/counter/handler.go" lines="49-64"
```

State and controller sit in `counter.go`. The two `livetemplate.With*` options in `handler.go` carry the production choices, and the rest is wiring.

## How session groups work

```mermaid
%%{init: {"theme": "base", "themeVariables": {"primaryColor": "#FBFAF8", "primaryBorderColor": "#DCD8D0", "primaryTextColor": "#1B1A17", "lineColor": "#6B6862", "fontFamily": "IBM Plex Sans, sans-serif", "fontSize": "15px"}}}%%
flowchart TD
    tab1["Tab 1 in your browser"] e1@--> grp["Same cookie, same group"]
    tab2["Tab 2 in your browser"] e2@--> grp
    grp e3@--> synced["Both tabs sync"]
    other["A second browser"] e4@--> own["New cookie, own group"]
    own e5@--> zero["Its counter starts at zero"]
    e1@{ animate: true }
    e2@{ animate: true }
    e3@{ animate: true }
    e4@{ animate: true }
    e5@{ animate: true }
    classDef you fill:#E3EAF2,stroke:#2F5D8A,stroke-width:2px,color:#1B1A17
    classDef seen fill:#FFFFFF,stroke:#2F5D8A,stroke-width:2px,color:#1B1A17
    class tab1,tab2,other you
    class synced,zero seen
```

`AnonymousAuthenticator`, the default, sets a cookie with a session group ID on the first request. `SelfTopic()` resolves to that group, so a publish reaches the tabs of one browser and nobody else.

<details class="more">
<summary>When a browser gets a new group</summary>

1. **First visit.** The browser has no cookie, so `AnonymousAuthenticator.GetSessionGroup` issues a group ID and sets the cookie.
2. **Next tab, refresh or reconnect.** The browser sends the cookie back, and the connection rejoins the same group.
3. **Cleared cookie, private window or another browser.** A new group ID, and the old state is out of reach.
4. **Server restart.** Cookies survive, but in-memory state doesn't. New connections start fresh.

Tabs share a group because they send the same cookie.

</details>

<details class="more">
<summary>Sharing one counter with every visitor</summary>

An authenticator that returns a constant group ID puts every visitor in one group, and the counter becomes global. That suits a marketing page. It fails on a public site, where any stranger's clicks land in every reader's demo. An early version of this recipe did that, and the switch took one line:

```go
// Before — every visitor saw the same global counter
livetemplate.WithAuthenticator(sharedAuth{})

// After — each browser gets its own session group
livetemplate.WithAuthenticator(&livetemplate.AnonymousAuthenticator{})
```

The `Subscribe` and `Publish` calls and the state struct stayed the same.

</details>

## Subscribe and Publish

```go include="/examples/counter/counter.go" region="actions" highlight="19,28,37"
```

`Mount` subscribes each connection to `SelfTopic()`, and each action [publishes](#how-publish-delivers-an-action) to it.

## Two counters, one session

<div class="recipe-side-by-side" style="display: grid; grid-template-columns: 1fr 1fr; gap: 1rem;">

```embed-lvt path="/apps/counter/" upstream="http://localhost:9091" session="recipe-counter-deeper" height="200px"
```

```embed-lvt path="/apps/counter/" upstream="http://localhost:9091" session="recipe-counter-deeper" height="200px"
```

</div>

Click `+1` on one, and the other ticks too. Open this page in a private window, and that counter starts at zero.

## Before production

| Scenario | Works? | Notes |
|---|---|---|
| One user, several tabs, one instance | ✅ | One `Increment` call per subscribed tab, in process. |
| Several users, one instance | ✅ | Each user has their own group, so a publish stays within it. |
| Several users, several instances | ⚠️ | A publish reaches only its own instance. Add Redis with `WithPubSubBroadcaster` ([pubsub reference](/reference/pubsub)). |
| One group with thousands of busy connections | ❌ | Each publish costs one call per connection: 1,000 connections at 100Hz is 100k calls a second. Shard the group. |
| One shared state for every visitor | ⚠️ | A constant group ID does it, and any visitor can then flood every other. Add rate limits, a read-only mode or moderation. |

## Next steps

- [Authentication reference](/reference/authentication) — the full `Authenticator` interface.
- [Pubsub reference](/reference/pubsub) — sync across instances through Redis.
- [Server actions reference](/reference/server-actions) — the action lifecycle and `Publish` ordering.
- [Pubsub](/recipes/pubsub) — sync across tabs and users with `Subscribe` and `Publish`.
- [Server push](/recipes/server-push) — updates from work the server starts with `TriggerAction`.
- [Your First App](/getting-started/your-first-app) — the counter, built from scratch.

## Appendix

### How Publish delivers an action

`Publish("Increment", nil)` queues the action and returns. After the response goes back to the tab that clicked, the framework runs `Increment` on every other connection subscribed to the topic, against that connection's own state.

- **Each connection keeps its own copy of the state.** Publish replays actions; it doesn't share state.
- **The clicking tab doesn't wait.** Its response goes out at once, and the other tabs update a few milliseconds later.
- **No `Subscribe`, no sync.** `Publish` reaches only the connections subscribed to its [topic](/recipes/pubsub), and returns no error when there are none.

### The full handler

```go include="/examples/counter/handler.go" lines="18-47"
```

The docs site's `cmd/site` mounts this recipe, so `handler.go` exposes a `Handler()` constructor with no `main()` of its own. In your own app, write a `main()` that calls `livetemplate.Must(...)`, `tmpl.Handle(...)` and `http.ListenAndServe` inline.

The `embed.FS` and temp-file code at the top exists because `WithParseFiles` takes filesystem paths, and here the template ships inside the binary. With templates in a directory next to the binary, pass the relative path and skip it.
