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
| [`lvt-mod:`](#rate-limits-with-lvt-mod) | `lvt-mod:debounce`, `lvt-mod:throttle`, `lvt-mod:skip-when-typing` | limits how often an `lvt-on:` binding or `Change()` sends |
| [`lvt-el:`](#class-and-attribute-changes-with-lvt-el) | `lvt-el:{method}:on:{trigger}` | changes a class or attribute in the browser |
| [`lvt-fx:`](#scroll-highlight-and-animation-with-lvt-fx) | `lvt-fx:scroll`, `lvt-fx:highlight`, `lvt-fx:animate` | scrolls, flashes or animates an element |
| [`lvt-form:`, `lvt-nav:`](#forms-and-links) | `lvt-form:preserve`, `lvt-form:disable-with`, `lvt-form:no-intercept`, `lvt-nav:no-intercept` | changes what a form or a link does by default |
| [Scroll position](#scroll-sentinel) | `lvt-scroll-sentinel` | infinite scroll |
| [Skipping updates](#skipping-updates-with-lvt-ignore) | `lvt-ignore`, `lvt-ignore-attrs` | keeps a server update off an element |
| [Focus](#focus) | `lvt-autofocus`, `lvt-focus-trap` | moves the focus, or keeps it in one place |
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
| `lvt-on:{event}` | action name | that event: `click`, `change`, `input`, `keydown`, `dblclick`, `paste`, `drop`, or an event of your own component |
| `lvt-on:window:{event}` | action name | that event on the window: `keydown`, `scroll`, `resize`, `focus` |
| `lvt-key` | a key, or modifiers and a key joined by `+` | filters `keydown` and `keyup` bindings |

A binding on a parent catches events from its children. An event that does not bubble, such as `focus` or `mouseenter`, runs only the binding on the element itself.

To change only a class on hover or focus, use an [`lvt-el:`](#class-and-attribute-changes-with-lvt-el) trigger. It does not ask the server.

Data sent with the action. The action carries each `data-*` attribute on the element, with the `data-` prefix dropped: `data-id="7"` arrives as `id`. `data-key`, `data-lvt-id`, `data-lvt-redact` and `data-confirm` stay behind. On `change`, `input` and `search`, the element's value goes too, under its `name`, or under `value` when it has none. On `keydown` with `lvt-key="Enter"`, the value of the field goes too. A form binding (`lvt-on:submit`) sends the form's fields. Read them all with [`ctx.GetString` and its siblings](/guides/standard-html-reactivity#reading-the-forms-fields).

Each value arrives as text, also from a `data-*` attribute and from a button. `ctx.GetInt`, `ctx.GetBool` and `ctx.Bind` convert it. A checkbox without a `value` arrives as `true` or `false`. Checkboxes with one name and a `<select multiple>` arrive as a list ([Bulk Update](/recipes/ui-patterns/forms/bulk-update)).

Key filters: `lvt-key` takes a [`KeyboardEvent.key`](https://developer.mozilla.org/en-US/docs/Web/API/KeyboardEvent/key) value: `Enter`, `Escape`, `ArrowDown`, `j`.

| `lvt-key` | Matches |
|---|---|
| `Enter` | Enter with no Ctrl, Meta or Alt held. Shift is fine. |
| `Mod+Enter` | Enter with Cmd on macOS or Ctrl elsewhere |
| `Shift+ArrowDown` | the named modifiers plus the key, and other modifiers do not matter |

The modifier names are `Mod`, `Meta` or `Cmd`, `Ctrl` or `Control`, `Shift`, and `Alt` or `Option`. A combination that matches also calls `preventDefault()`, so `Mod+Enter` does not add a newline to the field.

Drag events: `dragstart` stores the nearest `data-key`. `drop` sends it as `dragSourceKey`, with the drop target's `data-key` as `dragTargetKey`. A drag binding with an empty value (`lvt-on:dragover=""`) lets the browser allow the drop and sends nothing. [Sortable list](/recipes/ui-patterns/lists/sortable) shows the three together.

### One click runs one action

```html
<li data-key="{{.ID}}" lvt-on:click="open" data-value="{{.ID}}">
    {{.Name}}
    <form method="POST"><button name="delete" value="{{.ID}}">Delete</button></form>
</li>
```

The element nearest to the click wins. A click on Delete runs only `Delete`, and a click on the name runs `Open` ([Clickable Row](/recipes/ui-patterns/lists/clickable-row)).

| The user | Runs |
|---|---|
| clicks a submit button that has its own `lvt-on:click` | the action of the button. The form does not go out |
| presses <kbd>Enter</kbd> in a field of this form | the submit, if the button or the form has a `name`, or if a different button submits the form. If not, the action of the button |
| clicks the label of a checkbox | the action of the checkbox, one time |
| changes a checkbox with `lvt-on:change` in a row with `lvt-on:click` | both: the change of the checkbox and the click of the row |
| clicks a link with `lvt-on:click` | the action, and the browser opens the page |

Give each row that has a form or an action a `data-key`. Give one to a form that shows one record too, for example `data-key="edit-{{.ID}}"`. An action can wait, for example for `lvt-mod:debounce`. If an update shows a different record in the same element during the wait, the action takes the id of that record. With a key, each record has its own element.

The key must not change when a new record gets its id.

## Rate limits with `lvt-mod:`

```html
<input name="query" lvt-on:input="search" lvt-mod:debounce="300">
<div lvt-on:window:scroll="track" lvt-mod:throttle="100">…</div>
<div lvt-on:window:keydown="next" lvt-key="j" lvt-mod:skip-when-typing>…</div>
```

| Attribute | Value | Does |
|---|---|---|
| `lvt-mod:debounce` | milliseconds | waits until the event has stopped for that long, then sends once |
| `lvt-mod:throttle` | milliseconds | sends at once, then not again until the interval ends. For `input` and `change`, the last value goes at the end. Other events in the interval are dropped |
| `lvt-mod:skip-when-typing` | none | drops a window `keydown` or `keyup` binding while focus is in a text field, a `<select>` or a `contenteditable` element |

Put them on the element with the `lvt-on:` binding. With both `debounce` and `throttle` set, `debounce` wins. The `search` event (the clear button on `<input type="search">`) skips both.

On a text field without a binding, `lvt-mod:debounce` sets the pause of [`Change()`](/reference/controller-pattern#live-input-with-change). The default is 300.

A click or a submit does not wait for a pause. The client sends the typed text first, and then the click.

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
<span lvt-fx:highlight="flash">{{.Total}}</span>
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

`lvt-fx:scroll` runs after every update. `lvt-fx:highlight` flashes an element that is new, or in which the update changed something. To change the look of an element on a DOM event or on a state of an action, use a class with [`lvt-el:`](#class-and-attribute-changes-with-lvt-el).

`lvt-fx:animate` plays once per element. A new row gets a new element, so it animates. A row the client patches in place does not animate again. For a flash on every change, use `lvt-fx:highlight`.

`lvt-fx:highlight` skips a flash that starts while another is still running on the same element.

## Forms and links

```html
<form method="POST" lvt-form:preserve>
    <input name="note">
    <button name="save" lvt-form:disable-with="Saving…">Save</button>
</form>

<a href="?format=print" lvt-nav:no-intercept>Print view</a>
```

| Attribute | On | Does |
|---|---|---|
| `lvt-form:preserve` | `<form>` | keeps the inputs after a successful action |
| `lvt-form:disable-with="text"` | the submit button, or a `<button name>` outside a form | disables the button and shows the text until the response arrives ([Pay Once](/recipes/ui-patterns/forms/pay-once)) |
| `lvt-form:no-intercept` | `<form>` | hands the form back to the browser. `Change()` skips its fields too. |
| `lvt-nav:no-intercept` | `<a>` | lets the browser load the page, also if only the query changes. The browser does not fetch this page before the click |

A form resets after a successful action unless it has `lvt-form:preserve`. [Validation and errors](/reference/error-handling) covers the errors.

While an action is in flight the client also sets `aria-busy="true"` on the form and disables its first `<fieldset>`. A second submit with the same values then sends nothing.

The browser sends a form itself if the form goes to a different server. It also does so if nothing names an action and the form has `method="get"` or the path of a different page in `action`. A form with a [`data-lvt-redact`](#redacted-fields) field stays with the client, because its value would leave the browser.

[Navigation](/reference/navigate) says what a click on each kind of link does.

### Ask before an action

```html
<button name="delete" data-confirm="Delete this item?">Delete</button>
```

`data-confirm` shows its text in the `confirm` dialog of the browser. If the user answers No, the client sends nothing.

| On | It asks |
|---|---|
| `<button name>` outside a form, or an element with `lvt-on:click` | when the user clicks it |
| A submit button | when the user submits the form with this button |
| `<form>` | at each submit. If the button has a `data-confirm` too, the client uses that one. An empty one asks nothing |
| `<a href>` | before the client or the browser follows the link |
| `<button commandfor>` | before the `command` runs, for example before a dialog closes |

No also stops the browser: it does not post the form, follow the link or run the `command`. This includes a form with `lvt-form:no-intercept`.

The question comes at the click, before the wait of `lvt-mod:debounce`. Other events, such as `lvt-on:change` and `lvt-on:keydown`, do not ask.

Without JavaScript there is no question, and the browser posts the form at once. If a mistake is costly, ask on a page of your own before the action.

For a question with your own text and buttons, use a `<dialog>` ([Confirm Dialog](/recipes/ui-patterns/navigation/confirm-dialog)).

### Cancel a click with a script

```html
<form method="POST" onsubmit="return confirm('Delete this item?')">
    <button name="delete">Delete</button>
</form>
```

When a script of the page cancels a `click` or a `submit`, the client sends nothing and does not follow the link. A script cancels with `event.preventDefault()`, or with `return false` as above. For all other events, the client sends the action anyway.

The listeners of the page on `document` run before the client. So a script can cancel the event on the element, on a parent or on `document`. On `window`, it must use the capture phase.

To send the action after all, for example after Yes in your own dialog, call `form.requestSubmit(button)` or [`send`](/client/#call-it-from-a-script). `requestSubmit` fires `submit` again, so your listener must let this second one pass.

```javascript
window.addEventListener("submit", (e) => {
    if (!e.defaultPrevented) showLoading();
});
```

The client cancels each submit that it sends itself, so `defaultPrevented` is `true` for it on `window`. Here the loading screen shows only when the browser posts the form.

## Scroll sentinel

```html
{{if .HasMore}}
<div lvt-scroll-sentinel data-key="sentinel">Loading…</div>
{{end}}
```

| Attribute | Value | Does |
|---|---|---|
| `lvt-scroll-sentinel` | none | sends the `load_more` action when the element comes within 200px of the viewport |

The action name never varies, and it runs `LoadMore()`. If the sentinel is still on screen after the new rows land, it fires again. Render it inside `{{if .HasMore}}` so it leaves when the list ends.

## Skipping updates with `lvt-ignore`

```html
<div id="map" lvt-ignore></div>
<details lvt-ignore-attrs>…</details>
```

| Attribute | Does |
|---|---|
| `lvt-ignore` | skips the element and everything inside it. For a map or an editor another script draws. |
| `lvt-ignore-attrs` | keeps attributes the browser has and the server did not send, and still updates the children. On `<details>`, the user's open or closed state wins both ways. |

A script that draws in the page needs `lvt-ignore` on its element, for example an editor:

```html
<form method="POST">
    <pre contenteditable lvt-ignore>{{.Note}}</pre>
    <button name="save">Save</button>
</form>
```

Without it, an update puts the text of the server over the text that the user types. The client does not know the text of such an editor, so a script adds it to the form. [Custom Editor](/recipes/ui-patterns/forms/custom-editor) shows the script. A field inside `lvt-ignore` does not go to `Change()`.

The client checks both on the live element, so a script can add or remove them. When the server stops sending one, the live element keeps it. A script must remove it, or the element needs another `data-key`.

`lvt-ignore-attrs` is not for `lvt-el:` state. The client keeps that [without it](#what-survives-an-update).

## Focus

```html
<input name="query" lvt-autofocus>
<div class="drawer" lvt-focus-trap>…</div>
```

| Attribute | Value | Does |
|---|---|---|
| `lvt-autofocus` | none | focuses the element when it becomes visible. It does not take focus again until the element hides and shows once more. |
| `lvt-focus-trap` | none | keeps <kbd>Tab</kbd> and <kbd>Shift</kbd>+<kbd>Tab</kbd> cycling inside the element. With one trap inside another, the inner one wins |

To run JavaScript when an element comes, changes or goes, write a [custom attribute](/guides/custom-attributes).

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
| `data-key` | a `{{range}}` row, or any element | gives the element a stable identity across updates. A row without it uses its `id`. See [Lists and keys](/getting-started/mental-model#lists-and-keys). |
| `data-*` | an element with `lvt-on:`, or a button | travels with the action as data |
| `data-confirm="text"` | a button, a link, a form, or an element with `lvt-on:click` | asks the user before the action. See [Ask before an action](#ask-before-an-action). |
| `data-lvt-target` | an element with `lvt-el:` | names the element to act on: `#id` or `closest:selector` |
| `data-lvt-redact="field"` | an input | keeps the value in the browser's `sessionStorage` and sends the server a placeholder. See [Redacted fields](#redacted-fields). |
| `data-lvt-loading-debounce-ms` | `<body>` | shows the loading bar when an action takes longer than that many milliseconds |
| `data-lvt-heartbeat-ms` | the wrapper or `<body>` | sets the WebSocket ping interval. `0` turns it off, the minimum is `1000` and the default is `20000`. |

### Redacted fields

The client sends the placeholder in every message that leaves the browser. This includes a form submit, an `lvt-on:` action, an upload, a message sent before the socket opens and a call to `client.send`. The `lvt:pending` event also gets the placeholder.

The client matches a key by name, across the whole page. If a message has a key that is the `name` or the `data-lvt-redact` field of a marked input, the client sends the placeholder for that key. Thus a field with the same `name` in another form is also sent as the placeholder.

- An empty `data-lvt-redact` uses the input's `name` as the field.
- A marked input with no `name` is sent under its `data-lvt-redact` field. If that is empty too, the client uses `value`, but only in the input's own action.
- A marked input, or an input that shares a key with one, does not go to [`Change()`](/reference/controller-pattern#live-input-with-change).
- If your action needs the value, use a different mark. See [Keep secrets out of Change](/reference/controller-pattern#keep-secrets-out-of-change).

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
| `lvt:error` | the wrapper | `{code, topic}` for an error on a pubsub topic, or `{code: "update_failed"}`. See [When an update fails](#when-an-update-fails) |
| `lvt:updated` | the wrapper | `{messageCount, action, success, rules}`, after every update, and after a request that failed. `action` and `success` are `undefined` when the update answers no action of this page, for example a change from another tab. `rules` says how the client changed the page |
| `lvt:connected`, `lvt:disconnected`, `lvt:reconnected` | the wrapper | none |
| `lvt:upload:progress`, `lvt:upload:complete`, `lvt:upload:error` | the wrapper | see [Uploads](/reference/uploads) |

None of them bubble. Listen on the form or the wrapper, or on `document` in the capture phase as above. The wrapper is the element with `data-lvt-id`.

In `errors`, an error that belongs to no field has the name `_general`. When the user sends too many messages, the name is `_rate_limit`.

Two different events share the name `lvt:error`. A capture listener on `document` sees both, so check `e.target`.

### When an update fails

When the client cannot apply an update, it asks the server for the full content of the page, without a reload of the browser. The answer is an update like any other, so [what survives an update](#what-survives-an-update) also survives here.

If this answer fails too, the page can show old values. Then the wrapper gets `lvt:error` with the code `update_failed`, and the browser's console has an error. The client asks again after the user's next action.

### What survives an update

The client keeps some browser state when a server update arrives.

| State | What the client does | When the server's value wins |
|---|---|---|
| Text in the focused input, the focused `<select>` | skips that element | it has no focus, and the server renders another value than last time |
| A checkbox the user changed | keeps the user's choice | the server renders another `checked` than last time, or the input has `lvt-on:click` |
| A radio group the user changed | keeps the user's choice | the same, but another `checked` counts only with `lvt-on:change` on the radio or around it |
| The file in a file input | keeps it when the update changes only `class`, `style`, `disabled`, `aria-invalid` or `aria-describedby` of the input | the update also changes another attribute of the input, or the record in its form. See below the table |
| An open `<dialog>` | keeps it open and updates its content | after it closes |
| An open popover | skips it | at the next update after it closes |
| An open `<datalist>` dropdown | holds the whole update until the input loses focus | at the next update after that |
| Classes and attributes from `lvt-el:` | puts them back after the update | nothing to do: once the server renders the same value, the server owns it again |

A checkbox with `lvt-on:click` sends its own toggle to the server, so the server's `checked` wins there. With `lvt-on:change` on the checkbox or an ancestor, the user's choice stays until the server renders a different `checked` than it did last time.

A radio group needs the server's state on every radio in the group. A change of one can uncheck a sibling the client already passed.

A file input becomes empty when an update changes it for what can be another record:

- The input gets another attribute than those in the table, such as another `id`, `name` or `aria-label`.
- The look of the input changes, and its form also gets another `id`, `name`, `action`, `data-*` attribute, button or value in a hidden field.

When the input itself does not change, it keeps its file, also if its form now shows another record. It also keeps the file when only its look changes and nothing in the form names the new record. So put the record in the `id` of the input, such as `id="photo-{{.ID}}"`. Then it is empty for the next record.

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

Each name stops before `:on:`, so `lvt-el:addClass:on:save:pending` reports as `lvt-el:addClass`. A name with `lvt-fx:` stays whole, because `lvt-fx:` takes no `:on:`.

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
| `lvt-no-intercept` | `lvt-form:no-intercept` or `lvt-nav:no-intercept` |
| `lvt-debounce` | `lvt-mod:debounce` |
| `lvt-form:action` | the `name` of the submit button or of the form |
| `lvt-fx:{effect}:on:{trigger}` | a class with `lvt-el:addClass:on:{trigger}`, or a [custom attribute](/guides/custom-attributes) |
| `lvt-mounted`, `lvt-updated`, `lvt-destroyed`, `lvt-scroll-away` | a [custom attribute](/guides/custom-attributes) |

`lvt-persist`, `lvt-form:emit-submitter` and `data-lvt-force-update` are gone, with no replacement. The census does not warn about the last two.