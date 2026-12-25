---
title: "Transports and no JavaScript"
description: "One controller and one template that work over WebSocket, over HTTP, and with no JavaScript, with one option between the first two."
---

# Transports and no JavaScript

Run one todo app three ways: over a WebSocket, over HTTP, and with no JavaScript. The controller and the template stay the same in all three.

## Three transports, one controller

```mermaid
%%{init: {"theme": "base", "themeVariables": {"primaryColor": "#FFFFFF", "primaryBorderColor": "#CED6DF", "primaryTextColor": "#0F1A2B", "lineColor": "#5A6472", "fontFamily": "Go, sans-serif", "fontSize": "15px"}}}%%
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
    classDef browser fill:#DDF4FB,stroke:#00ADD8,stroke-width:2px,color:#0F1A2B
    classDef server fill:#FFF4B8,stroke:#C79A00,stroke-width:2px,color:#0F1A2B
    classDef result fill:#DDF5E6,stroke:#1F9D63,stroke-width:2px,color:#0F1A2B
    class ws,http,post browser
    class m server
    class patch,reload result
```

| Mode | Setup | What the browser gets |
|---|---|---|
| WebSocket | The default | Patches over the WebSocket |
| HTTP | `WithWebSocketDisabled()` | The same patches, one request per action |
| No JavaScript | Nothing. The browser posts the form | A `303 See Other` and a fresh page |

Each form and its button carry the same action name in every mode, so [the button's name picks the method](/guides/standard-html-reactivity) whichever way the request arrives.

## Over WebSocket

```embed-lvt path="/apps/progressive-enhancement/" upstream="http://localhost:9091" height="420px"
```

```go include="/examples/progressive-enhancement/handler.go" lines="76-90"
```

## Over HTTP

```go
livetemplate.WithWebSocketDisabled()
```

```embed-lvt path="/apps/progressive-enhancement/no-ws/" upstream="http://localhost:9091" height="420px"
```

With this option the server refuses the WebSocket upgrade with a `400`.

Use it behind a proxy, a firewall or a host that blocks WebSocket upgrades. It also spares you a WebSocket-aware load balancer.

The page and its patches have the same address. So that no cache mixes them, each answer has `Vary: Accept`, and a patch has `Cache-Control: no-store`.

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

The server runs the action and answers with a 303 to the same page, so a refresh does not submit the form twice. This is POST-Redirect-GET.

The flash from `ctx.SetFlash` survives the redirect for ten seconds. The next `GET` shows it through `.lvt.Flash "success"`.

On a validation error there is no redirect. The server renders the page again with the errors inline. [Validation and errors](/reference/error-handling) covers both kinds of message.

```html include="/examples/progressive-enhancement/progressive-enhancement.tmpl" region="noscript-banner"
```

To try it, open the [WebSocket demo](/apps/progressive-enhancement/) in a new tab. In DevTools (Cmd-Option-I or F12), open Settings → Debugger, check "Disable JavaScript" and reload.

<details class="more">
<summary>An action that redirects</summary>

When an action calls `ctx.Redirect`, the server sends that redirect instead of the 303 to the same page. A flash set in that action is lost, because no cookie is written.

</details>

<details class="more">
<summary>Turning it off</summary>

It is on by default. Turn it off in code:

```go
tmpl, err := livetemplate.New("app", livetemplate.WithProgressiveEnhancement(false))
```

`LVT_PROGRESSIVE_ENHANCEMENT=false` does the same ([Configuration](/reference/configuration)).

With it off, a plain form POST gets the JSON update instead of a page.

</details>

## Keeping typed input

```go include="/examples/progressive-enhancement/controller.go" lines="62-82"
```

When validation fails, `state.InputTitle = ctx.GetString("title")` keeps what the user typed, and the template puts it back with `value="{{.InputTitle}}"`.

## The form for every mode

```html include="/examples/progressive-enhancement/progressive-enhancement.tmpl" region="add-form"
```

With no JavaScript, the browser sends the clicked button's `name=value` pair, and the server reads the action from it.

## What each mode cannot do

- No JavaScript needs a `<form method="POST">` for every action. A button with no form, such as `<button onclick="...">`, has no fallback.
- Live input updates (`Change()`) need JavaScript. With no JavaScript, input updates arrive only on submit.
- Updates from other tabs and users need the WebSocket. Over HTTP, users see their own updates. [Sync across tabs and users](/recipes/pubsub) is the part they lose.

## Next steps

- [Sessions](/guides/sessions): which tabs and users share state, and the fields that survive a reload.

## Recipes and patterns

- [Todos](/recipes/todos/): the same form actions with sign-in, a database and components.
- [File Upload](/recipes/ui-patterns/forms/file-upload): a plain multipart form, then chunks over the WebSocket.
- [Reconnection Recovery](/recipes/ui-patterns/realtime/reconnection): what happens when the WebSocket drops.

## Reference

- [Limitations](/reference/limitations#http-vs-websocket-feature-split): which features need a WebSocket.
- [Configuration](/reference/configuration): the options that turn a transport on or off.