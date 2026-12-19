---
title: "Session"
---

# Session

When the server saves and restores `lvt:"persist"` fields, the options of the two session stores, the contract for a store of your own, and what happens at a connection limit. [Sessions](/guides/sessions) explains session groups and the tag.

## When the server saves persisted fields

The server saves the tagged fields to the session store under the group ID, and restores them before `Mount` runs.

| Event | `lvt:"persist"` fields | Untagged fields |
|---|---|---|
| First request from a group | Zero value. Saved after `Mount`. | Zero value, filled by `Mount` |
| `GET` on the same path as the group's last `GET` | Restored. Saved after `Mount`. | Zero value, filled by `Mount` |
| `GET` on a different path | Zero value. Saved after `Mount`, which replaces the stored values. | Zero value, filled by `Mount` |
| HTTP `POST` | Restored before `Mount`. Saved only if the action returns no error. | Dropped after the response |
| WebSocket connect or reconnect | Restored. Saved after `Mount`. | Zero value, filled by `Mount`, then kept until the connection closes |
| `OnConnect` | Changes stay in memory until the next save | Kept until the connection closes |
| WebSocket action | Saved if the action returns no error | Kept until the connection closes |
| Action a `ctx.Publish` delivers to a connection | Saved if the action returns no error | Kept until the connection closes |
| An action in another tab of the group changed a `sync` field | Those with the `sync` word replaced with the saved ones, before `Mount`. The others kept. | Kept, then `Mount` runs |
| `TriggerAction` | Saved once per group, after the action has run on each connection | Kept until the connection closes |
| `ctx.Async` result | Saved if the apply function returns no error | Kept until the connection closes |
| Upload completion action | Saved if the action returns no error | Kept until the connection closes |

When an action returns an error, the server drops the state the action returned and saves nothing.

When no field carries the tag, the server never reads or writes the store.

<details class="more">
<summary>How the path check works</summary>

The server compares the cleaned path of each `GET` with the path of the group's last `GET`, so `/posts/a/` and `/posts/a` count as the same path. The query string doesn't count. A request for an asset such as `favicon.ico` doesn't count either.

The last path lives in the process's memory. After a restart, the first `GET` restores whatever the store holds, on any path.

</details>

## Rules for the tag

| Field | Result |
|---|---|
| Exported, tagged `lvt:"persist"` | Saved under its `json` name, or the field name if it has none |
| Unexported | Ignored, with a warning in the log |
| Tagged `json:"-"` | Ignored, with a warning in the log |
| `nil` when saved | Restored as its zero value |
| A tag value other than `persist` | Not persisted. A near miss such as `Persist` logs a warning. |

## Session store interface

```go
type SessionStore interface {
    Get(ctx context.Context, groupID string) interface{}
    Set(ctx context.Context, groupID string, state interface{}) error
    Delete(ctx context.Context, groupID string)
    List(ctx context.Context) []string
}
```

Pass a store to `livetemplate.WithSessionStore(store)`. The default is a `MemorySessionStore`.

A store of your own must keep these rules:

| Rule | Reason |
|---|---|
| `Get` returns the same `[]byte` that `Set` received, or `nil` for a group it doesn't hold | The server passes the tagged fields to `Set` as JSON in a `[]byte`. If `Get` returns any other type, the server logs a warning and starts the group from fresh state on every request. |
| Every method is safe to call from several goroutines | Each connection in a group calls the store |
| `List` returns every group the store still holds | When the state has tagged fields, the server calls it every 10 minutes and drops its cached HTTP template for each group that is missing |
| `Set` returns `nil` only when it stored the state | On an error the server logs it, and the group's other tabs don't take the change |
| `Set` accepts values that aren't `[]byte` | `SessionStoreHealthChecker` writes a struct to test the store |

## `MemorySessionStore`

```go
store := livetemplate.NewMemorySessionStore(
    livetemplate.WithCleanupTTL(12*time.Hour),
    livetemplate.WithCleanupInterval(30*time.Minute),
)
defer store.Close()
```

| Option | Default | Effect |
|---|---|---|
| `WithCleanupTTL(ttl)` | 24 hours | The store removes a group that nothing has read or written for this long |
| `WithCleanupInterval(interval)` | 1 hour | How often the store looks for idle groups |

`Close()` stops the cleanup goroutine. Groups live in the process's memory, so a restart loses them and a second instance can't see them.

## `RedisSessionStore`

```go
client := redis.NewClient(&redis.Options{Addr: "localhost:6379"})

store := livetemplate.NewRedisSessionStore(client,
    livetemplate.WithSessionTTL(24*time.Hour),
    livetemplate.WithMaxRetries(5),
    livetemplate.WithRetryDelay(200*time.Millisecond),
)
defer store.Close()
```

| Option | Default | Effect |
|---|---|---|
| `WithSessionTTL(ttl)` | 24 hours | Redis expires a group this long after its last read or write |
| `WithMaxRetries(n)` | 3 | Retries for a failed Redis command |
| `WithRetryDelay(delay)` | 100ms | First retry delay. Each later retry doubles it. |

| Method | Use |
|---|---|
| `Ping()` | Returns an error if Redis doesn't answer within a second |
| `PingContext(ctx)` | The same, under your context |
| `Close()` | Stops the worker that refreshes TTLs and closes the Redis client |

`NewRedisSessionStore` takes any `redis.UniversalClient`: a single node, a cluster, a ring or a sentinel client.

Each group is one Redis hash at `livetemplate:session:{groupID}`. Its `state` field holds the JSON and its `_meta` field holds the schema version and the update time. [Scaling](/guides/scaling) covers running Redis with several instances.

<details class="more">
<summary>Entries written before the hash format</summary>

A key that holds a gob-encoded blob can't restore into the current state types. `Get` deletes such a key and returns `nil`, so that group starts from fresh state.

</details>

## Connection limits

[Configuration](/reference/configuration#websocket-options) lists the options and their defaults. This table lists what a client sees at each limit.

| Limit | Option | At the limit |
|---|---|---|
| Connections on the handler | `WithMaxConnections` | The server answers the WebSocket handshake with `503 Service at capacity, please try again later` |
| Connections in one group | `WithMaxConnectionsPerGroup` | The same `503`, for that group only |
| Messages per second on one connection | `WithMessageRateLimit` | The server drops the message and replies with the error `_rate_limit: Too many requests. Please slow down.` The connection stays open. |
| Queued outgoing messages on one connection | `WithWebSocketBufferSize` | The server closes the connection |

The server checks both connection limits before it upgrades the request, so a refused client never holds a socket. HTTP requests don't count toward either limit.

## State safety

`AsState` checks the state type when the handler registers and panics if a field holds a dependency:

```
livetemplate.AsState: field DB appears to be a dependency (*sql.DB) - move to controller
```

`AssertPureState[T](t)` runs the same check and fails a test. [Controller and state](/reference/controller-pattern) explains why state is plain data.

The check matches these nine types by name:

| Types | Kind |
|---|---|
| `*sql.DB`, `*sql.Tx`, `*sql.Conn` | Database |
| `*slog.Logger`, `*log.Logger` | Logging |
| `*http.Client` | Network |
| `*redis.Client` | Cache |
| `io.Writer`, `io.Reader` | I/O |

It looks inside nested structs, pointers to structs, slices, arrays and maps. So it catches `type AppDB struct{ *sql.DB }`. It misses a defined pointer type such as `type AppDB *sql.DB`, and any type outside the list, such as `*pgxpool.Pool`.

The server copies state through JSON, which catches some of what the check misses:

| Field | When | Result |
|---|---|---|
| A type in the list | `AsState`, at registration | Panic that names the field and the type |
| A type in the list | `AssertPureState`, in a test | Test failure that names the field and the type |
| A function or a channel | Every request | JSON error, and the request fails |
| An unexported field | Every copy | Dropped without an error |

## Next steps

- [Authentication reference](/reference/authentication) — how a request gets its group ID.
- [Configuration](/reference/configuration) — every option and environment variable.
- [Scaling](/guides/scaling) — Redis and several instances.
