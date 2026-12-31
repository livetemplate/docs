---
title: "Highlight on Change"
description: "Flash the background of an element when an update changes something in it, with lvt-fx:highlight."
---

# Highlight on Change

Add `lvt-fx:highlight="flash"` to an element and its background flashes when an update changes something in it.

```embed-lvt path="/apps/ui-patterns/feedback/highlight" upstream="http://localhost:9091" height="340px"
```

## Template

```html include="/examples/patterns/templates/feedback/highlight.tmpl"
```

The effect belongs to the element, not the value.

<details class="more">
<summary>Changing the colour and duration</summary>

Set `--lvt-highlight-duration` (default 500ms) and `--lvt-highlight-color` (default amber `#ffc107`) in CSS. An element already mid-flash ignores a second trigger.

</details>

## Handler & state

```go include="/examples/patterns/handlers_feedback.go" region="highlight"
```

```go include="/examples/patterns/state_feedback.go" region="highlight-state"
```

## When to use

- Values that changed recently: prices, counts, statuses.
- Updates from other users or the server, where the viewer needs a cue that something moved.

## Next steps

- [Animations](/recipes/ui-patterns/feedback/animations): an effect for elements that appear, not change.
- [Scrolling and motion](/guides/progressive-complexity#scrolling-and-motion): follow new rows in a list that scrolls.
