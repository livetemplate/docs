---
title: "Animations"
description: "Play a one-shot entry animation on freshly added elements with lvt-fx:animate — fade, slide, or scale, no JavaScript."
source_repo: "https://github.com/livetemplate/docs"
source_path: "examples/patterns/templates/feedback/animations.tmpl"
---

# Animations

Add `lvt-fx:animate="fade"`, `"slide"` or `"scale"` to an element and it plays that effect once, when it first appears.

```embed-lvt path="/apps/ui-patterns/feedback/animations" upstream="http://localhost:9091" height="340px"
```

## Template

```html include="/examples/patterns/templates/feedback/animations.tmpl"
```

Each row carries a stable [`data-key`](/getting-started/mental-model#lists-and-keys), so later renders keep the old rows. An element animates once, so only the new row moves.

Set `--lvt-animate-duration` (default 500ms) in CSS to change the timing.

## Handler & state

```go include="/examples/patterns/handlers_feedback.go" region="animations"
```

```go include="/examples/patterns/state_feedback.go" region="animations-state"
```

`Add` records the chosen mode and appends one item.

## When to use

- A new row, card or notification the eye should catch.

## Next steps

- [Highlight on Change](/recipes/ui-patterns/feedback/highlight) — a flash for elements that change, not appear.
- [Scrolling and motion](/guides/progressive-complexity#scrolling-and-motion) — the other `lvt-fx:` effects.
