---
title: "TypeScript Client"
description: "Load @livetemplate/client, configure it, call it from your own script, and tune the heartbeat that reconnects a dead WebSocket."
---

# TypeScript Client

Load the browser client, call it from your own script, and change how it checks that the connection is alive. The package is `@livetemplate/client` on npm.

## Load it

```html
<link rel="stylesheet" href="{{lvtClientStyleURL}}">
<script defer src="{{lvtClientScriptURL}}"></script>
```

That is all a server-rendered page needs. When the script loads, it looks for the element with `data-lvt-id`, which the server wraps around your template. It connects to the page's own URL and stores the client in `window.liveTemplateClient`. A page without that element gets no client.

[Install](/getting-started/install) explains why the URL names a version and how to serve the file yourself.

## Call it from a script

```javascript
const client = window.liveTemplateClient;

if (client.isReady()) {
    client.send({ action: "Refresh", data: { page: 2 } });
}
```

`send` runs the `Refresh` method of your controller, the same as a button named `Refresh` would. It uses the WebSocket when it has one and an HTTP POST when not.

| Method | Does |
|---|---|
| `send(message)` | sends `{action, data}` to the server |
| `isReady()` | reports whether the first render has arrived and a transport is ready |
| `connect(selector?)` | finds the wrapper (default `[data-lvt-id]`) and connects. Returns a promise. |
| `disconnect()` | closes the socket and stops the heartbeat |
| `LiveTemplateClient.registerAttribute(handler)` | adds a [custom attribute](/guides/custom-attributes) |

## Listen for events

```javascript
document.addEventListener("lvt:updated", (e) => {
    console.log(e.detail.action, e.detail.success);
}, true);
```

The client dispatches `lvt:updated` on the wrapper after every update. Because none of its events bubble, a listener on `document` needs the capture phase, which is the `true` above. [Events the client dispatches](/reference/client-attributes#events-the-client-dispatches) lists all of them with their `detail`.

## Build it into a bundle

```bash
npm install @livetemplate/client
```

```typescript
import { LiveTemplateClient } from "@livetemplate/client";

const client = new LiveTemplateClient({ logLevel: "debug" });
await client.connect();
```

Importing the package connects a client by itself when the page has a wrapper, as the script tag does. A second client on the same wrapper would apply every update twice. So construct your own only on a page that adds the wrapper after load, and pass the options there.

| Option | Default | Does |
|---|---|---|
| `liveUrl` | the page's path and query | the URL the client connects and posts to |
| `wsUrl` | built from `liveUrl` | a full WebSocket URL, for a socket on another host |
| `autoReconnect` | `false` | reconnects after the socket closes. The heartbeat below already reconnects, so most apps leave this off. |
| `reconnectDelay` | `1000` | the first wait before that reconnect, in milliseconds |
| `onConnect`, `onDisconnect`, `onError` | none | callbacks for the same moments as the events |
| `logLevel` | `"info"` | one of `silent`, `error`, `warn`, `info`, `debug` |
| `debug` | `false` | `true` is short for `logLevel: "debug"` |
| `logger` | built in | your own logger object |

## Check the connection is alive

```html
<body data-lvt-heartbeat-ms="10000">
```

The client sends `{"action":"__ping__"}` every 20 seconds and the server answers `{"pong":true}`. This catches a socket that still reports open after the network has gone, which a phone can leave behind without a close event.

- **Interval.** `data-lvt-heartbeat-ms` on the wrapper or the `<body>` sets it. The minimum is `1000`, and the client ignores a smaller value. `0` turns the heartbeat off.
- **Deadline.** A pong has to arrive within half the interval, and never less than 2 seconds. When it doesn't, the client reconnects, and the server sends a fresh render.
- **Retries.** When a reconnect fails, the client tries again on the next ping. After that, each wait doubles, up to 5 minutes. Meanwhile, actions go over HTTP.
- **Hidden tabs.** The client sends no ping while the tab sits in the background. It checks the socket when the tab becomes visible again.
- **Your own client.** Only the automatic client reads the attribute. One you construct pings every 20 seconds.

## Next steps

- [Client attributes](/reference/client-attributes) — every `lvt-*` attribute the client reads.
- [Custom attributes](/guides/custom-attributes) — write a handler for an attribute of your own.
- [Contributing](/contributing/) — build and test the client from source.

## Appendix

### Custom events as actions

```javascript
(window.lvtAttributes ||= []).push({
    attribute: "lvt-x:picker",
    delegatedEvents: ["picker-change"],
});
```

With this handler, `lvt-on:picker-change="Save"` sends `Save` when a `picker-change` event reaches `document`. The event type has to be lowercase, because the browser lowercases attribute names. The event has to bubble.

After the client loads, `window.lvtAttributes` is an object with only `push`, so code that reads it as an array stops working.

### What a drop sends

`dragSourceKey` comes only from a drag that started in this page's app. The client carries the key in its own `application/x-lvt-key` type and never writes it to `text/plain`, so dropping a row on another app or the address bar leaks nothing.

- **Child elements.** `dragenter` and `dragleave` fire only when the pointer crosses the element's own edge, not when it moves between the element's children.
- **Rate.** The browser fires `dragover` about 60 times a second. Give a `dragover` bound to an action `lvt-mod:throttle="100"`, or leave its value empty.
- **Move only.** The client sets `effectAllowed` and `dropEffect` to `move`. Copy and link drags aren't available.
