---
title: "Keyboard Shortcuts"
description: "Bind global keys to server actions with lvt-on:window:keydown and an lvt-key filter."
source_repo: "https://github.com/livetemplate/docs"
source_path: "examples/patterns/templates/navigation/keyboard-shortcuts.tmpl"
---

# Keyboard Shortcuts

Press `/` to open a command panel and `Escape` to close it. Each key calls a server action.

```embed-lvt path="/apps/ui-patterns/navigation/keyboard-shortcuts" upstream="http://localhost:9091" height="360px"
```

## Template

```html include="/examples/patterns/templates/navigation/keyboard-shortcuts.tmpl"
```

`lvt-on:window:keydown` listens on the window, and `lvt-key` filters to one key. The `<article>` binds only the key that does something in the current state.

## Handler & state

```go include="/examples/patterns/handlers_navigation.go" region="keyboard-shortcuts"
```

```go include="/examples/patterns/state_navigation.go" region="keyboard-shortcuts-state"
```

`Open` and `Close` flip `PanelOpen` and log each change. The buttons call the same actions.

## When to use

- A command palette or shortcut that works anywhere on the page.

## Next steps

- [Modal Dialog](/recipes/ui-patterns/navigation/modal-dialog): open a dialog with a form.
- [Events a form doesn't send](/guides/progressive-complexity#events-a-form-doesnt-send): the other `lvt-on:` events, and how to skip a shortcut while the user types.
