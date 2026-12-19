---
title: "Modal Dialog"
description: "Open a native dialog element with the Invoker Commands API (no inline JS) and keep it open on validation errors."
---

# Modal Dialog

A button opens a native `<dialog>` with a form.
```embed-lvt path="/apps/ui-patterns/navigation/modal-dialog" upstream="http://localhost:9091" height="360px"
```

## Template

```html include="/examples/patterns/templates/navigation/modal-dialog.tmpl"
```

`command="show-modal"` and `commandfor` open the dialog with no script. Field errors use the [error helpers](/reference/error-handling#showing-errors).

## Handler & state

```go include="/examples/patterns/handlers_navigation.go" region="modal-dialog"
```

```go include="/examples/patterns/state_navigation.go" region="modal-dialog-state"
```

## When to use

- A focused edit that overlays the page without a route change.
- The browser's own modal behaviour: backdrop, focus, `Escape`.

## Next steps

- [Confirm Dialog](/recipes/ui-patterns/navigation/confirm-dialog): a yes/no dialog before a destructive action.
- [Inline Validation](/recipes/ui-patterns/forms/inline-validation): the same field errors on a form in the page.
