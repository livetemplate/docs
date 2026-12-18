---
title: "When HTML isn't enough"
description: "Use plain HTML until it can't express a behaviour, then add one lvt-* attribute to that element: which family does what, with one example each."
---

# When HTML isn't enough

Decide when an element needs an `lvt-*` attribute, and which one. Forms, buttons, links and dialogs need none. An attribute adds what HTML has no word for: a debounce, a key filter, a class while the server works, a list that follows new rows.

## Plain HTML or an attribute

```mermaid
%%{init: {"theme": "base", "themeVariables": {"primaryColor": "#FFFFFF", "primaryBorderColor": "#CED6DF", "primaryTextColor": "#0F1A2B", "lineColor": "#5A6472", "fontFamily": "Go, sans-serif", "fontSize": "15px"}}}%%
flowchart TD
    start(["New interaction"]) e1@--> q1{"Does a click, a submit<br/>or a link start it?"}
    q1 e2@-->|Yes| a1["A button, form or link.<br/>No attribute."]
    q1 e3@-->|No| q2{"What starts it?"}
    q2 e4@-->|Typing| a2["Change(), or lvt-on:input<br/>with lvt-mod:debounce"]
    q2 e5@-->|A key| a3["lvt-on:window:keydown<br/>with lvt-key"]
    q2 e6@-->|Scrolling| a4["lvt-scroll-sentinel"]
    a1 e7@--> q3{"Should something change<br/>before the server answers?"}
    q3 e8@-->|Yes| a5["A fieldset, or<br/>lvt-el:*:on:pending"]
    q3 e9@-->|No| q4{"Should new content scroll,<br/>flash or fade in?"}
    q4 e10@-->|Yes| a6["lvt-fx:scroll, highlight<br/>or animate"]
    q4 e11@-->|No| a7["Nothing to add"]
    e1@{ animate: true }
    e2@{ animate: true }
    e3@{ animate: true }
    e4@{ animate: true }
    e5@{ animate: true }
    e6@{ animate: true }
    e7@{ animate: true }
    e8@{ animate: true }
    e9@{ animate: true }
    e10@{ animate: true }
    e11@{ animate: true }
    classDef you fill:#FDE3EC,stroke:#CE3262,stroke-width:2px,color:#0F1A2B
    classDef seen fill:#DDF5E6,stroke:#1F9D63,stroke-width:2px,color:#0F1A2B
    class start,q1,q2,q3,q4 you
    class a1,a2,a3,a4,a5,a6,a7 seen
```

Start with HTML. When a path ends at an attribute, put it on that element only, not on the page.

<details class="more">
<summary>Why each attribute has a cost</summary>

Every attribute is a little JavaScript in the user's browser: something that can fail, race or pile up. And none of them works without JavaScript, where a form still does. So the attributes work per element, never as a page-wide mode. A page can be almost all HTML with one `<input lvt-on:input>` for live search, and that is fine.

</details>

## What plain HTML already does

| You write | What happens |
|---|---|
| `<button name="save">` in a form, or on its own | `Save` runs. [Forms and actions](/guides/standard-html-reactivity) explains the routing. |
| `required`, `minlength`, `pattern` on an input | `ctx.ValidateForm()` checks the same rules on the server ([Validation and errors](/reference/error-handling)). |
| `<button command="show-modal" commandfor="edit">` | The `<dialog>` opens, in browsers without the Invoker Commands API too. A form inside it closes it when the action succeeds. |
| `<a href="/todos">` inside the app | The client fetches the page and patches it in. Links to another origin, with a `target` or with `download` load normally ([Navigation](/reference/navigate)). |
| A `<fieldset>` inside a form | While the action runs, the client disables the fieldset and sets `aria-busy="true"` on the form. Style that. |
| A form whose action succeeds | The form resets. |
| A `Change()` method on the controller | Inputs whose value comes from the template send `change` as the user types, debounced 300 ms ([Controller and state](/reference/controller-pattern)). |
| A `details` element, or `onsubmit="return confirm(…)"` | The browser does it. |

So a todo app, a settings page or a sign-up flow usually needs no attribute.

## The attribute families

| Family | For | Example |
|---|---|---|
| `lvt-on:`, `lvt-key` | an event that isn't a click or a submit | `lvt-on:window:keydown="close" lvt-key="Escape"` |
| `lvt-mod:` | how often that event fires | `lvt-mod:debounce="300"` |
| `lvt-el:` | a class or attribute change on an action's lifecycle | `lvt-el:addClass:on:save:pending="busy"` |
| `lvt-fx:` | scrolling, highlighting and animating after an update | `lvt-fx:scroll="bottom-sticky"` |
| `lvt-form:`, `lvt-nav:` | changing what a form or link does by default | `lvt-form:preserve` |
| `lvt-scroll-sentinel`, `lvt-scroll-away` | infinite scroll and a scroll-to-bottom button | `<div lvt-scroll-sentinel>` |
| `lvt-ignore`, `lvt-ignore-attrs` | parts of the page an update must not touch | `<div lvt-ignore>` |

### Events a form doesn't send

```html
<input name="query" lvt-on:input="search" lvt-mod:debounce="300">

<div lvt-on:window:keydown="closeModal" lvt-key="Escape">…</div>
```

`lvt-on:{event}` sends the named action when the event fires. `lvt-on:window:{event}` listens on the window, and `lvt-key` keeps only the keys it names.

`lvt-mod:debounce` waits until the user stops typing. `lvt-mod:throttle` fires at most once per interval, which suits scroll and `dragover`. `lvt-mod:skip-when-typing` stops a window shortcut while the user types in a field.

A click needs none of this. Use a `<button name>`, which inside a form works without JavaScript too.

<details class="more">
<summary>Change() or lvt-on:input</summary>

`Change()` covers every input with a template value and sends one `change` action. Set `lvt-debounce="500"` on an input to change its delay; `lvt-mod:debounce` doesn't apply there. Use `lvt-on:input` when one input should call its own action, at its own rate.

</details>

### Feedback while an action runs

```html
<form method="POST">
    <button name="save"
        lvt-el:addClass:on:save:pending="busy"
        lvt-el:removeClass:on:save:done="busy">
        Save
    </button>
</form>
```

These fire for a form submit, so the button sits in a form. `pending` fires on the submit, before the server gets the message. `success`, `error` and `done` follow the response. The methods are `addClass`, `removeClass`, `toggleClass`, `setAttr`, `toggleAttr` and `reset`.

Name the action in the attribute. Without it, `lvt-el:addClass:on:pending` reacts to every action on the page. The browser lowercases attribute names, so a scoped attribute only matches a lowercase action name such as `save` or `save-draft`, never `saveDraft`.

<details class="more">
<summary>Which loading state to pick</summary>

| You want | Use |
|---|---|
| Grey out the form | A `<fieldset>`: no attribute, no Go |
| A spinner or new text on one button | `lvt-el:*:on:{action}:pending` |
| Loading the server knows about, so it can refuse a second click | A `Loading` field, cleared by [`Async`](/recipes/server-push) when the work ends |
| The same, after a reconnect | That field with an `lvt:"persist"` tag ([Sessions](/guides/sessions)) |
| The same, in the user's other tabs too | That field with an `lvt:"persist,sync"` tag ([Sessions](/guides/sessions#fields-that-follow-the-other-tabs)) |

The `lvt-el` state lives in one browser tab. A patch from the server doesn't wipe it, because the client puts the classes back after each update. But no other tab sees it, and the server can't read it.

</details>

### Scrolling and motion

```html
<div class="chat" lvt-fx:scroll="bottom-sticky" style="--lvt-scroll-threshold: 80">
    {{range .Messages}}<p data-key="{{.ID}}" lvt-fx:animate="fade">{{.Text}}</p>{{end}}
</div>
```

`bottom-sticky` follows new rows while the user is near the bottom and stays put once they scroll up. `lvt-fx:animate` fades each new row in once.

Without `:on:`, scroll and highlight run after every update. `lvt-fx:highlight:on:save:success` runs when one action succeeds, and `lvt-fx:highlight:on:click` on a DOM event, with no server round trip.

### Forms and links

```html
<form method="POST" lvt-form:preserve>
    <input name="note">
    <button name="save" lvt-form:disable-with="Saving…">Save</button>
</form>

<a href="/export.csv" lvt-nav:no-intercept>Export</a>
```

`lvt-form:preserve` keeps the inputs after a successful action. `lvt-form:disable-with` disables the button and swaps its text until the response arrives. `lvt-nav:no-intercept` and `lvt-form:no-intercept` hand a link or a form back to the browser.

### Parts the server must not touch

```html
<div id="map" lvt-ignore></div>
<details lvt-ignore-attrs>…</details>
```

`lvt-ignore` skips the element and everything inside it, for a map or an editor another script draws. `lvt-ignore-attrs` keeps the element's attributes as the user left them and still updates its children.

<details class="more">
<summary>Less common attributes</summary>

- `lvt-autofocus` focuses an element when it first appears, and not again on later updates.
- `lvt-focus-trap` keeps <kbd>Tab</kbd> inside an element.
- `lvt-mounted`, `lvt-updated` and `lvt-destroyed` run a line of JavaScript when the client adds, patches or removes the element. A custom attribute is usually the better home for that code.
- `lvt-scroll-away="bottom"` with `data-lvt-target="#log"` shows a button only while the user has scrolled `#log` away from its bottom.

</details>

## Next steps

- [Custom attributes](/guides/custom-attributes) — write your own `lvt-x:*` attribute when no family fits.
- [Transports and no JavaScript](/recipes/progressive-enhancement/) — what still works when the attributes can't.

## Recipes and patterns

- [Active Search](/recipes/ui-patterns/search/active-search) — search as you type, with a debounce.
- [Loading more rows](/recipes/ui-patterns/lists/pagination) — load more when the list reaches its end.
- [Keyboard Shortcuts](/recipes/ui-patterns/navigation/keyboard-shortcuts) — a key press runs an action.
- [Loading States](/recipes/ui-patterns/feedback/loading-states) — feedback while an action runs.
- [Animations](/recipes/ui-patterns/feedback/animations) — a one-shot animation on a newly added element.

## Reference

- [Client Attributes](/reference/client-attributes) — every attribute, value and trigger.
