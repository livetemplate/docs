---
title: "Server Actions"
---

# Server Actions

`Session.TriggerAction` runs a controller action from server code, on every connection in one session. This page is its contract: where a `Session` comes from, which connections it reaches, what the triggered action can do, what the call returns, and what a disconnect loses. [Server push and slow work](/recipes/server-push) teaches it with a running timer.

## The Session interface

```go
type Session interface {
    TriggerAction(action string, data map[string]interface{}) error
}
```

`ctx.Session()` returns one. It is never nil in `Mount`, `OnConnect` or an action.

```go
func (c *JobController) OnConnect(state JobState, ctx *livetemplate.Context) (JobState, error) {
    session := ctx.Session()
    go func() {
        for i := 1; i <= 60; i++ {
            select {
            case <-ctx.Done(): // this WebSocket closed
                return
            case <-time.After(time.Second):
            }
            if err := session.TriggerAction("tick", map[string]interface{}{"n": i}); err != nil {
                return
            }
        }
    }()
    return state, nil
}
```

| Where you call `ctx.Session()` | What `TriggerAction` reaches |
|---|---|
| `Mount`, `OnConnect`, or an action over a WebSocket | Every connection in this connection's session |
| An action over an HTTP POST | The open WebSockets of the request's session. The POST's own response isn't one of them |
| An action that `TriggerAction` or a `Publish` started | The same session. The call works, and a method that triggers itself loops until the session disconnects |

## Which connections it reaches

A `Session` reaches one session group and no other. With the default authenticator that is every tab of one browser ([Sessions](/guides/sessions)). A custom authenticator decides the grouping ([Authentication](/reference/authentication)).

Because a `Session` can't name another group, an action can't push to another user through it. Reaching other sessions takes a topic, and the topic's ACL is the check on who may listen ([Sync across tabs and users](/recipes/pubsub)).

| To reach | Use |
|---|---|
| The tabs of this session, from a goroutine | `session.TriggerAction` |
| A signed-in user by ID, from anywhere | `ctx.Subscribe(ctx.SelfTopic())` in `Mount`, then `handler.Publish(livetemplate.UserTopic(id), action, data)` |
| Every viewer of a page | A named topic and [`handler.Publish`](/recipes/server-push#updating-many-sessions) |

Don't keep a map of `Session` values keyed by user to do the second row's job. The topic needs no `OnConnect` and `OnDisconnect` bookkeeping, and it signs up again by itself on reconnect because `Mount` runs again.

With several instances, a broadcaster that implements `pubsub.GroupActionBroadcaster` also sends the call to the other instances, which run it on their own connections for that session ([Scaling](/guides/scaling)).

## What the triggered action can do

The action is an ordinary controller method. It runs once on each connection in the session, against that connection's state, and each connection gets its own update.

| In the triggered action | Behaviour |
|---|---|
| `ctx.GetString` and the other getters | Read the `data` map. The library copies the map's top level when you call `TriggerAction`, so reusing the map afterwards is safe |
| Returned state | Saved like any action's, then rendered |
| Returned error | Logged as a warning. The state stays as it was, nothing renders, and the user sees no error |
| `ctx.Publish` | Dropped, and logged as an error. This stops one publish from setting off another on every peer |
| `livetemplate.Async` | Ignored, with a warning in the log |
| `ctx.Session().TriggerAction` | Allowed |
| `ctx.Done()` | Not tied to the connection. Don't wait on it to stop work |
| `ctx.Redirect`, `ctx.SetCookie` | Return `ErrNoHTTPContext` |
| Message rate limit | Not applied |

## Thread safety

`TriggerAction` is safe to call from any goroutine, and a `Session` value is safe to share between goroutines. The call only queues the action. Each connection then runs its queue one item at a time, so a triggered action never runs alongside a click on the same connection.

The controller is the part to be careful with. One controller value serves every session, so a `session` field on it holds whichever session connected last. `OnDisconnect()` takes no arguments and can't say which session left.

- Keep the `Session` in the goroutine's closure, as the example above does.
- If code outside the goroutine has to stop it, keep the cancel functions in a `sync.Map` keyed by `ctx.GroupID()`.
- In `OnConnect` and in an action over a WebSocket, `ctx.Done()` fires when that WebSocket closes. In an action over an HTTP POST it fires when the request ends.

## What the call returns

| Situation | Returns |
|---|---|
| `action` is `""` | An error |
| One instance, and the session has no open connection | An error wrapping `livetemplate.ErrSessionDisconnected` |
| The session has an open connection on this instance | `nil`. The action waits in each connection's queue |
| The broadcaster is a `GroupActionBroadcaster` | `nil`, always. A connection may be open on another instance |
| The broadcaster is a `GroupActionBroadcaster` and its publish fails | `nil`, with a warning in the log |

So the error stops a goroutine on one instance and tells it nothing on several. Give every loop its own bound as well: a count, or a context you cancel.

```go
if err := session.TriggerAction("tick", data); err != nil {
    if errors.Is(err, livetemplate.ErrSessionDisconnected) {
        return // no tab left
    }
    slog.Warn("TriggerAction failed", "err", err)
}
```

A broadcaster that lacks `GroupActionBroadcaster` counts as one instance here.

## Disconnects and reconnects

`TriggerAction` doesn't buffer or replay. A call made while a tab's WebSocket is down never reaches that tab. The session's group ID lives in a cookie and survives the reconnect, so the next call does.

Two rules cover the gap.

**Make pushed actions safe to run twice.** A tab can reconnect while the first goroutine is still running. If `OnConnect` starts a second one, both push to the new connection. An action that sets a value absorbs that. One that increments a counter or appends to a list doesn't.

**Restart work in `OnConnect`, from saved state.** The library restores fields tagged `lvt:"persist"` before `Mount` and `OnConnect` run on the new connection ([Sessions](/guides/sessions#fields-that-survive-a-reload)).

```go
type JobState struct {
    JobID   string `lvt:"persist"`
    Running bool   `lvt:"persist"`
}

func (c *JobController) OnConnect(state JobState, ctx *livetemplate.Context) (JobState, error) {
    if !state.Running {
        return state, nil
    }
    go c.watchJob(ctx.Session(), state.JobID)
    return state, nil
}
```

Both fields need the tag. Without it `Running` is false on every reconnect and the goroutine never restarts.

There is no once-only delivery. For a push that can't run twice, such as an audit entry, keep the result in your own store and read it in `Mount`.

<details class="more">
<summary>Why not check ctx.IsReconnect()</summary>

Check the saved state, as above. `ctx.IsReconnect()` is true whenever the library restored saved state for this connect. That includes the first WebSocket after an ordinary page load, because the page load saved the state it restores. With no `lvt:"persist"` field, it is always false.

`ctx.IsNewConnect()` is true only when the store held nothing, so the two together still can't tell the first WebSocket after a page load from one that came back after a dropped network. [Controller and state](/reference/controller-pattern#onconnect) has the table of when each is true.

</details>

## Next steps

- [Server push and slow work](/recipes/server-push) — `Async`, a timer and a dashboard, running.
- [Sync across tabs and users](/recipes/pubsub) — topics, for reaching other sessions.
- [Controller and state](/reference/controller-pattern) — `OnConnect`, `OnDisconnect` and when each runs.
- [Scaling](/guides/scaling) — the broadcaster, for several instances.
