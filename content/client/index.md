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

That is all a server-rendered page needs. When the script loads, it looks for the element with `data-lvt-id` and stores the client in `window.liveTemplateClient`. A page without that element gets no client.

[Install](/getting-started/install) explains why the URL names a version and how to serve the file yourself.

## Call it from a script

```javascript
const client = window.liveTemplateClient;

if (client.isReady()) {
    client.send({ action: "Refresh", data: { page: 2 } });
}
```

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

The client dispatches `lvt:updated` on the wrapper after every update. When the update answers no action of this page, for example a change from another tab, `action` and `success` are `undefined`. Because none of its events bubble, a listener on `document` needs the capture phase. [Events the client dispatches](/reference/client-attributes#events-the-client-dispatches) lists all of them with their `detail`.

## Build it into a bundle

```bash
npm install @livetemplate/client
```

```typescript
import { LiveTemplateClient } from "@livetemplate/client";

const client = new LiveTemplateClient({ logLevel: "debug" });
await client.connect();
```

The import starts nothing: your code calls `connect()`. To start the client of the page as the script tag does, import `@livetemplate/client/browser` in its place. Do not use both on one page, because each one is a client.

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
| `embedded` | `false` | `true` for an app inside a page that is not its own. See [An app inside another page](#an-app-inside-another-page) |

## An app inside another page

```typescript
const client = new LiveTemplateClient({
    liveUrl: "/apps/counter/",
    embedded: true,
});
await client.connect("#counter [data-lvt-id]");
```

With `embedded: true`, the client changes nothing outside its wrapper. The title, the attributes of `<html>` and `<body>`, and the address stay. The Back button and the part of the address after `#` belong to the page around the app.

A link of the app that changes only the query shows its result in the app. The browser opens all other links.

## Check the connection is alive

```html
<body data-lvt-heartbeat-ms="10000">
```

The client sends a ping every 20 seconds and the server answers with a pong.

- Interval: `data-lvt-heartbeat-ms` on the wrapper or the `<body>` sets it. The minimum is `1000`, and the client ignores a smaller value. `0` turns the heartbeat off.
- Deadline. A pong has to arrive within half the interval, and never less than 2 seconds. When it does not, the client reconnects, and the server sends a fresh render.
- Retries. When a reconnect fails, the client tries again on the next ping. After that, each wait doubles, up to 5 minutes. Meanwhile, actions go over HTTP.
- Hidden tabs. The client sends no ping while the tab sits in the background. It checks the socket when the tab becomes visible again.
- Your own client. Only the automatic client reads the attribute.

## Next steps

- [Client attributes](/reference/client-attributes): every `lvt-*` attribute the client reads.
- [Custom attributes](/guides/custom-attributes): write a handler for an attribute of your own.
- [Contributing](/contributing/): build and test the client from source.

## Appendix

### Custom events as actions

```html
<my-picker name="color" lvt-on:picker-change="Save"></my-picker>
```

This sends `Save` when the component fires a `picker-change` event. The event name has to be lowercase, because the browser lowercases attribute names. If the event does not bubble, put the attribute on the element that fires it.

### Your own connection with the client's events

```typescript
import { attachEvents } from "@livetemplate/client";

const end = new AbortController();
const events = attachEvents(root, {
    signal: end.signal,
    send(act) {
        myConnection.send({ action: act.action, data: act.data });
    },
});

// After each change that you make in root:
events.update(() => showUpdate(root));
events.scan(root);
```

`attachEvents` turns clicks, submits, keys and typing in `root` into calls of `send`. It has no connection, so use it only if you write your own transport in place of `LiveTemplateClient`. It applies the rules of `lvt-on:`, `lvt-mod:`, `lvt-key`, `data-confirm` and `lvt-form:`.

| Part | Does |
|---|---|
| `send(act)` | sends one action. Return `true` if the act waits for an answer, and then call `events.end(act.id, result)`. Return `false` to give a form back to the browser |
| `hasChange()` | optional. Return `true` if the controller has a method `Change` |
| `signal` | optional. Its end removes all listeners |
| `events.update(run)` | wraps each change that you make in `root`, so that a waiting text goes only to its own record |
| `events.scan(el)` | finds the event names in new HTML |
| `events.flush()` | sends the texts that wait. Call it before your page goes away |

The types `Page`, `Act`, `Send` and `Events` in the package have the other members.

### The queue after the client loads

After the client loads, `window.lvtAttributes` is an object with only `push`, so code that reads it as an array stops working.

### What a drop sends

`dragSourceKey` comes only from a drag that started in this page's app.

- Child elements: `dragenter` and `dragleave` fire only when the pointer crosses the element's own edge, not when it moves between the element's children.
- Rate. The browser fires `dragover` about 60 times a second. Give a `dragover` bound to an action `lvt-mod:throttle="100"`, or leave its value empty.
- Move only. The client sets `effectAllowed` and `dropEffect` to `move`. Copy and link drags are not available.
