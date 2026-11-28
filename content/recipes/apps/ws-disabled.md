---
title: "HTTP Only"
description: "A runnable app showing LiveTemplate's HTTP fetch transport when WebSocket upgrades are disabled."
source_repo: "https://github.com/livetemplate/docs"
source_path: "content/recipes/apps/ws-disabled.md"
---

# HTTP Only

Run the todo app with the WebSocket turned off. The client still updates the page in place, one HTTP request per action.

```embed-lvt path="/apps/progressive-enhancement/no-ws/" upstream="http://localhost:9091" height="420px"
```

```go
livetemplate.WithWebSocketDisabled()
```

That option is the only difference from the [Progressive Enhancement](/recipes/apps/progressive-enhancement) app. The forms and the controller are the same.

Use it behind a proxy, a firewall or a host that blocks WebSocket upgrades. It also spares you a WebSocket-aware load balancer.

<details class="more">
<summary>How the client picks HTTP</summary>

Every response from the handler carries `X-LiveTemplate-WebSocket: disabled`. On load, the client sends a `HEAD` request and reads that header. On `disabled`, it fetches the initial state and sends each action with `fetch()`. A missing header or a failed probe means it tries the WebSocket. An upgrade request gets a `400`.

</details>

Because a request ends with its response, nothing reaches the page between actions, so sync across tabs and users doesn't work.

## Next steps

- [Transports & Progressive Enhancement](/recipes/progressive-enhancement/) — all three modes side by side, and what each can't do.
- [Pubsub](/recipes/pubsub) — the sync this mode gives up.

## Appendix

### Running it

From the repository root:

```bash
go run ./examples/progressive-enhancement/cmd --dev
```

Open http://localhost:8080/no-ws/. The WebSocket version is at `/`.

### Files

- `examples/progressive-enhancement/cmd/main.go` — mounts the handler at `/` and `/no-ws/`
- `examples/progressive-enhancement/handler.go` — builds the handler from the options it's given
- `examples/progressive-enhancement/progressive_enhancement_test.go` — browser and HTTP e2e tests
