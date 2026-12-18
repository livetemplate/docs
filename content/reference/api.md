---
title: "Server API (Go)"
description: "Every exported type, function and method an app calls in the livetemplate Go package, with its signature and one line on what it does."
---

# Server API (Go)

The signatures of the Go package `github.com/livetemplate/livetemplate`, with one line on each. The explanation of each group lives on the page linked under it.

## Template

```go
func New(name string, opts ...Option) (*Template, error)
func Must(t *Template, err error) *Template

func (t *Template) Parse(text string) (*Template, error)
func (t *Template) ParseFiles(filenames ...string) (*Template, error)
func (t *Template) ParseFS(fsys fs.FS, patterns ...string) (*Template, error)
func (t *Template) ParseGlob(pattern string) (*Template, error)
func (t *Template) Funcs(funcMap template.FuncMap) *Template
func (t *Template) Handle(controller interface{}, state State, opts ...HandleOption) LiveHandler
```

| Function | What it does |
|---|---|
| `New` | Creates a template and finds the template files in the caller's directory. |
| `Must` | Wraps `New` and panics on an error, like `html/template.Must`. |
| `Parse` | Parses a template string. `{{define}}`, `{{block}}` and `{{template}}` work. |
| `ParseFiles` | Parses files. The first is the main template; the rest supply definitions. |
| `ParseFS` | Same as `ParseFiles`, reading from an `fs.FS` such as an `embed.FS`. The first match is the main template. |
| `ParseGlob` | Parses every file that matches the pattern. |
| `Funcs` | Adds template functions. Call it before any `Parse`. |
| `Handle` | Returns the [`LiveHandler`](#livehandler) for a controller and its starting state. |

`Handle` takes one option, `WithEphemeralSweepTTL(ttl time.Duration)`: how long an idle HTTP cache entry lives when the state has no `lvt:"persist"` field. The default is 30 minutes.

### Options for `New`

[Configuration](/reference/configuration) has the default of each option and the environment variable that sets it. `New` reads those variables itself, before the options in code. `LoadEnvConfig() (*EnvConfig, error)` reads them for your own use.

| Option | Sets |
|---|---|
| `WithDevMode(enabled bool)` | Development mode: any WebSocket origin, verbose logs, `{{.lvt.DevMode}}` |
| `WithParseFiles(files ...string)` | The template files, skipping discovery |
| `WithParseFS(fsys fs.FS, patterns ...string)` | Templates from an `fs.FS`. Wins over `WithParseFiles` |
| `WithTemplateBaseDir(dir string)` | Where discovery starts |
| `WithIgnoreTemplateDirs(dirs ...string)` | Directories discovery skips |
| `WithMaxTemplateDepth(depth int)` | How deep `{{template}}` calls may nest |
| `WithComponentTemplates(sets ...*TemplateSet)` | Component template sets |
| `WithActionAttributes(names ...string)` | Custom attributes whose value is an action name, so the `Publish` name warning covers them |
| `WithSessionStore(store SessionStore)` | The [session store](/reference/session) |
| `WithAuthenticator(auth Authenticator)` | The [authenticator](/reference/authentication) |
| `WithCookieMaxAge(maxAge time.Duration)` | Session cookie lifetime |
| `WithAllowedOrigins(origins []string)` | WebSocket origins to accept |
| `WithPermissiveOriginCheck()` | No origin check, without the rest of dev mode |
| `WithTrustForwardedHeaders(trust bool)` | Whether the origin check reads `X-Forwarded-Proto` |
| `WithMaxConnections(max int64)` | Total WebSocket connections |
| `WithMaxConnectionsPerGroup(max int64)` | Connections per session group |
| `WithMessageRateLimit(messagesPerSecond float64, burstCapacity int)` | Messages per connection |
| `WithWebSocketDisabled()` | HTTP only |
| `WithWebSocketBufferSize(size int)` | Send buffer per connection |
| `WithWebSocketCompression()` | Per-message compression |
| `WithDispatchBufferSize(size int)` | Queue of pushed actions per connection |
| `WithUpgrader(upgrader WSUpgrader)` | A custom WebSocket upgrader |
| `WithLoadingDisabled()` | No loading indicator |
| `WithProgressiveEnhancement(enabled bool)` | Form posts without JavaScript |
| `WithUpload(name string, config UploadConfig)` | An [upload field](/reference/uploads) |
| `WithUploadResolver(resolver UploadResolver)` | Upload limits that change while the app runs ([Uploads](/reference/uploads#withuploadresolver)) |
| `WithTopicACL(fn TopicACLFunc)` | Who may subscribe to a named [topic](#topics) |
| `WithOpenTopics()` | Any connection may subscribe to any topic |
| `WithPubSubBroadcaster(broadcaster pubsub.Broadcaster)` | Delivery across [several instances](/guides/scaling) |

## Controller and state

[Controller and state](/reference/controller-pattern) explains the split.

```go
type State interface {
    encoding.BinaryMarshaler
    encoding.BinaryUnmarshaler
    Inner() any
}

func AsState[T any](s *T) State
func AssertPureState[T any](t *testing.T)
```

| Name | What it does |
|---|---|
| `AsState` | Wraps a struct pointer as a `State`, stored as JSON. Panics if the struct holds a dependency such as `*sql.DB`. |
| `AssertPureState` | Fails the test if the state type holds a dependency. |
| `lvt:"persist"` | Struct tag. The session store saves the field, so it survives a refresh. |
| `lvt:"persist,sync"` | The same, and the field [follows the session's other open tabs](/guides/sessions#fields-that-follow-the-other-tabs). |

### Lifecycle methods

A controller may define any of these. `S` is the state type.

```go
func (c *Controller) Mount(state S, ctx *livetemplate.Context) (S, error)
func (c *Controller) OnConnect(state S, ctx *livetemplate.Context) (S, error)
func (c *Controller) OnDisconnect()
```

| Method | Runs |
|---|---|
| `Mount` | On every HTTP request and every WebSocket connect, reconnects included. `ctx.Action()` is `""` here. |
| `OnConnect` | On every WebSocket connect, after `Mount`. |
| `OnDisconnect` | When a WebSocket closes. |

### Action methods

```go
func (c *Controller) AddItem(state S, ctx *livetemplate.Context) (S, error)
```

`<button name="addItem">` runs `AddItem`. [Standard HTML reactivity](/guides/standard-html-reactivity) has the naming rules.

## Context

Every lifecycle and action method gets a `*Context`. It embeds `context.Context`.

### Action and identity

| Method | Returns |
|---|---|
| `Action() string` | The action name. |
| `Submitter() string` | The `name` of the submit button the user clicked, or `""`. |
| `UserID() string` | The signed-in user's ID, or `""`. |
| `GroupID() string` | The session group. |
| `Session() Session` | The [`Session`](#session) for pushing actions from the server. |
| `IsHTTP() bool` | Whether this call serves an HTTP request, not a WebSocket message. |
| `IsInitialMount() bool` | In `Mount`: an HTTP GET, so a page load or refresh. |
| `IsNewConnect() bool` | In `Mount` or `OnConnect`: a WebSocket connect that found no saved state. |
| `IsReconnect() bool` | In `Mount` or `OnConnect`: a WebSocket connect that restored saved state. The first connect after a page load counts, because the GET saved it. |

### Data extraction

| Method | Returns |
|---|---|
| `GetString(key string) string` | A field as a string. |
| `GetInt(key string) int` | A field as an integer. |
| `GetFloat(key string) float64` | A field as a float. |
| `GetBool(key string) bool` | A field as a bool. Use it for checkboxes. |
| `Has(key string) bool` | Whether the action sent the key. |
| `Get(key string) interface{}` | The raw value. |
| `Bind(v interface{}) error` | Copies the fields into a struct, converting each value to its field's type: `9.50` fills a `float64`, and `90210` fills a `string` as typed. An empty number or boolean input leaves the field at zero. |
| `BindAndValidate(v interface{}, validate *validator.Validate) error` | `Bind`, then the struct's `validate` tags. |
| `ValidateForm() error` | Checks the fields against the form's HTML attributes (`required`, `pattern`, `min`). Returns a `MultiError` or `nil`. |

A checkbox arrives as a bool over the WebSocket and as the string `"on"` or its `value` in a plain form post. An unchecked box sends nothing. `GetBool` reads all three, so one handler works with and without JavaScript. `GetString` doesn't.

### Cookies and redirects

These return `ErrNoHTTPContext` in a WebSocket action. [Authentication](/reference/authentication) shows them in a login flow.

| Method | What it does |
|---|---|
| `SetCookie(cookie *http.Cookie) error` | Sets a cookie. |
| `GetCookie(name string) (*http.Cookie, error)` | Reads a cookie. |
| `DeleteCookie(name string) error` | Deletes a cookie. |
| `Redirect(url string, code int) error` | Sends a redirect. |

`Redirect` takes a 3xx code and a target on the same origin: a path (`/dashboard`), a relative reference (`settings`, `./settings`, `../list`) or `""`, which reloads the current URL. It refuses a target with a scheme or a host, and `//host`, with `ErrInvalidRedirectURL`.

### Flash messages

```go
func (c *Context) SetFlash(key, message string, opts ...FlashOption)
func (c *Context) ClearFlash(key string)
func (c *Context) ClearAllFlash()
func FlashExpiry(d time.Duration) FlashOption
```

A flash stays until `ClearFlash`, `ClearAllFlash` or its `FlashExpiry` removes it. [Flash message lifecycle](/reference/error-handling#flash-message-lifecycle) covers how it behaves over HTTP and across tabs.

### Uploads

| Method | Returns |
|---|---|
| `HasUploads(name string) bool` | Whether the field has uploads. |
| `GetCompletedUploads(name string) []*UploadEntry` | The finished uploads for the field. |

```go
type UploadConfig struct {
    Accept      []string   // MIME types or extensions
    MaxEntries  int        // files per field, 0 for no limit
    MaxFileSize int64      // bytes per file, 0 for no limit
    AutoUpload  bool       // start when the user picks a file
    ChunkSize   int        // bytes per WebSocket chunk; 256 KB if zero
    Mode        UploadMode // UploadModeVolume (default), Direct, Proxied or Preview
    External    Presigner  // required for UploadModeDirect
    Dir         string     // where UploadModeVolume keeps files; a temp dir if empty
}
```

[Uploads](/reference/uploads) lists `UploadEntry`, `Presigner` and what each mode does.

<details class="more">
<summary>Building a Context in a test</summary>

```go
func NewContext(ctx context.Context, action string, data map[string]interface{}) *Context
```

Each of these returns a copy with one value set: `WithUserID(userID string)`, `WithSession(session Session)`, `WithHTTP(w http.ResponseWriter, r *http.Request)`, `WithAction(action string)`, `WithData(data map[string]interface{})`, `WithUploads(uploads UploadAccessor)`, `WithFlashSetter(setter FlashSetter)`, `WithFormSchema(schema *FormSchema)`, `WithConnectKind(kind ConnectKind)`.

</details>

## Topics

[Sync across tabs and users](/recipes/pubsub) teaches these calls. The rules below are the full list.

```go
func (c *Context) SelfTopic() string
func (c *Context) Subscribe(topic string) error
func (c *Context) Unsubscribe(topic string)
func (c *Context) Publish(topic, action string, data map[string]interface{}) error

func UserTopic(userID string) string
type TopicACLFunc func(topic string, userID string, r *http.Request) (allowed bool, err error)
```

| Call | What it does |
|---|---|
| `SelfTopic` | Returns `lvt:user:<userID>` for a signed-in user and `lvt:session:<groupID>` for an anonymous one. |
| `Subscribe` | Adds the calling connection to a topic. |
| `Unsubscribe` | Removes it. Runs no ACL. |
| `Publish` | Runs `action` on every other connection subscribed to `topic`, once the current action returns without an error. |
| `UserTopic` | Returns `lvt:user:<userID>`, for publishing to one user from server code. |

### Topic names

| Kind | Form | `Subscribe` accepts it when |
|---|---|---|
| Reserved | Starts with `lvt:` | It equals the caller's own `SelfTopic()`. No ACL runs. |
| Named | Segments of `[a-zA-Z0-9_-]+` joined by `/`, such as `room/42` | `WithTopicACL` returns `true`, or `WithOpenTopics` is set. The default refuses. |
| Wildcard | A named topic with `*` as a whole segment, such as `room/*` or `*/alice` | The same. The ACL gets the literal `room/*`. |

- A `*` matches exactly one segment. `room/*` matches `room/42` and not `room/42/log`.
- `Publish` needs a concrete topic and returns an error for a wildcard.
- `Publish` runs no ACL, and it accepts any `lvt:` topic.
- An empty topic, an empty segment or an empty action name returns an error.
- One action may queue 100 publishes (`MaxPublishesPerAction`). The next one returns an error and the library logs it.
- An action that a `Publish` or `TriggerAction` started can't publish again. The library drops that call and logs it.
- The same kind of action can't subscribe to a named topic either, because the ACL has no request to check. `Subscribe` returns a `TopicForbiddenError` whose `Cause` is `ErrNoRequestContext`.

### A refused `Subscribe`

`Subscribe` returns a `*TopicForbiddenError` when the ACL refuses. `errors.Is(err, ErrTopicForbidden)` matches it.

```go
type TopicForbiddenError struct {
    Topic string
    Cause error
}
```

What happens next depends on where `Mount` returned that error.

| Where `Mount` ran | Result |
|---|---|
| HTTP GET | An HTTP 500. Skip the `Subscribe` when `ctx.IsInitialMount()` is true to avoid it. |
| WebSocket connect | The connection stays open and the page renders. The client gets `{"type":"error","code":"topic_forbidden","topic":"room/42"}` and the server logs a warning. |

The client turns that message into an `lvt:error` event on the `[data-lvt-id]` wrapper, with `detail: {code, topic}`. Because the event doesn't bubble, listen on the wrapper, or on `document` in the capture phase:

```js
document.addEventListener("lvt:error", (event) => {
  if (event.detail.code === "topic_forbidden") {
    // event.detail.topic names the refused topic
  }
}, true);
```

A `Mount` that drops the error sends nothing to the browser.

Forms fire an event with the same name. That one targets the `<form>` and its `detail` holds the response metadata, so check `event.target` before reading `detail`.

## Session

```go
type Session interface {
    TriggerAction(action string, data map[string]interface{}) error
}
```

`ctx.Session()` returns it. `TriggerAction` runs an action on every connection in the session group and renders each one. The handle is safe to keep and call from a goroutine. With no broadcaster set, it returns `ErrSessionDisconnected` once the group has no connections.

A group is one browser by default. An `Authenticator` that returns the same group for every device of a user widens it. [Server actions](/reference/server-actions) has the full contract.

## Async

```go
func Async[S any, R any](
    ctx *Context,
    work  func(context.Context) (R, error),
    apply func(s S, result R, err error) (S, error),
)
```

`Async` runs `work` in a goroutine, then runs `apply` on the result and renders again. [Server push and slow work](/recipes/server-push#slow-work-from-a-click) shows it on a button.

- `work` gets a context that ends when the connection closes. It must not touch the state.
- `apply` gets the state as it stands when `work` finishes, not a copy from when it started.
- If the connection closes first, `apply` never runs.
- Only the connection that called `Async` gets the second render. To reach the whole group, keep `ctx.Session()` in a variable and call `TriggerAction` inside `apply`.
- `apply` has no `*Context`, so the second render can't set a flash, write a cookie or redirect.
- `Async` works in an action that arrived over the WebSocket. In `Mount`, `OnConnect`, an HTTP POST, an upload handler, or an action started by `Publish` or `TriggerAction`, the library logs a warning and drops the work.

`{{.lvt.Pending}}` is `true` on the render that called `Async` and `false` on every other render. A render from another action while `work` is running sees `false`. Use a `Loading bool` field in the state when the indicator has to survive that.

## Stream

```go
func Stream[S, E any](ctx *Context, key string,
    subscribe func(context.Context) (<-chan E, error),
    apply func(S, E) (S, error))
```

`Stream` feeds the events of a channel into one connection until the connection or the channel closes. [Server actions](/reference/server-actions#streams) has the full contract.

## LiveHandler

```go
type LiveHandler interface {
    http.Handler
    Shutdown(ctx context.Context) error
    MetricsHandler() http.Handler
    Publish(topic, action string, data map[string]interface{}) error
    Close(topic, reason string) error
    Remount(topic string) error
    Func() http.HandlerFunc
}
```

| Method | What it does |
|---|---|
| `ServeHTTP` | Serves the GET render, form posts and the WebSocket upgrade. |
| `Shutdown` | Stops accepting connections, closes the open ones and waits until the context ends. |
| `MetricsHandler` | Returns the Prometheus endpoint. [Observability](/guides/observability) lists the metrics. |
| `Publish` | Publishes to a [topic](#topics) from outside an action: a cron job, a webhook. |
| `Close` | Ends every connection on the topic with close code 4000 and `reason`, for example after a password change. For `UserTopic(id)` it ends every page signed in as that user, subscribed or not. |
| `Remount` | Runs `Mount` again on every connection on the topic and sends each its diff, after data changed outside livetemplate ([Sync across tabs and users](/recipes/pubsub#reload-pages-after-an-outside-change)). |
| `Func` | Returns `ServeHTTP` as an `http.HandlerFunc`. |

`handler.Publish` follows the topic name rules above, with four differences. It sends at once. Every subscriber gets it. It has no cap of 100. And it skips the warning that `ctx.Publish` logs when the action name matches one a button already runs.

```go
http.Handle("/counter", handler)
mux.HandleFunc("GET /counter", handler.Func())
mux.HandleFunc("POST /counter", handler.Func())
```

Mounting under `http.StripPrefix` works. The handler reads the path as rewritten.

<details class="more">
<summary>Middleware that wraps the response writer</summary>

A WebSocket upgrade needs the `http.ResponseWriter` to implement `http.Hijacker`. Middleware that wraps the writer for logging, gzip or status capture hides `Hijack` unless it forwards the method:

```go
// Breaks the upgrade: embedding promotes Write, Header and WriteHeader, not Hijack.
type wrapped struct{ http.ResponseWriter }
```

GET and POST keep working and only the upgrade fails with a 500, so it's easy to miss. The failed upgrade logs a `hint` that names middleware whenever the writer can't hijack. Either forward `Hijack`, or leave the writer unwrapped when `livetemplate.WSIsUpgrade(r)` is true.

The hint describes the writer. The `error` beside it may name something earlier, such as a refused `Origin`.

</details>

## Validate

```go
func Validate(templateText string, opts ...ValidateOption) ([]Diagnostic, error)
func WithValidateComponents(sets ...*TemplateSet) ValidateOption

type Diagnostic struct {
    Line     int      // 1-based; 0 if the parser gave none
    Severity Severity // SeverityError or SeverityWarning
    Message  string
}
```

`Validate` parses a template the way the server does and returns what's wrong with it. A template that fails to parse renders nothing when served and returns no error there, so call `Validate` first to reject it.

```go
diags, err := livetemplate.Validate(text, livetemplate.WithValidateComponents(uiKit))
if err != nil {
    return err // Validate itself couldn't run
}
for _, d := range diags {
    fmt.Printf("%s:%d: %s: %s\n", path, d.Line, d.Severity, d.Message)
}
```

- It checks syntax: unclosed or malformed `{{range}}`, `{{if}}` and `{{with}}`, unknown functions, and `{{template}}` calls that resolve to nothing.
- It doesn't run the template, so it can't find a problem that depends on the data.
- A bad template comes back as a `Diagnostic`. The `error` is for a component set that won't parse, or an internal fault.
- The slice holds zero or one entry, because the parser stops at the first problem.
- Every diagnostic is a `SeverityError`. Nothing returns `SeverityWarning`.
- Pass `WithValidateComponents` the same sets as `WithComponentTemplates`. Without them, `{{template "ns:name" .}}` comes back as unresolved.
- Each call parses the component sets again. That's fine before serving and slow on every keystroke.
- The server strips HTML comments before parsing, and so does `Validate`. A line number below a multi-line comment can be off by the comment's height.

## Authenticators and session stores

```go
type Authenticator interface {
    Identify(r *http.Request) (userID string, err error)
    GetSessionGroup(r *http.Request, userID string) (groupID string, err error)
}

func NewBasicAuthenticator(validateFunc func(username, password string) (bool, error)) *BasicAuthenticator
func NewCookieAuthenticator(cookieName string, lookup func(ctx context.Context, token string) (string, error), opts ...CookieAuthOption) *CookieAuthenticator
func WithAuthCookieMaxAge(d time.Duration) CookieAuthOption

func (a *CookieAuthenticator) SignIn(ctx *Context, token string) error
func (a *CookieAuthenticator) SignOut(ctx *Context) error
```

`AnonymousAuthenticator` is the default: one group per browser, kept in a cookie. `CookieAuthenticator` reads a token cookie, and its `SignIn` and `SignOut` set and remove that cookie. [Authentication](/reference/authentication) covers each one and how to write your own.

```go
type SessionStore interface {
    Get(ctx context.Context, groupID string) interface{}
    Set(ctx context.Context, groupID string, state interface{}) error
    Delete(ctx context.Context, groupID string)
    List(ctx context.Context) []string
}

func NewMemorySessionStore(opts ...SessionStoreOption) *MemorySessionStore
func NewRedisSessionStore(client redis.UniversalClient, opts ...RedisSessionStoreOption) *RedisSessionStore
```

The memory store takes `WithCleanupTTL(ttl)` and `WithCleanupInterval(interval)`. The Redis store takes `WithSessionTTL(ttl)`, `WithMaxRetries(n)` and `WithRetryDelay(delay)`. [Session](/reference/session) has the defaults and what each store saves.

## Health checks

```go
type HealthChecker interface {
    Check(ctx context.Context) error
}

func NewHealthHandler(timeout time.Duration) *HealthHandler
func (h *HealthHandler) RegisterChecker(name string, checker HealthChecker)
func (h *HealthHandler) Live(w http.ResponseWriter, r *http.Request)
func (h *HealthHandler) Ready(w http.ResponseWriter, r *http.Request)

func NewSessionStoreHealthChecker(store SessionStore) *SessionStoreHealthChecker
func NewRedisHealthChecker(store *RedisSessionStore) *RedisHealthChecker
```

`Live` answers 200 while the process runs. `Ready` answers 200 when every checker passes and 503 when one fails. A `timeout` of 0 means 5 seconds. Mount them at `/health/live` and `/health/ready`.

## Error types

[Validation and errors](/reference/error-handling) shows how an action returns these and how a template displays them.

```go
type FieldError struct {
    Field   string
    Message string
}

type MultiError []FieldError

func NewFieldError(field string, err error) FieldError
func ValidationToMultiError(err error) MultiError
```

| Name | What it is |
|---|---|
| `FieldError` | One message for one field. |
| `MultiError` | Several field errors. Return it from an action. |
| `ValidationToMultiError` | Converts `go-playground/validator` errors to a `MultiError`. |
| `ErrNoHTTPContext` | A cookie or redirect call in a WebSocket action. |
| `ErrEmptyAuthToken` | `SignIn` with an empty token. |
| `ErrInvalidRedirectCode` | A `Redirect` code outside 3xx. |
| `ErrInvalidRedirectURL` | A `Redirect` target with a scheme or a host. |
| `ErrMethodNotFound` | No controller method matches the action name. |
| `ErrTopicForbidden` | The ACL refused a `Subscribe`. |
| `ErrNoRequestContext` | The `Cause` when an action started by `Publish` or `TriggerAction` subscribes to a named topic. The ACL needs a request and there is none. |
| `ErrAuthUnavailable` | What a `CookieAuthenticator` lookup returns when it cannot check the token. The request fails with 401. |
| `ErrSessionDisconnected` | `TriggerAction` found no connection in the group, and no broadcaster is set. |
| `ErrUploadTooLarge` | A streamed upload went past `MaxFileSize`. |

## Next steps

- [Client attributes](/reference/client-attributes): every `lvt-*` attribute a template can use.
- [Configuration](/reference/configuration): the default of each option and its environment variable.
- [Controller and state](/reference/controller-pattern): what belongs in each, and when `Mount` runs.
