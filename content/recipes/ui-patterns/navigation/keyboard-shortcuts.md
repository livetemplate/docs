---
title: "Keyboard Shortcuts"
description: "Bind global keys to server actions with lvt-on:window:keydown and an lvt-key filter."
---

# Keyboard Shortcuts

Each key calls a server action.

```embed-lvt path="/apps/ui-patterns/navigation/keyboard-shortcuts" upstream="http://localhost:9091" height="360px"
```

## Template

```html include="/examples/patterns/templates/navigation/keyboard-shortcuts.tmpl"
```

## Handler & state

```go include="/examples/patterns/handlers_navigation.go" region="keyboard-shortcuts"
```

```go include="/examples/patterns/state_navigation.go" region="keyboard-shortcuts-state"
```

## When to use

- A command palette or shortcut that works anywhere on the page.

## Next steps

- [Modal Dialog](/recipes/ui-patterns/navigation/modal-dialog): open a dialog with a form.
- [Events a form does not send](/guides/progressive-complexity#events-a-form-does-not-send): the other `lvt-on:` events, and how to skip a shortcut while the user types.
