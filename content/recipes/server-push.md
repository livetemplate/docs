---
title: "Server push"
description: "Push updates from server-owned work (goroutines, timers, subscriptions, background jobs) to one session with session.TriggerAction, or to many sessions at once with a shared topic and handler.Publish."
source_repo: https://github.com/livetemplate/docs
source_path: content/recipes/server-push.md
---

# Server push

Update live pages from work the server starts on its own: a timer, a background job, a webhook.

## Updating one session

```mermaid
%%{init: {"theme": "base", "themeVariables": {"primaryColor": "#FBFAF8", "primaryBorderColor": "#DCD8D0", "primaryTextColor": "#1B1A17", "lineColor": "#6B6862", "fontFamily": "IBM Plex Sans, sans-serif", "fontSize": "15px"}}}%%
flowchart TD
    job["A background job finishes"] e1@--> trig["session.TriggerAction(DataLoaded)"]
    trig e2@--> action["DataLoaded runs on each of the session's connections"]
    action e3@--> tabs["Every open tab of that session re-renders"]
    e1@{ animate: true }
    e2@{ animate: true }
    e3@{ animate: true }
    classDef you fill:#E3EAF2,stroke:#2F5D8A,stroke-width:2px,color:#1B1A17
    classDef seen fill:#FFFFFF,stroke:#2F5D8A,stroke-width:2px,color:#1B1A17
    class job you
    class tabs seen
```

```go
func (c *Controller) OnConnect(state State, ctx *livetemplate.Context) (State, error) {
    session := ctx.Session()
    go func() {
        result := fetchSlowData()                 // background work, no client involved
        _ = session.TriggerAction("DataLoaded", map[string]any{"value": result})
    }()
    return state, nil
}

func (c *Controller) DataLoaded(state State, ctx *livetemplate.Context) (State, error) {
    state.Value = ctx.GetString("value")          // ordinary action — re-render from new state
    return state, nil
}
```

Take the session with `ctx.Session()` while still on a connection, and hand it to the goroutine. `TriggerAction` runs `DataLoaded` as if the client had sent it.

<details class="more">
<summary>When to use Async instead</summary>

If a click starts the slow work and the result goes back to the same connection, use [`livetemplate.Async`](/reference/api#async). It runs the work off the event loop, applies the result, and cancels itself if the connection drops. No goroutine, and no second action to name.

Use `TriggerAction` when the work starts outside an action (`Mount`, `OnConnect`, a webhook, a timer), reports progress more than once, or must reach connections other than the one that started it. `Async` covers none of those.

</details>

<details class="more">
<summary>How TriggerAction differs from pubsub</summary>

`TriggerAction` reaches a session's connections by group ID. It uses no topic, and the receiving connection needs no `Subscribe`. [Pubsub](/recipes/pubsub) is the other way round: an action reaches the connections subscribed to a topic.

</details>

## Updating many sessions

```embed-lvt path="/apps/live-dashboard/" upstream="http://localhost:9091" height="420px"
```

Open the dashboard in two tabs, and both advance together. One `time.Ticker` updates shared state and calls `handler.Publish("dashboard", "Refresh", nil)`, and every connection subscribed to `"dashboard"` in `Mount` re-renders.

<details class="more">
<summary>Why there is no registry of sessions</summary>

Looping over a list of `Session` handles works, but two calls do the same job with nothing to keep:

1. Every connection joins a shared topic in `Mount` with `ctx.Subscribe(topic)`. `Mount` runs again on reconnect, so the subscription survives a dropped connection.
2. A goroutine calls `handler.Publish(topic, action, data)`. It needs no `Context` and is safe to call from anywhere.

</details>

<details class="more">
<summary>Allowing a shared topic</summary>

A topic you name reaches other users, so the library refuses a subscription to it until you allow it with `WithTopicACL`. [Pubsub](/recipes/pubsub) covers which topic to use.

</details>

## Next steps

- [Server Push pattern](/recipes/ui-patterns/realtime/server-push) — a goroutine calling `TriggerAction` once a second.
- [Live dashboard source](https://github.com/livetemplate/docs/tree/main/examples/live-dashboard) — the demo above.
- [Pubsub](/recipes/pubsub) — sync across tabs and users with `Subscribe` and `Publish`.
- [Pubsub or server push](/recipes/pubsub#pubsub-or-server-push) — which call fits which update.
- [Login](/recipes/login/) — sends a finished background result to the browser.
