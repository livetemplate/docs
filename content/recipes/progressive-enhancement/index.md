---
title: "Transports and no JavaScript"
description: "One controller and one template that work over WebSocket, over HTTP, and with no JavaScript, with one option between the first two."
source_repo: https://github.com/livetemplate/docs
source_path: content/recipes/progressive-enhancement/index.md
---

# Transports and no JavaScript

Run one todo app three ways: over a WebSocket, over HTTP, and with no JavaScript. The controller and the template stay the same in all three.

## Three transports, one controller

```mermaid
%%{init: {"theme": "base", "themeVariables": {"primaryColor": "#FBFAF8", "primaryBorderColor": "#DCD8D0", "primaryTextColor": "#1B1A17", "lineColor": "#6B6862", "fontFamily": "IBM Plex Sans, sans-serif", "fontSize": "15px"}}}%%
flowchart TD
    ws["WebSocket message"] e1@--> m["Add on the controller"]
    http["HTTP fetch"] e2@--> m
    post["Form POST, no JavaScript"] e3@--> m
    m e4@--> patch["Patch in place"]
    m e5@--> reload["303, then a fresh page"]
    e1@{ animate: true }
    e2@{ animate: true }
    e3@{ animate: true }
    e4@{ animate: true }
    e5@{ animate: true }
    classDef browser fill:#E3EAF2,stroke:#2F5D8A,stroke-width:2px,color:#1B1A17
    classDef server fill:#FBF1DC,stroke:#A8741A,stroke-width:2px,color:#1B1A17
    classDef result fill:#E4F0E6,stroke:#3B7A4A,stroke-width:2px,color:#1B1A17
    class ws,http,post browser
    class m server
    class patch,reload result
```

| Mode | Setup | What the browser gets |
|---|---|---|
| WebSocket | The default | Patches over the WebSocket |
| HTTP | `WithWebSocketDisabled()` | The same patches, one request per action |
| No JavaScript | Nothing; the browser posts the form | A `303 See Other` and a fresh page |

Each form and its button carry the same action name in every mode, so [the button's name picks the method](/guides/standard-html-reactivity) whichever way the request arrives.

## Over WebSocket

```embed-lvt path="/apps/progressive-enhancement/" upstream="http://localhost:9091" height="420px"
```

Add, toggle and delete a todo. The page updates in place and never reloads.

```go include="/examples/progressive-enhancement/handler.go" lines="76-90"
```

## Over HTTP

```go
livetemplate.WithWebSocketDisabled()
```

```embed-lvt path="/apps/progressive-enhancement/no-ws/" upstream="http://localhost:9091" height="420px"
```

With this option the server refuses the WebSocket upgrade with a `400`. The client sends each action with `fetch()` and applies the same patches, so the page still updates without a reload.

Use it behind a proxy, a firewall or a host that blocks WebSocket upgrades. It also spares you a WebSocket-aware load balancer.

<details class="more">
<summary>How the client picks HTTP</summary>

Every response from the handler carries `X-LiveTemplate-WebSocket`, set to `enabled` or `disabled`. On load, the client sends a `HEAD` request to the page and reads that header. On `disabled`, it fetches the initial state as JSON and sends each action with `fetch()`. A missing header or a failed probe means it tries the WebSocket.

</details>

## With no JavaScript

```text
POST / HTTP/1.1
Content-Type: application/x-www-form-urlencoded
Accept: text/html

add=&title=Pick+up+milk

→ HTTP/1.1 303 See Other
   Location: ./
   Set-Cookie: lvt-flash=success=Added%3A+Pick+up+milk; Max-Age=10; HttpOnly; SameSite=Lax
```

With no client to intercept the submit, the browser posts the form to the page's own URL. The server runs the action and answers with a 303 to the same page, so a refresh doesn't submit the form twice. This is POST-Redirect-GET.

The flash message from `ctx.SetFlash` rides across the redirect in the `lvt-flash` cookie, which lasts ten seconds. The next `GET` reads it, shows it through `.lvt.Flash "success"` and clears the cookie.

On a validation error there is no redirect. The server renders the page again with the errors inline. [Validation and errors](/reference/error-handling) covers both kinds of message.

```html include="/examples/progressive-enhancement/progressive-enhancement.tmpl" region="noscript-banner"
```

A `<noscript>` banner shows only when scripts are off.

To try it, open the [WebSocket demo](/apps/progressive-enhancement/) in a new tab. In DevTools (Cmd-Option-I or F12), open Settings → Debugger, check "Disable JavaScript" and reload. The banner appears, and each action loads a new page.

<details class="more">
<summary>An action that redirects</summary>

When an action calls `ctx.Redirect`, the server sends that redirect instead of the 303 to the same page. A flash set in that action is lost, because no cookie is written.

</details>

<details class="more">
<summary>Turning it off</summary>

It's on by default. Turn it off in code:

```go
tmpl, err := livetemplate.New("app", livetemplate.WithProgressiveEnhancement(false))
```

`LVT_PROGRESSIVE_ENHANCEMENT=false` does the same in an app that builds its options with `LoadEnvConfig()` and `ToOptions()`.

With it off, a plain form POST gets the JSON update instead of a page.

</details>

## Keeping typed input

```go include="/examples/progressive-enhancement/controller.go" lines="62-82"
```

When validation fails, `state.InputTitle = ctx.GetString("title")` keeps what the user typed, and the template puts it back with `value="{{.InputTitle}}"`. A successful submit clears it.

<details class="more">
<summary>Why the field is on the state</summary>

Over WebSocket or HTTP, a patch leaves the input as it is. With no JavaScript, the page is rendered again and the input would come back empty, so the user would retype from scratch. State reaches the template in every mode, so one field covers all three.

</details>

## The form for every mode

```html include="/examples/progressive-enhancement/progressive-enhancement.tmpl" region="add-form"
```

The form and its button both carry `name="add"`. With no JavaScript, the browser sends the clicked button's `name=value` pair, so the body starts `add=`, and the server reads the action from it. With the client, the button's name reaches the server as the action. The toggle and delete forms work the same way, with a hidden `id` input for the row.

## What each mode can't do

- **No JavaScript needs a `<form method="POST">` for every action.** A button with no form, such as `<button onclick="...">`, has no fallback.
- **Live input updates (`Change()`) need JavaScript.** With no JavaScript, input updates arrive only on submit.
- **Updates from other tabs and users need the WebSocket.** An HTTP request ends with its response, so nothing reaches the page between actions. Over HTTP, users see their own updates; [Sync across tabs and users](/recipes/pubsub) is the part they lose.
- **Streamed responses need the WebSocket.**

Most CRUD forms hit none of these.

## Next steps

- [Sessions](/guides/sessions) — which tabs and users share state, and the fields that survive a reload.

## Recipes and patterns

- [Todos](/recipes/todos/) — the same form actions with sign-in, a database and components.
- [File Upload](/recipes/ui-patterns/forms/file-upload) — a plain multipart form, then chunks over the WebSocket.
- [Reconnection Recovery](/recipes/ui-patterns/realtime/reconnection) — what happens when the WebSocket drops.

## Reference

- [Limitations](/reference/limitations#http-vs-websocket-feature-split) — which features need a WebSocket.
- [Configuration](/reference/configuration) — the options that turn a transport on or off.

## Appendix

### Running it

From the repository root:

```bash
go run ./examples/progressive-enhancement/cmd --dev
```

Open http://localhost:8080 for the WebSocket version and http://localhost:8080/no-ws/ for HTTP only. `--dev` (or `LVT_DEV_MODE=true`) accepts any origin, so another localhost port works too.
