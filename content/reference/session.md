---
title: "Session Reference"
---

# Session Reference

The lookup for the persistence schedule, state safety, session stores, connections and WebSocket tuning. [Sessions](/guides/sessions) explains what a session group is, how an authenticator picks it, and what `lvt:"persist"` does.

For pushing updates from server-side code, see [Server Actions Reference](/reference/server-actions).

## State Persistence Matrix

When each kind of field is saved and restored. Untagged fields are always ephemeral (zero value on load, populated by `Mount()`). If no fields have the `lvt:"persist"` tag, the SessionStore is never consulted.

| Operation | `lvt:"persist"` fields | Untagged fields |
|-----------|----------------------|-----------------|
| Mount() (new session) | Persisted | Zero value, loaded by Mount() |
| Mount() (HTTP GET) | Restored from store, then persisted | Zero value, loaded by Mount() |
| Mount() (HTTP POST) | Restored from store, then persisted | Zero value, loaded by Mount() |
| Mount() (WS reconnect) | Restored from store, then persisted | Zero value, loaded by Mount() |
| OnConnect() (WS connect) | Not persisted | Not persisted |
| HTTP POST action | Persisted on success | In-memory only, discarded after response |
| WebSocket action | Persisted on success | In-memory for connection lifetime |
| Dispatched action | Persisted on success | In-memory for connection lifetime |
| Server action | Persisted (once per group) | In-memory for connection lifetime |
| Page refresh | Restored from store | Zero value, loaded by Mount() |
| GET to a different path | Reset to zero, then persisted (overwrites the stored values) | Zero value, loaded by Mount() |

## State Safety

LiveTemplate ensures safe state management through two dimensions: **purity enforcement** (preventing dependency types in state) and **session isolation** (preventing cross-user data leakage). For the full Controller+State pattern, see the [Controller+State Pattern Reference](/reference/controller-pattern).

### State Purity

State purity is enforced through four layers. Each layer catches different classes of mistakes.

#### Layer 1: Compile-Time Type Separation

Controllers and state are separate types. Action methods receive state by value and return a modified copy:

```go
func (c *Controller) Action(state State, ctx *livetemplate.Context) (State, error)
```

The controller is a singleton holding shared dependencies (DB, Logger). State is pure data cloned per session. Because state is passed by value, mutations in the action body don't affect the original — the framework only applies the returned copy.

#### Layer 2: Runtime Dependency Detection

`AsState[T]()` validates the state type at registration time using `validatePureState[T]()`. This performs a recursive descent through:

- Direct struct fields
- Nested structs and pointer-to-struct fields
- Slice, array, and map element types

If a dependency type is found, `AsState` **panics immediately** with an actionable message:

```
livetemplate.AsState: field DB appears to be a dependency (*sql.DB) - move to controller
```

**Detected Dependency Patterns:**

| Pattern | Category |
|---------|----------|
| `*sql.DB` | Database |
| `*sql.Tx` | Database |
| `*sql.Conn` | Database |
| `*slog.Logger` | Logging |
| `*log.Logger` | Logging |
| `*http.Client` | Network |
| `*redis.Client` | Cache |
| `io.Writer` | I/O |
| `io.Reader` | I/O |

Detection is heuristic — it matches these 9 known dependency patterns by comparing the reflected type string (for example, `*sql.DB`). Struct wrappers that embed these types (e.g., `type AppDB struct{ *sql.DB }`) are still detected because validation descends into nested struct fields. Defined pointer types (e.g., `type AppDB *sql.DB`) and other third-party types (e.g., `*pgxpool.Pool`) are **not** caught by this layer. Layer 4 (the test helper) runs the same validation logic but reports failures as test errors instead of panics.

#### Layer 3: Serialization Boundary

Each new session gets a deep copy of state via JSON marshal/unmarshal. This catches non-serializable fields that pass Layer 2:

- Functions and closures
- Channels
- Unexported fields (ignored by `encoding/json`; data in these fields is not cloned or persisted)
- Circular references

If state contains functions, channels, or circular references, the JSON round-trip fails at runtime when the first session is created; unexported fields are silently omitted from the cloned and persisted state.

#### Layer 4: Test Helper

`AssertPureState[T](t)` runs the same validation as Layer 2 but fails the test instead of panicking:

```go
func TestState(t *testing.T) {
    livetemplate.AssertPureState[TodoState](t)
}
```

Add this to every state type's test file. It catches dependency leakage in CI before the code reaches production.

#### What Happens on Violation

| Violation | When Detected | Outcome |
|-----------|---------------|---------|
| Dependency type in state struct | `AsState[T]()` at handler registration | **Panic** with field name and type |
| Non-serializable field (func, chan) | First session clone at runtime | JSON marshal error |
| Dependency in test | `AssertPureState[T](t)` in test suite | Test failure with field name and type |

### Session Isolation

Session isolation ensures that user A's state is never visible to user B.

#### GroupID as Isolation Boundary

Every request, HTTP and WebSocket, goes through the `Authenticator` to compute a `groupID`, and the `groupID` is the boundary for all state access. [Sessions](/guides/sessions#choosing-an-authenticator) covers the built-in authenticators.

#### Per-Session State Cloning

Each session group gets an independent state clone via JSON serialization/deserialization. No shared pointers exist across sessions. Each WebSocket connection also gets its own template clone (`Template.Clone()`) for independent diff state, preventing one tab's updates from corrupting another tab's tree comparison.

#### SessionStore Keying

State persistence is keyed by `groupID`. No API exists to access another group's state:

- **MemorySessionStore**: Go map keyed by `groupID`
- **RedisSessionStore**: Redis hash at `livetemplate:session:{groupID}`

State is deserialized fresh on each `Get()`, preventing reference sharing across requests.

#### Broadcast Scoping

`SelfTopic()` resolves to `lvt:user:<userID>` for a signed-in user and to `lvt:session:<groupID>` otherwise, so a `ctx.Publish(ctx.SelfTopic(), ...)` reaches only that user's or that group's subscribed connections ([Sync across tabs and users](/recipes/pubsub)). The [ConnectionRegistry](#connectionregistry) filters recipients via `GetByTopicExcept(topic, sender)`; different groups receive different `SelfTopic()` strings and are never informed of each other's updates.

#### HTTP Request Isolation

In the HTTP path (non-WebSocket), each session group has a per-group `httpTemplateCacheEntry` with its own mutex. Each POST request clones state, processes the action, and persists the result back to the group's SessionStore entry. The mutex serializes concurrent requests for the same group, preventing data races.

#### Isolation Summary

| Component | Isolation Key | Cross-User Leakage |
|-----------|---------------|-------------------|
| SessionStore | `groupID` | Not possible (keyed by groupID) |
| ConnectionRegistry | `groupID` (dual-indexed) | Not possible (lookup filtered) |
| Template | Per-connection clone | Not possible (independent instances) |
| State | Per-group clone via JSON | Not possible (deep copy) |
| HTTP cache | Per-group entry + mutex | Not possible (separate entries) |
| Broadcast | `groupID` in registry | Not possible (filtered by group) |

## Session Store Interface

The session store interface manages session groups:

```go
type SessionStore interface {
    // Get retrieves the state for a session group.
    // Returns nil if the group doesn't exist.
    Get(ctx context.Context, groupID string) interface{}

    // Set stores state for a session group.
    // Creates a new group if it doesn't exist, updates if it does.
    Set(ctx context.Context, groupID string, state interface{})

    // Delete removes a session group and all its state.
    Delete(ctx context.Context, groupID string)

    // List returns all active session group IDs.
    List(ctx context.Context) []string
}
```

**`[]byte` contract for selective persistence:** when the framework persists `lvt:"persist"` fields, it always passes `[]byte` (JSON) to `Set()` and requires `Get()` to return that same `[]byte` (or `nil`) unchanged. A custom `SessionStore` that transforms the value on the round-trip — for example, JSON-unmarshalling it into a `map` — breaks persistence: persist fields silently fall back to fresh state on every request (a warning is logged, no error returned). Both built-in stores honor this automatically; see the `SessionStore` doc comment for the full contract.

### SingleStoreSetter

An optimization interface for updating a single named store within a session group without replacing the entire state. Both `MemorySessionStore` and `RedisSessionStore` implement this interface. Note: `MemorySessionStore.SetStore()` is a no-op since in-memory references are already updated in-place; the optimization primarily benefits `RedisSessionStore` where it avoids re-serializing all stores on every action:

```go
type SingleStoreSetter interface {
    SetStore(ctx context.Context, groupID string, storeName string, store interface{})
}
```

### MemorySessionStore

In-memory session store for single-instance deployments.

**Features:**
- Thread-safe for concurrent access
- Tracks last access time for each group
- Automatic cleanup of inactive groups (configurable TTL)

**Configuration:**

```go
store := livetemplate.NewMemorySessionStore(
    livetemplate.WithCleanupTTL(12*time.Hour),       // Default: 24 hours
    livetemplate.WithCleanupInterval(30*time.Minute), // Default: 1 hour
)
defer store.Close() // Stop cleanup goroutine on shutdown

tmpl := livetemplate.New("app",
    livetemplate.WithSessionStore(store),
)
```

| Option | Default | Description |
|--------|---------|-------------|
| `WithCleanupTTL(ttl)` | 24 hours | Time-to-live for inactive groups |
| `WithCleanupInterval(interval)` | 1 hour | How often cleanup runs |

### RedisSessionStore

Redis-backed session store for distributed/multi-instance deployments.

**Features:**
- Suitable for horizontal scaling
- Automatic TTL refresh on access
- Connection retry with exponential backoff
- State stored as JSON (older gob-encoded entries are still read)

**Redis Key Schema:**
- `livetemplate:session:{groupID}` -> a hash with `state` (the JSON) and `_meta` (schema version and update time)

**Configuration:**

```go
client := redis.NewClient(&redis.Options{
    Addr: "localhost:6379",
})

store := livetemplate.NewRedisSessionStore(client,
    livetemplate.WithSessionTTL(24*time.Hour),         // Default: 24 hours
    livetemplate.WithMaxRetries(5),                     // Default: 3
    livetemplate.WithRetryDelay(200*time.Millisecond), // Default: 100ms
)

tmpl := livetemplate.New("app",
    livetemplate.WithSessionStore(store),
)
```

| Option | Default | Description |
|--------|---------|-------------|
| `WithSessionTTL(ttl)` | 24 hours | TTL for sessions in Redis |
| `WithMaxRetries(n)` | 3 | Retry attempts for Redis operations |
| `WithRetryDelay(delay)` | 100ms | Base delay for exponential backoff |

**Health Checks:**

```go
// Check Redis connectivity
if err := store.Ping(); err != nil {
    log.Printf("Redis unhealthy: %v", err)
}

// With context timeout
ctx, cancel := context.WithTimeout(context.Background(), time.Second)
defer cancel()
if err := store.PingContext(ctx); err != nil {
    log.Printf("Redis unhealthy: %v", err)
}
```

## Connection Management

### Connection Type

Represents a single WebSocket connection with metadata:

```go
type Connection struct {
    Conn     *websocket.Conn // The WebSocket connection
    GroupID  string          // Session group ID (shared state boundary)
    UserID   string          // User identity ("" for anonymous)
    Template interface{}     // Per-connection template for tree diffing
    State    interface{}     // Reference to shared state from session group
    Uploads  interface{}     // Per-connection upload registry
}
```

**Key Methods:**
- `Send(messageType, data) error` - Thread-safe async send (non-blocking)
- `Close() error` - Thread-safe graceful shutdown

**Async Send Architecture:**

```
Send(msgType, data) [called from handler]
    |
[Non-blocking] Queue to sendChan (buffered channel)
    |
writePump goroutine (one per connection)
    |
Dequeue from sendChan
    |
conn.WriteMessage (protected by mutex)
    |
WebSocket
```

### ConnectionRegistry

Efficient lookup for broadcasting with dual indexing:

```go
type ConnectionRegistry struct {
    byGroup map[string][]*Connection  // groupID -> connections
    byUser  map[string][]*Connection  // userID -> connections
}
```

| Method | Description |
|--------|-------------|
| `Register(conn, bufferSize)` | Add connection and start writePump |
| `Unregister(conn)` | Remove connection, trigger graceful shutdown |
| `GetByGroup(groupID)` | All connections in a session group (multi-tab) |
| `GetByUser(userID)` | All connections for a user (multi-device) |
| `GetAll()` | All active connections |
| `Count()` | Total connection count |
| `GroupCount()` | Number of session groups |
| `UserCount()` | Number of unique users |

### ConnectionLimits

Resource protection with two-level limits:

```go
tmpl := livetemplate.New("app",
    livetemplate.WithMaxConnections(10000),      // Global limit
    livetemplate.WithMaxConnectionsPerGroup(10), // Per-group limit
)
```

| Option | Default | Description |
|--------|---------|-------------|
| `WithMaxConnections(max)` | 0 (unlimited) | Global connection limit |
| `WithMaxConnectionsPerGroup(max)` | 0 (unlimited) | Per-group limit (prevents single-user DOS) |

## WebSocket Configuration

### Buffer Size

Configure the message buffer per connection:

```go
tmpl := livetemplate.New("app",
    livetemplate.WithWebSocketBufferSize(100), // Default: 50
)
```

Or via environment variable:
```bash
export LVT_WS_BUFFER_SIZE=100
```

**Buffer Size Recommendations:**

| Traffic Level | Buffer Size | Notes |
|---------------|-------------|-------|
| Low/memory-constrained | 10-25 | Minimal memory footprint |
| Normal | 50 (default) | Good balance |
| High/burst-heavy | 100-200 | Handles traffic spikes |

> **Memory Warning:** Buffer size directly affects memory usage per connection. Each buffered message slot reserves memory even when empty. Plan for: `connections × buffer_size × avg_message_size`.

**Memory calculation:**
- Base overhead: ~980 bytes per connection
- Buffer overhead: buffer size × average message size
- Example: 50-buffer at 1KB average = ~50KB per connection
- **1,000 connections with default buffer ≈ 50MB**
- **10,000 connections with 200 buffer ≈ 2GB**

For memory-constrained environments, prefer smaller buffers (10-25) and rely on backpressure to handle slow clients.

### HTTP-Only Mode

Disable WebSocket for HTTP-only operation:

```go
tmpl := livetemplate.New("app",
    livetemplate.WithWebSocketDisabled(),
)
```

### Rate Limiting

Limit message rate per connection using a token bucket algorithm:

```go
tmpl := livetemplate.New("app",
    livetemplate.WithMessageRateLimit(10, 20), // 10 msg/sec, burst of 20
)
```

| Parameter | Description | Default |
|-----------|-------------|---------|
| `messagesPerSecond` (`float64`) | Sustained message rate | `10` |
| `burstCapacity` (`int`) | Maximum burst size above sustained rate | `20` |

Set `messagesPerSecond = 0` to disable rate limiting (not recommended for production).

## Error Handling

### Connection Errors

```go
var (
    // Returned when Send() is called on a closed connection
    ErrConnectionClosed = errors.New("connection closed")

    // Returned when buffer is full (client not consuming fast enough)
    // Connection will be closed automatically
    ErrClientTooSlow = errors.New("client too slow")
)
```

**Handling slow clients:**
- When buffer is full, connection is closed (fail-fast)
- Prevents memory buildup from slow clients
- Monitor `wsBufferFull` and `wsSlowClientCloses` metrics

## Performance Characteristics

| Metric | Value |
|--------|-------|
| Concurrent sends/sec | 165M (lock-free) |
| Queued sends/sec | 54.7M (through buffer) |
| Memory per connection | ~980 bytes base |

**Memory calculation:**
- Base overhead: ~980 bytes per connection
- Buffer overhead: buffer size x avg message size
- Example: 50-buffer at 1KB = ~50KB per connection
- 1000 connections = ~50MB total

## Limitations

- **Dependency detection is heuristic**: Only catches 9 known dependency patterns (stdlib types like `*sql.DB` plus common third-party types like `*redis.Client`). `AssertPureState[T](t)` uses the same `validatePureState` heuristics as `AsState`—it helps you catch the *same* issues earlier in CI / tests without panicking, but it does not broaden detection. Truly unknown custom wrappers or third-party types will not be flagged unless you extend the framework's pattern list or add custom validation.
- **Warning — Session isolation depends on Authenticator**: A custom `Authenticator` that returns the same `groupID` for different users would break isolation. Use the built-in authenticators or ensure `GetSessionGroup` maps distinct users to distinct groups.
- **JSON serialization overhead**: State cloning involves a JSON round-trip per session. Keep state structs small for best performance.

See [Current Limitations](/reference/limitations) for the full limitations reference.

## See Also

- [Controller+State Pattern](/reference/controller-pattern) - Full pattern reference with lifecycle methods and examples
- [Server Actions Reference](/reference/server-actions) - TriggerAction API for server-initiated updates
- [Authentication Reference](/reference/authentication) - User identification and custom authenticators
- [Current Limitations](/reference/limitations) - All known limitations and workarounds
- [Scaling Guide](/guides/scaling) - Horizontal scaling with Redis
