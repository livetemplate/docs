---
title: "Slow Page"
description: "A page that shows at once and gets its slow report 3 seconds later, with an error, a Try again link, and no code for browsers without JavaScript."
---

# Slow Page

Show a page at once when its data needs seconds to load. The report comes into the open page when it is ready.

## Try it

[Open the slow page](/apps/slow-page/)

Each month needs 3 seconds. The first try for November fails, so that you can see the error.

## Load the report

```go include="/examples/slow-page/slow_page.go" region="mount"
```

[`Async`](/reference/api#async-in-mount) gets two functions. The first one does the slow work in the background, and the second one puts the result into the state. `Mount` does not wait for them, so the browser shows the page at once.

`Mount` runs for the page load and again when the page connects, but the report loads one time. You write no check for this. Use `https`: on an `http://` address other than `localhost`, the browser waits for the report, and the report then loads a second time.

A click on a different month is a link, so `Mount` runs again. The work of the month before ends.

## Show Loading, the error or the report

```html include="/examples/slow-page/slow-page.tmpl" lines="14-26"
```

`.lvt.Pending` is true until the result is there. Ask for it first, because the state still has the last report.

## Try again

The second function keeps the error in the field `Failed` and returns `nil`. If it returns the error, a robot and a browser without JavaScript get a page with the status 500.

"Try again" is a link, so `Mount` loads the report again and the app needs no second method. Its address has a new number, because the client does nothing after a click on a link to the address that it shows.

## The slow work

```go include="/examples/slow-page/slow_page.go" region="load"
```

`ctx` ends when the browser leaves or opens a different month. Give it to your database call, and set a time limit with `context.WithTimeout`.

## Without JavaScript

The app has no code for this. A browser without JavaScript shows "Loading the report" and then loads the page again by itself, with `lvt-wait=1` in the address. The server waits with this second page until the report is there.

A robot and `curl` get the page with the report at the first request.

## Without a WebSocket

If you turn off the WebSocket with `WithWebSocketDisabled`, the page also shows "Loading the report" at once. The first request of the client then brings the report.

After a click on a month, the browser keeps the old page until the new report is there. The report of a link can load two times, so make the slow work safe to repeat.

## Next steps

- [Async in Mount](/reference/api#async-in-mount): who gets which page, and what a slow page must take care of.
- [Server push and slow work](/recipes/server-push): slow work after a click, and updates from the server.

## Appendix

### The state and the handler

```go include="/examples/slow-page/slow_page.go" lines="11-27"
```

```go include="/examples/slow-page/handler.go"
```

### Run it

Run this command from the root of the `docs` repository:

```bash
GOWORK=off go run ./examples/slow-page/cmd --dev
```

Open `http://localhost:8080`. The full source is in [`examples/slow-page/`](https://github.com/livetemplate/docs/tree/main/examples/slow-page).
