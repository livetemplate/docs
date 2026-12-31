---
title: "Configuration"
---

# Configuration

Every option that `livetemplate.New` and `Handle` accept, and every `LVT_` environment variable.

## Loading from the environment

`New` reads the `LVT_` variables itself, before the options you pass in code. So an option in code always wins over the environment. A variable that is not set changes nothing, and a value that `New` cannot parse makes it return an error. This needs livetemplate v0.29.0 or later.

```go
// LVT_ALLOWED_ORIGINS applies, but this WithDevMode wins over LVT_DEV_MODE.
tmpl, err := livetemplate.New("app", livetemplate.WithDevMode(false))
```

To read the values yourself, for example to log them or to install a `slog` handler, call `LoadEnvConfig`:

```go
envConfig, err := livetemplate.LoadEnvConfig()
if err != nil {
    log.Fatal(err)
}
```

## Environment variables

| Variable | Type | Default | Same as |
|---|---|---|---|
| `LVT_MAX_CONNECTIONS` | integer, 0 or more | `0`, no limit | `WithMaxConnections` |
| `LVT_MAX_CONNECTIONS_PER_GROUP` | integer, 0 or more | `0`, no limit | `WithMaxConnectionsPerGroup` |
| `LVT_WS_BUFFER_SIZE` | integer, 1 or more | `50` | `WithWebSocketBufferSize` |
| `LVT_WEBSOCKET_DISABLED` | boolean | `false` | `WithWebSocketDisabled` |
| `LVT_ALLOWED_ORIGINS` | comma-separated origins | empty | `WithAllowedOrigins` |
| `LVT_TRUST_FORWARDED_HEADERS` | boolean | `true` | `WithTrustForwardedHeaders` |
| `LVT_DEV_MODE` | boolean | `false` | `WithDevMode` |
| `LVT_PROGRESSIVE_ENHANCEMENT` | boolean | `true` | `WithProgressiveEnhancement` |
| `LVT_LOADING_DISABLED` | boolean | `false` | `WithLoadingDisabled` |
| `LVT_TEMPLATE_BASE_DIR` | path | empty | `WithTemplateBaseDir` |
| `LVT_MAX_TEMPLATE_DEPTH` | integer, 1 or more | `128` | `WithMaxTemplateDepth` |
| `LVT_SHUTDOWN_TIMEOUT` | Go duration, such as `30s` or `1m30s`. `0` means no limit | `0`, no limit | `WithShutdownTimeout` |
| `LVT_LOG_LEVEL` | `debug`, `info`, `warn` or `error`, in any case | `info` | None. See [the log level](#the-log-level). |
| `LVT_METRICS_ENABLED` | boolean | `true` | `WithMetricsDisabled`, when `false` |
| `LVT_INSPECT` | `log` or `json` | none | None. Writes a [record of each update](/guides/read-an-update) to stderr. Do not use it in an app with real users. |

A boolean is `true`, `1`, `yes` or `on`, or `false`, `0`, `no` or `off`, in any case. An unset or empty variable keeps its default. `LoadEnvConfig` returns an error for any value it cannot parse.

`LVT_ALLOWED_ORIGINS` trims the spaces around each comma.

### The log level

`New` does nothing with `LVT_LOG_LEVEL`, because the app installs the `slog` handler, not the library. Pass `envConfig.SlogLevel()` to the handler you install:

```go
slog.SetDefault(slog.New(slog.NewJSONHandler(os.Stdout, &slog.HandlerOptions{
    Level: envConfig.SlogLevel(),
})))
```

[Observability](/guides/observability#logs) lists what each level adds.

`envConfig.Validate()` checks the same ranges again. Call it if your code changes the fields after loading.

### Example

```bash
export LVT_ALLOWED_ORIGINS="https://example.com,https://app.example.com"
export LVT_MAX_CONNECTIONS=10000
export LVT_MAX_CONNECTIONS_PER_GROUP=100
export LVT_WS_BUFFER_SIZE=100
```

## Template options

| Option | Default | Effect |
|---|---|---|
| `WithParseFiles(files...)` | Auto-discovery | Parses these files and skips discovery |
| `WithParseFS(fsys, patterns...)` | Auto-discovery | Parses the files in an `fs.FS`, such as an `embed.FS`, that match the patterns. An app cannot use it together with `WithParseFiles`. |
| `WithParseText(text)` | None | Takes the template as a string and reads no page files. It does not go with `WithParseFiles` or `WithParseFS`. |
| `WithFuncs(funcs)` | None | Adds functions of your own to the templates. A function with the name of a built-in one replaces it. |
| `WithTemplateBaseDir(dir)` | Found from the calling source file | Where discovery starts. Set it when a container runs the binary away from its source. |
| `WithIgnoreTemplateDirs(dirs...)` | None | Directories that discovery skips |
| `WithComponentTemplates(sets...)` | None | Registers component template sets |
| `WithMaxTemplateDepth(n)` | `128` | How deep `{{template}}` calls may nest before the page load or the update stops with an error. See [recursion depth](/reference/template-support-matrix#recursion-depth). |
| `WithLoadingDisabled()` | Indicator on | Turns off the loading indicator shown while the page starts |
| `WithProgressiveEnhancement(enabled)` | `true` | Whether a form `POST` from a browser with no JavaScript gets a redirect and a full page. See [Transports and no JavaScript](/recipes/progressive-enhancement/). |
| `WithActionAttributes(names...)` | None | Declares [custom attributes](/guides/custom-attributes) whose value is an action name |
| `WithDevMode(enabled)` | `false` | Lets every origin through the [origin check](/reference/authentication#cross-site-requests) and sets `{{.lvt.DevMode}}`. Never use it in production. |

## Session options

| Option | Default | Effect |
|---|---|---|
| `WithAuthenticator(auth)` | `AnonymousAuthenticator` | Picks the user ID and the group ID for each request. See [Authentication](/reference/authentication). |
| `WithCookieMaxAge(d)` | 365 days | Lifetime of the `livetemplate-id` cookie |
| `WithSessionStore(store)` | `MemorySessionStore` | Where `lvt:"persist"` fields and the records of [Direct uploads](/reference/uploads#direct-browser-uploads-straight-to-cloud-storage) live. See [Session](/reference/session). |
| `WithEphemeralSweepTTL(d)` | 30 minutes | An option for `Handle`, not `New`. How long an idle group's cached HTTP template lives when the state has no `lvt:"persist"` fields. |

## Origin options

| Option | Default | Effect |
|---|---|---|
| `WithAllowedOrigins(origins)` | Same origin only | The `Origin` values that may open a WebSocket or post an action |
| `WithTrustForwardedHeaders(trust)` | `true` | Whether the same-origin comparison reads the scheme from `X-Forwarded-Proto` and `Forwarded`. [`SignIn`](/reference/authentication#signing-in-and-out) reads the same setting for `Secure`. Set `false` when no proxy sits in front. |
| `WithPermissiveOriginCheck()` | Off | Lets every origin through, with none of dev mode's other effects |

[Cross-site requests](/reference/authentication#cross-site-requests) lists the order the rules apply in.

## WebSocket options

| Option | Default | Effect |
|---|---|---|
| `WithWebSocketDisabled()` | WebSocket on | Every action goes over HTTP |
| `WithMaxConnections(n)` | `0`, no limit | Open WebSocket connections on the handler |
| `WithMaxConnectionsPerGroup(n)` | `0`, no limit | Open connections in one session group |
| `WithMessageRateLimit(perSecond, burst)` | `10`, `20` | Messages a connection may send per second, and how many it may send at once. `0` per second turns the limit off. |
| `WithWebSocketBufferSize(n)` | `50` | Outgoing messages the server queues per connection. A value below 1 logs a warning and keeps `50`. |
| `WithDispatchBufferSize(n)` | `16` | Pubsub deliveries the server queues per connection |
| `WithWebSocketCompression()` | Off | Turns on permessage-deflate. It works only with the default Gorilla upgrader. |
| `WithUpgrader(upgrader)` | `NewGorillaUpgrader()` | Replaces the WebSocket upgrader |
| `WithShutdownTimeout(d)` | No limit | The longest a handler waits in `Shutdown` before it force-closes its connections. An earlier deadline on the context you pass wins. |
| `WithMetricsDisabled()` | Metrics on | Records nothing, and `handler.MetricsHandler()` answers `404` |

[Connection limits](/reference/session#connection-limits) lists what a client sees at each limit.

### Choosing a buffer size

When a connection's queue is full, the server closes that connection. So the buffer decides how far a slow client can fall behind.

| Traffic | Buffer size | Memory per connection at 1 KB a message |
|---|---|---|
| Low, or little memory | 10 to 25 | 10 to 25 KB |
| Normal | 50 | 50 KB |
| Bursts | 100 to 1000 | 100 KB to 1 MB |

The memory figure is the worst case, a full queue.

<details class="more">
<summary>Options for the Gorilla upgrader</summary>

Pass these to `livetemplate.NewGorillaUpgrader`, then pass the upgrader to `WithUpgrader`.

| Option | Default | Effect |
|---|---|---|
| `WithGorillaReadBufferSize(bytes)` | `1024` | Read buffer per connection |
| `WithGorillaWriteBufferSize(bytes)` | `1024` | Write buffer per connection |
| `WithGorillaWriteBufferPool(pool)` | A `sync.Pool` per upgrader | Pool for write buffers. `nil` gives each connection its own buffer. |
| `WithGorillaCompression()` | Off | Turns on permessage-deflate |
| `WithGorillaCheckOrigin(fn)` | The library's origin check | Replaces the origin check for the WebSocket and for HTTP actions |

</details>

## Pubsub and upload options

| Option | Default | Effect |
|---|---|---|
| `WithTopicACL(fn)` | Named topics denied | Decides who may subscribe to a named topic. See [Sync across tabs and users](/recipes/pubsub#allowing-a-named-topic). |
| `WithOpenTopics()` | Named topics denied | Lets anyone subscribe to any topic. `New` returns an error if you also set `WithTopicACL`. |
| `WithPubSubBroadcaster(b)` | In-process | Carries pubsub messages between instances. See [Scaling](/guides/scaling). |
| `WithUpload(name, config)` | None | Accepts files on an upload field. See [Uploads](/reference/uploads). |

## Next steps

- [Authentication reference](/reference/authentication): the origin check, the session cookie and authenticators.
- [Session reference](/reference/session): store options and connection limits.
- [Scaling](/guides/scaling): Redis and several instances.
