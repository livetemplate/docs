---
title: "Scaling"
description: "Run an app on more than one instance: what stops working, the Redis session store and Redis broadcaster that fix it, what the load balancer has to do, and what to check before going live."
---

# Scaling

Run an app on more than one instance. This page lists what stops working when you add the second one, the two Redis pieces that fix it, and the checks to run before going live.

## What changes with several instances

| On one instance | On several | What fixes it |
|---|---|---|
| Fields marked `lvt:"persist"` sit in the process's memory | A reload that lands on another instance starts from fresh state | [Redis session store](#session-state-in-redis) |
| Publishes, `Session.TriggerAction` and `sync` fields reach every connection | They reach only the connections on the instance that ran them | [Redis broadcaster](#pubsub-across-instances) |
| Data on the controller, such as a shared list behind a mutex, has one copy | Each instance has its own copy | A database |
| `WithMaxConnections` caps the app | It caps each instance | Set it for one instance ([Configuration](/reference/configuration)) |
| `/metrics` describes the app | It describes one instance | Scrape every instance ([Observability](/guides/observability)) |

Controllers and templates stay as they are.

## Redis setup

```go
import (
    "github.com/livetemplate/livetemplate"
    "github.com/livetemplate/livetemplate/pubsub"
    "github.com/redis/go-redis/v9"
)

client := redis.NewClient(&redis.Options{
    Addr:        os.Getenv("REDIS_ADDR"),
    DialTimeout: 5 * time.Second,
})

store := livetemplate.NewRedisSessionStore(client)
defer store.Close()

broadcaster := pubsub.NewRedisBroadcaster(client)
defer broadcaster.Close()

tmpl, err := livetemplate.New("app",
    livetemplate.WithSessionStore(store),
    livetemplate.WithPubSubBroadcaster(broadcaster),
)
if err != nil {
    log.Fatal(err)
}
handler := tmpl.Handle(&Controller{}, livetemplate.AsState(&State{}))
```

Both constructors take a `redis.UniversalClient`, so a single node, Sentinel (`redis.NewFailoverClient`) and Cluster (`redis.NewClusterClient`) all work.

`store.Close()` closes the Redis client, and `broadcaster.Close()` doesn't. With a shared client, close the broadcaster first. The two `defer` lines above run in that order.

An app with no `lvt:"persist"` fields saves nothing, so it can skip the store. Skip the broadcaster only if the app also never publishes and never calls `TriggerAction`: [`sync` fields](/guides/sessions#fields-that-follow-the-other-tabs) need it to reach a tab on another instance.

## Session state in Redis

The store holds one Redis hash per session group, at `livetemplate:session:{groupID}`. It contains the group's `lvt:"persist"` fields as JSON. Nothing else from the state goes to Redis, and there are no types to register.

| Behaviour | Detail |
|---|---|
| Expiry | 24 hours after the last read or write. Change it with `livetemplate.WithSessionTTL` |
| A failed write | Three retries, then an error log: `Redis persistence failed`. The action still succeeds, and the user's other tabs keep their old value |
| A failed read | The session starts from fresh state |
| Moving from the memory store | Groups in memory don't move to Redis. Each one starts fresh on its next request |

There is no fallback to memory. While Redis is down, saved fields don't survive a reload.

[Sessions](/guides/sessions) explains groups and `lvt:"persist"`. The [session reference](/reference/session) lists every store option and the contract a custom store must keep.

## Pubsub across instances

```mermaid
%%{init: {"theme": "base", "themeVariables": {"primaryColor": "#FFFFFF", "primaryBorderColor": "#CED6DF", "primaryTextColor": "#0F1A2B", "lineColor": "#5A6472", "fontFamily": "Go, sans-serif", "fontSize": "15px"}}}%%
flowchart TD
    act["Tab A: an action publishes"] e1@--> one["Instance 1 runs it"]
    one e2@--> local["Tabs connected to instance 1"]
    one e3@--> redis["Redis channel for the topic"]
    redis e4@--> two["Instance 2, subscribed to the channel"]
    two e5@--> remote["Tabs connected to instance 2"]
    e1@{ animate: true }
    e2@{ animate: true }
    e3@{ animate: true }
    e4@{ animate: true }
    e5@{ animate: true }
    classDef tab fill:#DDF4FB,stroke:#00ADD8,stroke-width:2px,color:#0F1A2B
    classDef server fill:#FFF4B8,stroke:#C79A00,stroke-width:2px,color:#0F1A2B
    classDef broker fill:#EAE4FA,stroke:#6B4FC8,stroke-width:2px,color:#0F1A2B
    class act,local,remote tab
    class one,two server
    class redis broker
```

With a broadcaster configured, every publish and every `TriggerAction` also goes to a Redis channel. Each other instance that holds a matching connection runs the action for its own tabs. The calls in your controllers don't change ([Sync across tabs and users](/recipes/pubsub), [Server push](/recipes/server-push)).

An instance subscribes to a channel when its first matching connection arrives and unsubscribes when the last one leaves. So an instance receives messages only for the groups, users and topics it has connections for.

### What an operator has to provide

- **Redis reachable at startup.** `Handle()` waits for Redis to confirm the first subscription. If that fails, the handler logs a warning, `Pub/sub subscriber failed - cross-instance dispatch disabled`, and keeps serving. That instance then delivers to its own tabs only, until you restart it.
- **One broadcaster per `Handle()` call.** A second handler that shares a broadcaster fails the same way and logs the same warning. Create one `RedisBroadcaster` for each handler. They can share a Redis client.
- **A dial timeout on the Redis client.** An unreachable Redis delays startup by that long.

### What Redis does not guarantee

Redis Pub/Sub keeps no history. So delivery across instances is at most once.

- **A dropped subscription.** The broadcaster waits (one second by default, `pubsub.WithReconnectDelay`), then subscribes to every channel again and logs `Reconnected successfully`. Messages published in between are lost for that instance. It tries once. If that attempt fails it logs `Reconnect failed` and stops listening, and the instance needs a restart.
- **A failed publish.** The instance that published still delivers to its own tabs, and logs a warning: `Failed to publish topic action to PubSub` or `Session.TriggerAction pubsub publish failed`. `TriggerAction` returns `nil` in that case.
- **A full queue.** Each connection queues up to 16 published actions. When the queue is full the server drops the action, logs `dispatch channel full, dropping broadcast action` and adds one to `livetemplate_websocket_dispatch_dropped_total`. Raise the limit with `livetemplate.WithDispatchBufferSize`.

Treat a publish as a hint to refresh, and read the data from the database in the action that receives it. A tab that missed a publish then catches up on the next one.

## Load balancer

A WebSocket stays on the instance that accepted it, so the load balancer has to pass the `Upgrade` request through and keep idle connections open.

A browser without a WebSocket posts each action over HTTP. Each instance keeps the last tree it rendered for a session group and diffs the next response against it. So for those browsers, pin a group to one instance: use cookie affinity on `livetemplate-id`, or on your own session cookie if you set an authenticator.

On a deploy, call `handler.Shutdown(ctx)` before `server.Shutdown(ctx)`. It refuses new connections with a 503 and sends each open WebSocket a close frame. The client reconnects, lands on another instance, and gets its saved fields back from Redis.

## Checks before going live

Run these against two instances behind the load balancer.

| Check | How | Expected |
|---|---|---|
| Saved state survives a move | Change a persisted field, stop the instance that served you, reload | The field keeps its value |
| A publish crosses instances | Open two tabs on different instances, act in one | The other tab updates |
| Redis subscriptions exist | `redis-cli pubsub channels 'livetemplate:*'` | A `groupaction` channel for each connected group |
| The broadcaster started | Search the startup logs for `Pub/sub subscriber failed` | No match on any instance |
| Readiness follows Redis | Stop Redis, request `/health/ready` | 503, then 200 once Redis is back ([health endpoints](/guides/observability#health-endpoints)) |
| Nothing drops under load | Watch `livetemplate_websocket_dispatch_dropped_total` and `livetemplate_connections_rejected_total` | Both stay flat |
| A deploy keeps sessions | Roll one instance while a tab is open | The tab reconnects with its saved fields |

## Troubleshooting

| Symptom | Likely cause | Look at |
|---|---|---|
| A tab on another instance never updates | No broadcaster, or its startup subscription failed | The startup warning above, and that every instance uses the same Redis |
| Updates stop after a Redis outage | The one reconnect attempt failed | A `Reconnect failed` error. Restart that instance. A recovery logs `Reconnected successfully` with a `dynamic_channels` count |
| A reload loses saved fields | The instances don't share a store, or the group expired | `WithSessionStore` on every instance, and the session TTL |
| Some tabs miss a publish under load | The per-connection queue filled up | `livetemplate_websocket_dispatch_dropped_total` |
| New connections get a 503 | An instance reached `WithMaxConnections` or `WithMaxConnectionsPerGroup` | `Connection rejected (at capacity)` warnings |

## Appendix

### Redis keys and channels

| Key or channel | Carries | An instance subscribes when |
|---|---|---|
| `livetemplate:session:{groupID}` (hash) | A group's saved fields | Never. It reads and writes the key |
| `livetemplate:topic:{topic}` | `ctx.Publish` and `handler.Publish` | A connection subscribes to the topic. A wildcard topic becomes one `PSUBSCRIBE` |
| `livetemplate:groupaction:group:{groupID}` | `Session.TriggerAction` | A connection joins the group |
| `livetemplate:action:user:{userID}` | Actions addressed to a user | A signed-in user connects |
| `livetemplate:broadcast:global` | `PublishGlobal` | The handler starts |
| `livetemplate:broadcast:group:{groupID}` | `PublishToGroup` | A connection joins the group |
| `livetemplate:broadcast:user:{userID}` | `PublishToUser` | A signed-in user connects |

Messages are JSON. Each one carries the publishing instance's ID, and an instance ignores its own messages, because it has already delivered them locally.

Redis matches `*` across `/`, so `room/*` also receives `room/alice/log` from Redis. The handler checks whole segments again before it runs the action, and the app sees only the topics its pattern matches.

### Writing a broadcaster

`WithPubSubBroadcaster` accepts any `pubsub.Broadcaster`. That interface is the required part.

```go
type Broadcaster interface {
    PublishGlobal(payload []byte) error
    PublishToGroup(groupID string, payload []byte) error
    PublishToUser(userID string, payload []byte) error
    PublishServerAction(userID string, action string, data map[string]interface{}) error
    Subscribe(handler MessageHandler) error
    RegisterServerActionHandler(handler ServerActionHandler) error
    Close() error
}
```

The handler looks for six more interfaces with a type assertion. A broadcaster without one of them stays local for that feature, with no error. `RedisBroadcaster` has all of them.

| Interface | Methods | Without it |
|---|---|---|
| `GroupActionBroadcaster` | `PublishGroupAction`, `RegisterGroupActionHandler` | `TriggerAction` reaches local connections only |
| `TopicActionBroadcaster` | `PublishToTopic`, `RegisterTopicActionHandler` | `Publish` reaches local connections only |
| `DynamicSubscriber` | `SubscribeToGroup`, `SubscribeToUser`, `SubscribeToServerAction` and an `UnsubscribeFrom…` for each | No group or user channels |
| `GroupActionSubscriber` | `SubscribeToGroupAction`, `UnsubscribeFromGroupAction` | No group action channels. Needs `DynamicSubscriber` too |
| `TopicChannelSubscriber` | `SubscribeToTopicChannel`, `UnsubscribeFromTopicChannel` | No exact topic channels |
| `TopicPatternSubscriber` | `SubscribeToTopicPattern`, `UnsubscribeFromTopicPattern` | No wildcard topics across instances |

What the handler expects from an implementation:

- **`Subscribe` returns when the transport is ready.** The handler calls it once, inside `Handle()`, and calls the per-connection subscribe methods straight after.
- **Subscriptions count references.** The handler calls a subscribe method once for each connection and the matching unsubscribe once when that connection closes. Open the channel on the first call and close it on the last.
- **Drop your own messages.** The handler delivers locally before it publishes, so a message that returns to its sender would run twice.
- **Drop the second copy of a topic message.** When an exact subscription and a wildcard both match, Redis delivers the message twice. `RedisBroadcaster` gives each message a `Seq` number and drops a repeat of the same instance ID and `Seq`.
- **Publish to the exact topic.** `PublishToTopic` never receives a pattern. A publish to a wildcard topic fails before it reaches the broadcaster.

The handler itself publishes through `PublishGroupAction` and `PublishToTopic` only. It receives on all four handlers.

## Next steps

- [Observability](/guides/observability) — the metrics, log lines and health endpoints named on this page.
- [Session reference](/reference/session) — store options and the custom store contract.
- [Configuration](/reference/configuration) — connection limits and the shutdown timeout.
