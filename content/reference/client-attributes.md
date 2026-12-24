---
title: "Client Attributes"
description: "Every lvt-* attribute the LiveTemplate client reads, by family: its values, what triggers it and one example each."
---

# Client Attributes

Every `lvt-*` attribute the client reads. [When HTML is not enough](/guides/progressive-complexity) says when to use each. A button or a form needs none of them: [Forms and actions](/guides/standard-html-reactivity) covers those.

## Attribute families

| Family | Attributes | Does |
|---|---|---|
| [`lvt-on:`](#events-with-lvt-on) | `lvt-on:{event}`, `lvt-on:window:{event}`, `lvt-key` | sends an action when a DOM event fires |
| [`lvt-mod:`](#rate-limits-with-lvt-mod) | `lvt-mod:debounce`, `lvt-mod:throttle`, `lvt-mod:skip-when-typing` | limits how often an `lvt-on:` binding sends |
| [`lvt-el:`](#class-and-attribute-changes-with-lvt-el) | `lvt-el:{method}:on:{trigger}` | changes a class or attribute in the browser |
| [`lvt-fx:`](#scroll-highlight-and-animation-with-lvt-fx) | `lvt-fx:scroll`, `lvt-fx:highlight`, `lvt-fx:animate` | scrolls, flashes or animates an element |
| [`lvt-form:`, `lvt-nav:`](#forms-and-links) | `lvt-form:action`, `lvt-form:preserve`, `lvt-form:disable-with`, `lvt-form:no-intercept`, `lvt-form:emit-submitter`, `lvt-nav:no-intercept` | changes what a form or a link does by default |
| [Scroll position](#scroll-sentinel-and-scroll-away) | `lvt-scroll-sentinel`, `lvt-scroll-away` | infinite scroll, and a button that shows once the user scrolls away |
| [Skipping updates](#skipping-updates-with-lvt-ignore) | `lvt-ignore`, `lvt-ignore-attrs` | keeps a server update off an element |
| [Inputs and focus](#inputs-focus-and-hooks) | `lvt-debounce`, `lvt-autofocus`, `lvt-focus-trap` | tunes `Change()`, moves focus |
| [Hooks](#inputs-focus-and-hooks) | `lvt-mounted`, `lvt-updated`, `lvt-destroyed` | runs JavaScript when the client adds, patches or removes an element |
| [Uploads](#uploads) | `lvt-upload`, `lvt-upload-with` | ties a file input to an upload the server configured |

The client also reads a few [`data-*` attributes](#data-attributes-the-client-reads). To add an attribute of your own, see [Custom attributes](/guides/custom-attributes).

## Events with `lvt-on:`

```html
<input name="query" lvt-on:input="search">
<li draggable="true" data-key="{{.ID}}" lvt-on:dragstart="" lvt-on:drop="reorder">…</li>
<div lvt-on:window:keydown="close" lvt-key="Escape">…</div>
```

| Attribute | Value | Fires on |
|---|---|---|
| `lvt-on:{event}` | action name | `click`, `submit`, `change`, `input`, `search`, `keydown`, `keyup`, `dragstart`, `dragover`, `drop`, `dragend`, `dragenter`, `dragleave` |
| `lvt-on:window:{event}` | action name | `keydown`, `keyup`, `scroll`, `resize`, `focus`, `blur` on the window |
| `lvt-key` | a key, or modifiers and a key joined by `+` | filters `keydown` and `keyup` bindings |

A binding on a parent catches events from its children.

`focus`, `blur`, `mouseenter` and `mouseleave` do not bubble, and that listener never sees them from a child element. For hover and focus, use an [`lvt-el:`](#class-and-attribute-changes-with-lvt-el) trigger.

Data sent with the action. The action carries each `data-*` attribute on the element, with the `data-` prefix dropped: `data-id="7"` arrives as `id`. `data-key` and `data-lvt-id` stay behind. On `change`, `input` and `search`, the element's value goes too, under its `name`, or under `value` when it has none. A form binding (`lvt-on:submit`) sends the form's fields. Read them all with [`ctx.GetString` and its siblings](/guides/standard-html-reactivity#reading-the-forms-fields).

The client turns `"42"` into a number and `"true"` or `"false"` into a boolean before it sends. A password field always stays a string.

Key filters: `lvt-key` takes a [`KeyboardEvent.key`](https://developer.mozilla.org/en-US/docs/Web/API/KeyboardEvent/key) value: `Enter`, `Escape`, `ArrowDown`, `j`.

| `lvt-key` | Matches |
|---|---|
| `Enter` | Enter with no Ctrl, Meta or Alt held. Shift is fine. |
| `Mod+Enter` | Enter with Cmd on macOS or Ctrl elsewhere |
| `Shift+ArrowDown` | the named modifiers plus the key, and other modifiers do not matter |

The modifier names are `Mod`, `Meta` or `Cmd`, `Ctrl` or `Control`, `Shift`, and `Alt` or `Option`. A combination that matches also calls `preventDefault()`, so `Mod+Enter` does not add a newline to the field.

Drag events: `dragstart` stores the nearest `data-key`. `drop` sends it as `dragSourceKey`, with the drop target's `data-key` as `dragTargetKey`. A drag binding with an empty value (`lvt-on:dragover=""`) lets the browser allow the drop and sends nothing. [Sortable list](/recipes/ui-patterns/lists/sortable) shows the three together.

## Rate limits with `lvt-mod:`

```html
<input name="query" lvt-on:input="search" lvt-mod:debounce="300">
<div lvt-on:window:scroll="track" lvt-mod:throttle="100">…</div>
<div lvt-on:window:keydown="next" lvt-key="j" lvt-mod:skip-when-typing>…</div>
```

| Attribute | Value | Does |
|---|---|---|
| `lvt-mod:debounce` | milliseconds | waits until the event has stopped for that long, then sends once |
| `lvt-mod:throttle` | milliseconds | sends at once, then ignores the event until the interval ends |
| `lvt-mod:skip-when-typing` | none | drops a window `keydown` or `keyup` binding while focus is in a text field, a `<select>` or a `contenteditable` element |

These apply only to `lvt-on:` bindings, on the same element. With both `debounce` and `throttle` set, `throttle` wins. The `search` event (the clear button on `<input type="search">`) skips both.

`lvt-mod:debounce` does nothing for `Change()`. Its override is [`lvt-debounce`](#inputs-focus-and-hooks).

## Class and attribute changes with `lvt-el:`

```html
<form method="POST">
    <button name="save"
        lvt-el:addClass:on:save:pending="busy"
        lvt-el:removeClass:on:save:done="busy">Save</button>
</form>

<div class="menu"
     lvt-el:toggleClass:on:click="open"
     lvt-el:removeClass:on:click-away="open">…</div>
```

The name has three parts: `lvt-el:{method}:on:{trigger}`, or `lvt-el:{method}:on:{action}:{state}` for one action.

| Method | Value | Does |
|---|---|---|
| `addClass` | classes, space-separated | adds them |
| `removeClass` | classes, space-separated | removes them |
| `toggleClass` | classes, space-separated | toggles each |
| `setAttr` | `name:value` | sets the attribute, e.g. `aria-busy:true` |
| `toggleAttr` | attribute name | toggles a boolean attribute, e.g. `disabled` |
| `reset` | none | calls `reset()`, on a `<form>` only |

| Trigger | Fires |
|---|---|
| `pending` | when a form sends its action |
| `success` | when the response has no errors |
| `error` | when the response has errors |
| `done` | on every response, before `success` or `error` |
| `{action}:{state}` | the same four, for one action name |
| any DOM event name (`click`, `focusin`, `mouseenter`…) | on that event, with no round trip to the server |
| `click-away` | on a click outside the element |

The four states follow form submits. An `lvt-on:click` binding or a `<button name>` outside a form sends its action without them.

Without an action name, a state fires on every action: `lvt-el:addClass:on:pending` reacts to every form on the page. Name the action.

A scoped trigger matches its action in any casing. `lvt-el:addClass:on:saveDraft:pending` fires for an action named `saveDraft`, `save-draft` or `save_draft`.

A DOM event trigger takes no action name. When a parent and a child both carry the same bubbling trigger, only the one nearest the event runs.

Another element as the target: `data-lvt-target` on the element with the attribute sends the change elsewhere: `#id` picks an element by id, and `closest:selector` picks the nearest ancestor that matches. Without it, or when nothing matches, the change lands on the element itself.

```html
<button lvt-el:toggleClass:on:click="open" data-lvt-target="#menu">Menu</button>
```

A class or attribute set this way [survives the next server update](#what-survives-an-update). For several actions on one attribute, use the [bracket shorthand](#bracket-shorthand).

## Scroll, highlight and animation with `lvt-fx:`

```html
<div class="chat" lvt-fx:scroll="bottom-sticky" style="--lvt-scroll-threshold: 80">
    {{range .Messages}}<p data-key="{{.ID}}" lvt-fx:animate="fade">{{.Text}}</p>{{end}}
</div>
<span lvt-fx:highlight:on:save:success="flash">Saved</span>
```

| Attribute | Values | CSS custom properties (default) |
|---|---|---|
| `lvt-fx:scroll` | `bottom`, `bottom-sticky`, `top`, `into-view`, `preserve`, `reset-on:{attribute}` | `--lvt-scroll-behavior` (`auto`, also `smooth` or `instant`), `--lvt-scroll-threshold` (`100`) |
| `lvt-fx:highlight` | any value (`flash` by convention) | `--lvt-highlight-color` (`#ffc107`), `--lvt-highlight-duration` (`500`) |
| `lvt-fx:animate` | `fade`, `slide`, `scale` | `--lvt-animate-duration` (`500`) |

Durations are milliseconds and the threshold is pixels.

| Scroll value | Does |
|---|---|
| `bottom` | scrolls the element to its bottom |
| `bottom-sticky` | scrolls to the bottom on first sight, then follows new content only while the user stays within the threshold of the bottom |
| `top` | scrolls the element to its top |
| `into-view` | scrolls the element itself into view, centered, once |
| `preserve` | leaves the position alone |
| `reset-on:{attribute}` | scrolls back to the top left when that attribute's value changes between updates |

| Trigger | Written as | Fires |
|---|---|---|
| none | `lvt-fx:scroll="bottom"` | after each update |
| a state | `lvt-fx:highlight:on:success="flash"`, `lvt-fx:highlight:on:save:success="flash"` | on [that state](#class-and-attribute-changes-with-lvt-el), for every action or for one |
| a DOM event | `lvt-fx:scroll:on:click="bottom"` | on that event, on the element itself |

`lvt-fx:animate` plays once per element. A new row gets a new element, so it animates. A row the client patches in place does not animate again. For a flash on every change, use `lvt-fx:highlight`.

`lvt-fx:highlight` skips a flash that starts while another is still running on the same element.

A DOM event trigger honours `data-lvt-target`, so a button can scroll a different element:

```html
<button lvt-fx:scroll:on:click="bottom" data-lvt-target="#chat-log">↓</button>
```

## Forms and links

```html
<form method="POST" lvt-form:preserve>
    <input name="note">
    <button name="save" lvt-form:disable-with="Saving…">Save</button>
</form>

<a href="/export.csv" lvt-nav:no-intercept>Export</a>
```

| Attribute | On | Does |
|---|---|---|
| `lvt-form:action="name"` | `<form>` | sends that action, whichever button the user clicks. It comes first in [the routing order](/guides/standard-html-reactivity#which-method-runs). |
| `lvt-form:preserve` | `<form>` | keeps the inputs after a successful action |
| `lvt-form:disable-with="text"` | the submit button | disables the button and shows the text until the response arrives |
| `lvt-form:no-intercept` | `<form>` | hands the form back to the browser. `Change()` skips its fields too. |
| `lvt-form:emit-submitter` | a `<form>` with `lvt-form:no-intercept` | adds a hidden `lvt-submitter` field with the clicked button's name, so the server can route a native POST |
| `lvt-nav:no-intercept` | `<a>` | lets the browser follow the link with a full page load |

A form resets after a successful action unless it has `lvt-form:preserve`. [Validation and errors](/reference/error-handling) covers the errors.

While an action is in flight the client also sets `aria-busy="true"` on the form and disables its first `<fieldset>`.

On a `GET` form, `lvt-form:emit-submitter` puts `lvt-submitter` in the URL. The client warns once per form.

[Navigation](/reference/navigate) lists the links the client leaves alone.

## Scroll sentinel and scroll-away

```html
{{if .HasMore}}
<div lvt-scroll-sentinel data-key="sentinel">Loading…</div>
{{end}}

<button lvt-scroll-away="bottom" data-lvt-target="#chat-log"
        lvt-fx:scroll:on:click="bottom">↓</button>
```

| Attribute | Value | Does |
|---|---|---|
| `lvt-scroll-sentinel` | none | sends the `load_more` action when the element comes within 200px of the viewport |
| `lvt-scroll-away` | `bottom` or `top` | adds the class `visible` while the target sits further than the threshold from that edge |

Sentinel. The action name never varies, and it runs `LoadMore()`. If the sentinel is still on screen after the new rows land, it fires again. Render it inside `{{if .HasMore}}` so it leaves when the list ends.

Scroll-away. It needs `data-lvt-target` pointing at the scrolling container, as `#id` or `closest:selector`. The threshold comes from `--lvt-scroll-threshold` on the element and defaults to `200`. The class is all it sets. Your CSS does the showing:

```css
.scroll-btn { display: none; }
.scroll-btn.visible { display: flex; }
```

## Skipping updates with `lvt-ignore`

```html
<div id="map" lvt-ignore></div>
<details lvt-ignore-attrs>…</details>
```

| Attribute | Does |
|---|---|
| `lvt-ignore` | skips the element and everything inside it. For a map or an editor another script draws. |
| `lvt-ignore-attrs` | keeps attributes the browser has and the server did not send, and still updates the children. On `<details>`, the user's open or closed state wins both ways. |

The client checks both on the live element, so a script can add or remove them. `data-lvt-force-update` on the server's copy of the element overrides either for that update.

`lvt-ignore-attrs` is not for `lvt-el:` state. The client keeps that [without it](#what-survives-an-update).

## Inputs, focus and hooks

```html
<input name="Title" value="{{.Title}}" lvt-debounce="500">
<input name="query" lvt-autofocus>
<div class="drawer" lvt-focus-trap>…</div>
<canvas lvt-mounted="drawChart(element)"></canvas>
```

| Attribute | Value | Does |
|---|---|---|
| `lvt-debounce` | milliseconds | sets the delay before this input sends [`Change()`](/reference/controller-pattern#live-input-with-change). The default is 300. |
| `lvt-autofocus` | none | focuses the element when it becomes visible. It does not take focus again until the element hides and shows once more. |
| `lvt-focus-trap` | none | keeps <kbd>Tab</kbd> and <kbd>Shift</kbd>+<kbd>Tab</kbd> cycling inside the element |
| `lvt-mounted` | JavaScript | runs when the client adds the element |
| `lvt-updated` | JavaScript | runs when the client patches the element |
| `lvt-destroyed` | JavaScript | runs when the client removes the element |

A hook's code gets the element as `element` and as `this`. `lvt-updated` does not run for an element the client skipped: one that did not change, or an input that has focus. A [custom attribute](/guides/custom-attributes) is usually the better home for that code.

A native `<dialog>` opened with `showModal()` already traps focus. `lvt-focus-trap` is for a panel that is not one.

## Uploads

| Attribute | On | Does |
|---|---|---|
| `lvt-upload="name"` | `<input type="file">` | ties the input to the upload the server configured under that name |
| `lvt-upload-with` | any field in the same form | sends that field along with the upload. An unmarked field does not travel. |
| `data-lvt-upload-preview="name"` | `<img>` or another element with `src` | in Preview mode, gets the picked file's local URL as its `src` |

[Uploads](/reference/uploads) has the modes, the server side and the progress events.

## Data attributes the client reads

| Attribute | On | Does |
|---|---|---|
| `data-key` | a `{{range}}` row, or any element | gives the element a stable identity across updates. See [Lists and keys](/getting-started/mental-model#lists-and-keys). |
| `data-*` | an element with `lvt-on:`, or a button | travels with the action as data |
| `data-lvt-target` | an element with `lvt-el:`, `lvt-fx:…:on:{event}` or `lvt-scroll-away` | names the element to act on: `#id` or `closest:selector` |
| `data-lvt-force-update` | any element | makes the server's version win over [state the client would keep](#what-survives-an-update) |
| `data-lvt-redact="field"` | an input | keeps the value in the browser's `localStorage` and sends the server a placeholder. See [Redacted fields](#redacted-fields). |
| `data-lvt-loading-debounce-ms` | `<body>` | shows the loading bar when an action takes longer than that many milliseconds |
| `data-lvt-heartbeat-ms` | `<body>` | sets the WebSocket ping interval. `0` turns it off, the minimum is `1000` and the default is `20000`. |

### Redacted fields

The client sends the placeholder in every message that leaves the browser. This includes a form submit, an `lvt-on:` action, an upload, a message sent before the socket opens and a call to `client.send`. The `lvt:pending` event also gets the placeholder.

The client matches a key by name, across the whole page. If a message has a key that is the `name` or the `data-lvt-redact` field of a marked input, the client sends the placeholder for that key. Thus a field with the same `name` in another form is also sent as the placeholder.

- An empty `data-lvt-redact` uses the input's `name` as the field.
- A marked input with no `name` is sent under its `data-lvt-redact` field. If that is empty too, the client uses `value`, but only in the input's own action.
- The automatic `change` action does not run for a marked input, or for an input that shares a key with one.

## Next steps

- [When HTML is not enough](/guides/progressive-complexity): which attribute fits which job.
- [Custom attributes](/guides/custom-attributes): add an `lvt-*` attribute of your own.
- [TypeScript Client](/client/): the JavaScript API behind these attributes.

## Appendix

### Events the client dispatches

```javascript
document.addEventListener("lvt:success", (e) => {
    console.log(e.detail.action);
}, true);
```

| Event | Dispatched on | `detail` |
|---|---|---|
| `lvt:pending` | the form | `{action, data}`, the outgoing message |
| `lvt:done` | the form | `{success, errors, action}` |
| `lvt:success` | the form | the same, with `success: true` |
| `lvt:error` | the form | the same, with `errors` by field name |
| `lvt:error` | the wrapper | `{code, topic}`, for an error on a pubsub topic |
| `lvt:updated` | the wrapper | `{messageCount, action, success, rules}`, after every update, and after a request that failed. `action` and `success` are `undefined` when the update answers no action of this page, for example a change from another tab. `rules` says how the client changed the page |
| `lvt:connected`, `lvt:disconnected`, `lvt:reconnected` | the wrapper | none |
| `lvt:upload:progress`, `lvt:upload:complete`, `lvt:upload:error` | the wrapper | see [Uploads](/reference/uploads) |

None of them bubble. Listen on the form or the wrapper, or on `document` in the capture phase as above. The wrapper is the element with `data-lvt-id`.

In `errors`, an error that belongs to no field has the name `_general`. When the user sends too many messages, the name is `_rate_limit`.

Two different events share the name `lvt:error`. A capture listener on `document` sees both, so check `e.target`.

### What survives an update

The client keeps some browser state when a server update arrives.

| State | What the client does | To let the server win |
|---|---|---|
| Text in the focused input, the focused `<select>` | skips that element | `data-lvt-force-update` on it |
| A checkbox or radio the user changed | keeps the user's choice | `data-lvt-force-update`, or `lvt-on:click` on the input |
| An open `<dialog>` | keeps it open | `data-lvt-force-update` on the dialog |
| An open popover | skips it | `data-lvt-force-update` on it |
| An open `<datalist>` dropdown | holds the whole update until the input loses focus | `data-lvt-force-update` anywhere in the update |
| Classes and attributes from `lvt-el:` | puts them back after the update | nothing to do: once the server renders the same value, the server owns it again |

A checkbox with `lvt-on:click` sends its own toggle to the server, so the server's `checked` wins there. With `lvt-on:change` on the checkbox or an ancestor, the user's choice stays until the server renders a different `checked` than it did last time.

A radio group needs the server's state on every radio in the group. Forcing one can uncheck a sibling the client already passed.

The client removes `data-lvt-force-update` from the page after it applies the update. The template sends it again on the next render.

`lvt-el:` state lives with the element. When an update replaces the element, the state goes with it.

### Dialogs and popovers

`<dialog>` needs no `lvt-*` attribute.
| On the button | Target | Calls |
|---|---|---|
| `command="show-modal" commandfor="id"` | `<dialog>` | `showModal()` |
| `command="close" commandfor="id"` | `<dialog>` | `close()` |
| `command="show-popover"`, `"hide-popover"`, `"toggle-popover"` | an element with `popover` | the matching popover method |

A form inside a `<dialog>` closes the dialog when its action succeeds, and leaves it open on errors. `<form method="dialog">` closes it at once, before the response. [Modal Dialog](/recipes/ui-patterns/navigation/modal-dialog) has a working one.

### Bracket shorthand

```html
<button name="save"
    lvt-el:addClass:on:[save,delete]:pending="busy">Save</button>
```

The server expands this to one attribute per action before it renders: `…:on:save:pending` and `…:on:delete:pending`. It works for any `lvt-{namespace}:` attribute, your own included, and inside `{{range}}` and `{{if}}`.

Quote the value. An unquoted value comes out wrong.

### Attribute census

On the first render the server sends the name of every `lvt-*` attribute in the template, as `meta.attributes`. After the page loads, the client warns once in the console for each name nothing handles. That catches a typo, a [removed attribute](#removed-attributes) or a handler script that did not load.

```json
{"meta": {"attributes": ["lvt-fx:scroll", "lvt-mod:debounce", "lvt-on:click"]}}
```

Each name stops before `:on:`, so `lvt-fx:animate:on:save:pending` reports as `lvt-fx:animate`.

No warning does not prove the template is right. The census misses:

| Not reported | Because |
|---|---|
| a name built at render time, `lvt-fx:{{.Kind}}` | the name does not exist in the source |
| an attribute a script adds | the census reads the template, not the page |
| `data-lvt-*` | those are not in the `lvt-` namespace |
| `class="lvt-fade-in"` | that is a value, not an attribute name |

### Removed attributes

The client no longer reads these. Each one does nothing, and the census warns about it.

| Removed | Use |
|---|---|
| `lvt-click`, `lvt-input`, `lvt-change`, `lvt-keydown`, `lvt-submit` and the other one-per-event names | `lvt-on:{event}`, or a `<button name>` |
| `lvt-on:click-away` | `lvt-el:{method}:on:click-away` |
| `lvt-data-*`, `lvt-value-*` | `data-*` |
| `lvt-disable-with` | `lvt-form:disable-with` |

`lvt-no-intercept` still works on a form or a link and logs a deprecation warning. Write `lvt-form:no-intercept` or `lvt-nav:no-intercept`.

`lvt-persist` is gone, with no replacement.