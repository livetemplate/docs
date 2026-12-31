---
title: "Live Preview"
description: "Render a real-time preview as the user types, using the auto-bound Change() method."
---

# Live Preview

Update a preview as the user types, and save the value only when they click Save.

```embed-lvt path="/apps/ui-patterns/realtime/live-preview" upstream="http://localhost:9091" height="400px"
```

## Template

```html include="/examples/patterns/templates/realtime/live-preview.tmpl"
```

The controller has a [`Change` method](/reference/controller-pattern#live-input-with-change), which gets each edit 300ms after typing stops.

## Handler & state

```go include="/examples/patterns/handlers_realtime.go" region="live-preview"
```

```go include="/examples/patterns/state_realtime.go" region="live-preview-state"
```

`Input` carries [`lvt:"persist"`](/guides/sessions#fields-that-survive-a-reload).

<details class="more">
<summary>Why Change never writes Input</summary>

`Input` is the saved value, so only Save writes it. To save while the user types, see [Autosave](/recipes/ui-patterns/forms/autosave). Set `lvt-mod:debounce="<ms>"` on the input to change the 300ms wait.

</details>

## When to use

- A preview of formatted output: Markdown, a slug, a computed total.
- Feedback on every keystroke, with a save only on Submit.

## Next steps

- [Reconnection Recovery](/recipes/ui-patterns/realtime/reconnection): what `lvt:"persist"` keeps across a reload.
- [Active Search](/recipes/ui-patterns/search/active-search): `Change` running a query on each keystroke.
