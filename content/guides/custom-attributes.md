---
title: "Custom attributes"
description: "Write your own lvt-x:* attribute in a script tag: a copy button, a star rating that sends an action, and keyboard shortcuts the server can switch off."
---

# Custom attributes

Write an attribute of your own when no built-in `lvt-*` attribute fits. Then build three: a copy button, a star rating that sends an action, and keyboard shortcuts the server can turn off.

## Try it

```embed-lvt path="/apps/custom-attributes/" upstream="http://localhost:9091" height="420px"
```

Click a star, or press <kbd>1</kbd> to <kbd>5</kbd>. Copy the link, then turn shortcuts off and press a key.

```html include="/examples/custom-attributes/custom-attributes.tmpl" lines="91-105"
```

The server renders `lvt-x:rating="SetRating"` like any other attribute, and `lvt-x:hotkey` only while `.Shortcuts` is true.

## A first handler

```html
<button lvt-x:copy="{{.ShareURL}}">Copy link</button>

<script>
  (window.lvtAttributes ||= []).push({
    attribute: "lvt-x:copy",
    // Called once per element, however many renders follow.
    onElementAdded(el, ctx) {
      el.addEventListener(
        "click",
        // Read ctx.value at click time: it is the attribute's current value.
        () => navigator.clipboard.writeText(ctx.value),
        // Removes the listener when the attribute or the element goes away.
        { signal: ctx.signal },
      );
    },
  });
</script>
<script defer src="{{lvtClientScriptURL}}"></script>
```

The client calls `onElementAdded` once for each element with the attribute. Because an inline `<script>` ignores `defer`, it runs before the client loads, so it queues the handler on `window.lvtAttributes`. Later code can call `LiveTemplateClient.registerAttribute(handler)`.

The client warns about an empty value, such as `lvt-x:copy=""`, and skips the element.

## Sending an action

```js include="/examples/custom-attributes/custom-attributes.tmpl" lines="22-34"
```

```go include="/examples/custom-attributes/controller.go" lines="34-43"
```

`needsServerChannel: true` gives the handler `ctx.send`, which survives a reconnect. The server gets the message a `<button name="SetRating">` sends. So anyone can send `{"stars": 9000}` from the console, and the action checks the range.

## A handler for the whole page

```js include="/examples/custom-attributes/custom-attributes.tmpl" lines="49-89"
```

Shortcuts share one `keydown` listener, which the per-element form has no place for. The low-level form takes `selectors` and a `setup()` that runs after every render. With shortcuts off, the stars render without `lvt-x:hotkey`, `setup()` builds an empty key map, and the keys stop.

Use it for state shared across elements, several attributes, or work batched across a render. A handler that sends needs `needsServerChannel`. And because the first call's `send` dies with the first connection, it reads `send` from each `setup()`.

<details class="more">
<summary>Names and the missing-handler warning</summary>

Use `lvt-x:` or a prefix of your own, such as `lvt-acme:`. `lvt-fx:`, `lvt-el:` and `lvt-form:` belong to the framework and will grow.

After the page's `load` event, the client warns once for each `lvt-*` name in the template that no handler claims. A handler that omits `claims` claims its own `name`, and `claims: []` claims nothing. A warning usually means a typo or a script that failed to load:

```
lvt-x:hotky is used by this page's template, but no attribute handler claims it, …
```

</details>

<details class="more">
<summary>Sharing a handler as a package</summary>

Push onto the queue and never bundle `@livetemplate/client`: a bundled copy has its own registry, and nothing registered there runs. Import types with `import type`. A handler runs with the page's full privileges, so load it pinned and with an integrity hash:

```html
<script defer
  src="https://cdn.jsdelivr.net/npm/@acme/lvt-tooltip@1.2.3/dist/tooltip.js"
  integrity="sha384-…"
  crossorigin="anonymous"></script>
```

The handler interface follows semver. A minor release may add optional members. The context objects the client passes to your callbacks may gain members in any release. Removing or renaming a member, adding a required one, or changing when a callback fires takes a major release, after a deprecation warning for at least one minor release.

</details>

<details class="more">
<summary>Declaring an action attribute on the server</summary>

When a handler sends its attribute's value as an action, as `lvt-x:rating` does, declare the attribute:

```go
tmpl, err := livetemplate.New("app", livetemplate.WithActionAttributes("lvt-x:rating"))
```

A published action and a clicked one reach the same method. So when `ctx.Publish` sends an action that an element on the page also sends, every subscriber runs that element's method, and the server logs a warning. It already knows the names in `<button name>` and `lvt-on:`.

The declaration adds this attribute's values to that list. Without it the server can't tell an action name from any other value. Only double-quoted values are read.

</details>

## Next steps

- [Recipes](/recipes/) — examples to copy.
- [Source on GitHub](https://github.com/livetemplate/docs/tree/main/examples/custom-attributes) — the app on this page.

## Reference

- [Client Attributes](/reference/client-attributes) — the built-in attributes, to check before writing your own.
- [TypeScript Client](/client/) — the client's own API.

## Appendix

### Testing a handler

```ts
import type { ElementContext } from "@livetemplate/client";
// el: the rating <div> from your fixture; handler: the object you pushed.
const sent: unknown[] = [];
const controller = new AbortController();
// Partial + cast: the client may add context members in any release.
const ctx = {
  get value() { return el.getAttribute("lvt-x:rating") ?? ""; },
  send: (m: unknown) => sent.push(m),
  signal: controller.signal,
} as Partial<ElementContext> as ElementContext;

handler.onElementAdded!(el, ctx);
el.querySelector<HTMLElement>('[data-star="3"]')!.click();
expect(sent).toEqual([{ action: "SetRating", data: { stars: 3 } }]);

controller.abort();
el.querySelector<HTMLElement>('[data-star="3"]')!.click();
expect(sent).toHaveLength(1);
```

Clipboard, pointer and key behaviour belong in a browser test.
