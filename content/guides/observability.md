---
title: "Observability"
description: "What the library exposes to an operator: a Prometheus metrics endpoint, structured logs through log/slog, and liveness and readiness endpoints, with the code that wires each one."
---

# Observability

This page lists what the library exposes to an operator: a Prometheus endpoint, logs through `log/slog`, and two health endpoints.

```go
slog.SetDefault(slog.New(slog.NewJSONHandler(os.Stdout, &slog.HandlerOptions{
    Level: slog.LevelInfo,
})))

handler := tmpl.Handle(&Controller{}, livetemplate.AsState(&State{}))

health := livetemplate.NewHealthHandler(0)
health.RegisterChecker("redis", livetemplate.NewRedisHealthChecker(store))

mux := http.NewServeMux()
mux.Handle("/", handler)
mux.Handle("/metrics", handler.MetricsHandler())
mux.HandleFunc("/health/live", health.Live)
mux.HandleFunc("/health/ready", health.Ready)
```

## Metrics

<a id="metric-migration-v010x--v0110"></a>`handler.MetricsHandler()` answers a `GET` in the Prometheus text format. The numbers cover one template in one process, and no metric has labels. With several instances, scrape each one.

### Publishes and the WebSocket

| Metric | Type | Counts |
|---|---|---|
| `livetemplate_publishes_sent_total` | counter | Published actions queued for a connection, one for each receiving connection. It covers `ctx.Publish`, `handler.Publish`, `Session.TriggerAction` and actions that arrive from another instance |
| `livetemplate_websocket_dispatch_dropped_total` | counter | Published actions the server dropped because a connection's queue was full ([Scaling](/guides/scaling#what-redis-does-not-guarantee)) |
| `livetemplate_websocket_buffer_full_total` | counter | Sends that found a connection's send buffer full |
| `livetemplate_websocket_slow_client_closes_total` | counter | Connections the server closed for that reason |
| `livetemplate_websocket_write_errors_total` | counter | Failed WebSocket writes |
| `livetemplate_websocket_send_buffer_size` | gauge | Messages waiting in send buffers, summed over all connections |
| `livetemplate_connections_rejected_total` | counter | Connections refused with a 503 at `WithMaxConnections` or `WithMaxConnectionsPerGroup` |

`livetemplate_publishes_sent_total` counts at the moment an action joins the queue. A slow client can still lose the update that follows.

### Connections and actions

| Metric | Type | Counts |
|---|---|---|
| `livetemplate_connections_active` | gauge | Open WebSocket connections |
| `livetemplate_groups_active` | gauge | Session groups with at least one open WebSocket |
| `livetemplate_actions_processed_total` | counter | Controller actions run, whether or not they return an error. It covers actions over the WebSocket and HTTP, a navigate, a delivered publish and an upload's completion |
| `livetemplate_action_duration_seconds` | summary | How long each of those took |
| `livetemplate_errors_total` | counter | Actions and navigates that returned an error, failed `Mount` calls and failed renders. A `FieldError`, a `MultiError` and an unknown action name don't count |

### Rendering and updates

| Metric | Type | Counts |
|---|---|---|
| `livetemplate_templates_executed_total`, `livetemplate_template_duration_seconds` | counter, summary | Template executions: one for each update, two for a full page load |
| `livetemplate_trees_built_total`, `livetemplate_build_duration_seconds` | counter, summary | Update trees built from the rendered HTML |
| `livetemplate_trees_diffed_total`, `livetemplate_diff_duration_seconds` | counter, summary | Diffs against the previous tree: every render after a session's first |
| `livetemplate_fingerprint_mismatches_total` | counter | Diffs that found the page's structure changed |
| `livetemplate_full_tree_sends_total` | counter | Updates sent with the static HTML included |
| `livetemplate_dynamics_only_sends_total` | counter | Updates sent with only the changed values |
| `livetemplate_update_payload_bytes` | summary | The size of each update sent, over the WebSocket or as HTTP JSON |

Each summary prints the quantiles 0.5, 0.9, 0.95 and 0.99 over the last 1000 samples. Its `_sum` and `_count` cover the life of the process.

`WithMetricsDisabled()` turns recording off, and the endpoint then answers `404`.

## Logs

The library writes every log line through the default `slog` logger, so the handler you pass to `slog.SetDefault` decides the format and the level. Debug adds a line for each connection, subscription and dispatch.

Most lines carry a `component` attribute, and lines about one session carry `group_id`.

| `component` | Source |
|---|---|
| `live_handler` | Requests, connections, actions, shutdown |
| `pubsub_handler` | Messages that arrive from another instance |
| `redis_broadcaster` | Redis subscriptions and reconnects |
| `redis_session_store` | Reads and writes of saved state |
| `local_session` | `Session.TriggerAction` |
| `upload_handler` | Uploads |

These messages are the ones to alert on.

| Level | Message | Meaning |
|---|---|---|
| WARN | `Pub/sub subscriber failed - cross-instance dispatch disabled` | Redis was unreachable at startup. This instance delivers to its own tabs only, until a restart |
| ERROR | `Reconnect failed` | The broadcaster stopped listening to Redis. Restart the instance |
| ERROR | `Failed to subscribe to topic actions` (`event=topic_action_subscribe_failed`) | Publishes from other instances don't reach this handler |
| ERROR | `Redis persistence failed` | A write of saved state failed after its retries |
| WARN | `Connection rejected (at capacity)` | A connection limit refused a client |
| WARN | `dispatch channel full, dropping broadcast action` | A connection's queue was full and the server dropped a published action |

The library has no request-ID middleware, and its own log lines carry no request ID. To follow one request, wrap the handler in your router's middleware or in `otelhttp.NewHandler(handler, "app")`, and log the ID from your own code.

## Health endpoints

`NewHealthHandler(timeout)` gives two `http.HandlerFunc` methods. A timeout of 0 means five seconds.

| Method | Use it for | Responds |
|---|---|---|
| `Live` | A liveness probe | Always 200 |
| `Ready` | A readiness probe | 200 when every registered checker passes, 503 when one fails. With no checkers it returns 200 |

`Ready` runs the checkers concurrently and reports each one:

```json
{
  "status": "unhealthy",
  "timestamp": "2026-11-29T08:00:00Z",
  "checks": [
    {"name": "redis", "status": "unhealthy", "error": "dial tcp 10.0.0.5:6379: connect: connection refused"}
  ],
  "total_time": "1.0012s"
}
```

| Checker | Checks |
|---|---|
| `NewRedisHealthChecker(store)` | A `PING` on the Redis session store's client, with a one-second timeout |
| `NewSessionStoreHealthChecker(store)` | Writes, reads and deletes the key `__livetemplate_health_check__`. It works with the memory store, the Redis store and a store of your own |
| Your own | Any type with `Check(ctx context.Context) error`. Return within the handler's timeout |

Register a checker for the database too, so an instance that can't reach it stops receiving traffic. `RegisterChecker` is safe to call while the server runs.

## Next steps

- [Scaling](/guides/scaling) — the Redis setup these checks and log lines belong to.
- [Configuration](/reference/configuration) — connection limits and buffer sizes.
- [Go slog documentation](https://pkg.go.dev/log/slog) — handlers, levels and attributes.
