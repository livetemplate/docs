---
title: "Transports & Progressive Enhancement"
description: "One controller and one template that work over WebSocket, over HTTP, and with no JavaScript, with one option flag between the first two."
source_repo: https://github.com/livetemplate/docs
source_path: content/recipes/progressive-enhancement/index.md
---

# Transports & Progressive Enhancement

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
    classDef you fill:#E3EAF2,stroke:#2F5D8A,stroke-width:2px,color:#1B1A17
    classDef seen fill:#FFFFFF,stroke:#2F5D8A,stroke-width:2px,color:#1B1A17
    class ws,http,post you
    class patch,reload seen
```

| Mode | Setup | What the browser gets |
|---|---|---|
| WebSocket | The default | Patches over the WebSocket |
| HTTP | `WithWebSocketDisabled()` | The same patches, one request per action |
| No JavaScript | Nothing; the browser posts the form | A `303 See Other` and a fresh page |

Each form and its button carry the same action name, in every mode.

## Over WebSocket

```embed-lvt path="/apps/progressive-enhancement/" upstream="http://localhost:9091" height="420px"
```

Add, toggle and delete a todo. The page updates in place and never reloads.

```go include="/examples/progressive-enhancement/handler.go" lines="76-90"
```

`WithParseFiles(extractTemplate())` loads the embedded template.

## Over HTTP

```go
livetemplate.WithWebSocketDisabled()
```

```embed-lvt path="/apps/progressive-enhancement/no-ws/" upstream="http://localhost:9091" height="420px"
```

With this option, the server refuses the WebSocket upgrade. The client sends each action with `fetch()` and applies the same patches, so the page still updates without a reload.

<details class="more">
<summary>The refused upgrade</summary>

```text
GET /no-ws/ HTTP/1.1
Upgrade: websocket
Connection: Upgrade

→ HTTP/1.1 400 Bad Request   (or similar non-101)
```

`TestPE_TierB_WebSocketRejected` checks this in the e2e suite. A 101 from this mount means something is wrong.

</details>

## With no JavaScript

```text
POST / HTTP/1.1
Content-Type: application/x-www-form-urlencoded
Accept: text/html

add=&title=Pick+up+milk

→ HTTP/1.1 303 See Other
   Location: /
   Set-Cookie: lvt-flash=success=Added%3A+Pick+up+milk; ...
```

With no client to intercept the submit, the browser posts the form to the page's own URL. The server runs the action and answers with a 303 to the same URL, and the flash message goes in a cookie. The browser follows the redirect, and the next `GET` renders the new state and clears the flash.

```html include="/examples/progressive-enhancement/progressive-enhancement.tmpl" region="noscript-banner"
```

A `<noscript>` banner shows only when scripts are off.

To try it, open the [WebSocket demo](/apps/progressive-enhancement/) in a new tab. In DevTools (Cmd-Option-I or F12), open Settings → Debugger, check "Disable JavaScript" and reload. The banner appears, and each action loads a new page.

## Keeping typed input

```go include="/examples/progressive-enhancement/controller.go" lines="62-82"
```

When validation fails, `state.InputTitle = ctx.GetString("title")` keeps what the user typed, and the template puts it back with `value="{{.InputTitle}}"`. A successful submit clears it.

<details class="more">
<summary>Why the field is on the state</summary>

Over WebSocket or HTTP, a patch leaves the input as it is. With no JavaScript, the 303 loads a fresh page and the input comes back empty, so without this field the user retypes from scratch. State reaches the template in every mode, so one field covers all three.

</details>

## How a form picks its action

```html include="/examples/progressive-enhancement/progressive-enhancement.tmpl" region="add-form"
```

The form and its button both carry `name="add"`, and either path reaches `Add`:

- **No JavaScript:** the browser sends the clicked button's `name=value` pair, so the body starts `add=`, and the server reads the action from it.
- **WebSocket or HTTP:** the client takes `lvt-form:action` if the form has one, then the clicked button's `name`, then the form's `name`.

The toggle and delete forms work the same way, with a hidden `id` input for the row.

## What each mode can't do

- **No JavaScript needs a `<form method="POST">` for every action.** A button with no form, such as `<button onclick="...">`, has no fallback.
- **Live input updates (`Change()`) need JavaScript.** With no JavaScript, input updates arrive only on submit.
- **Sync across tabs and users needs the WebSocket.** `Publish` reaches other connections over it, and an HTTP request ends with its response. Over HTTP, users see their own updates and nobody else's.
- **Streamed responses need the WebSocket.**

Most CRUD forms hit none of these.

## Next steps

- [Counter (Deep Dive)](/recipes/counter/) — sync across tabs, which the HTTP mode doesn't get.
- [Todos](/recipes/todos/) — the same form actions with sign-in, a database and components.
- [Reference — Server Actions](/reference/server-actions) — how the form name, the button name and action priority resolve.
- [POST-Redirect-GET](/guides/progressive-complexity#12-progressive-enhancement) — the 303 redirect and the flash cookie.
