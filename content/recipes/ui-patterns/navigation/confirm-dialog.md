---
title: "Confirm Dialog"
description: "Gate a destructive row action behind a native dialog element confirmation: CSP-friendly, no inline JS."
---

# Confirm Dialog

```embed-lvt path="/apps/ui-patterns/navigation/confirm-dialog" upstream="http://localhost:9091" height="360px"
```

## Template

```html include="/examples/patterns/templates/navigation/confirm-dialog.tmpl"
```

The dialogs sit after the table: a `<dialog>` inside `<tbody>` is invalid HTML.

<details class="more">
<summary>Why there is no inline JavaScript</summary>

An `onclick="return confirm(…)"` handler is inline script, and a strict Content-Security-Policy blocks it.
</details>

## Handler & state

```go include="/examples/patterns/handlers_navigation.go" region="confirm-dialog"
```

```go include="/examples/patterns/state_navigation.go" region="confirm-dialog-state"
```

## When to use

- A destructive action that cannot be undone.

## Next steps

- [Modal Dialog](/recipes/ui-patterns/navigation/modal-dialog): a dialog that holds a full form.
- [Delete Row](/recipes/ui-patterns/lists/delete-row): the delete, without the dialog.
