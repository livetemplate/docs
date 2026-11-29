---
title: "Highlight on Change"
description: "Flash a temporary background on any element whose subtree a render touched, using lvt-fx:highlight."
source_repo: "https://github.com/livetemplate/docs"
source_path: "examples/patterns/templates/feedback/highlight.tmpl"
---

# Highlight on Change

Add `lvt-fx:highlight="flash"` to an element and its background flashes whenever a render updates it.

```embed-lvt path="/apps/ui-patterns/feedback/highlight" upstream="http://localhost:9091" height="340px"
```

## Template

```html include="/examples/patterns/templates/feedback/highlight.tmpl"
```

Both blocks show the same counter, so both flash: the effect belongs to the element, not the value.

<details class="more">
<summary>Changing the colour and duration</summary>

Set `--lvt-highlight-duration` (default 500ms) and `--lvt-highlight-color` (default amber `#ffc107`) in CSS. An element already mid-flash ignores a second trigger.

</details>

## Handler & state

```go include="/examples/patterns/handlers_feedback.go" region="highlight"
```

```go include="/examples/patterns/state_feedback.go" region="highlight-state"
```

`Increment` bumps the counter. The highlight runs in the browser.

## When to use

- Values that just changed: prices, counts, statuses.
- Updates from other users or the server, where the viewer needs a cue that something moved.

## Next steps

- [Animations](/recipes/ui-patterns/feedback/animations) — an effect for elements that appear, not change.
- [Scrolling and motion](/guides/progressive-complexity#scrolling-and-motion) — run the highlight on one action or on a click.
