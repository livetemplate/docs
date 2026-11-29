---
title: "Confirm Dialog"
description: "Gate a destructive row action behind a native dialog element confirmation — CSP-friendly, no inline JS."
source_repo: "https://github.com/livetemplate/docs"
source_path: "examples/patterns/templates/navigation/confirm-dialog.tmpl"
---

# Confirm Dialog

Each Delete button opens its own native `<dialog>` to confirm the delete.

```embed-lvt path="/apps/ui-patterns/navigation/confirm-dialog" upstream="http://localhost:9091" height="360px"
```

## Template

```html include="/examples/patterns/templates/navigation/confirm-dialog.tmpl"
```

Each row's dialog has the id `confirm-{{.ID}}`, which a hash link can open. The dialogs sit after the table: a `<dialog>` inside `<tbody>` is invalid HTML. The confirm button's `value="{{.ID}}"` names the row.

<details class="more">
<summary>Why there's no inline JavaScript</summary>

An `onclick="return confirm(…)"` handler is inline script, and a strict Content-Security-Policy blocks it. The `command` and `commandfor` attributes are plain HTML, so the page works under that policy.

</details>

## Handler & state

```go include="/examples/patterns/handlers_navigation.go" region="confirm-dialog"
```

```go include="/examples/patterns/state_navigation.go" region="confirm-dialog-state"
```

`Delete` reads the row's id from the [button's `value`](/guides/standard-html-reactivity#a-button-calls-a-method). An unknown id removes nothing.

## When to use

- A destructive action that can't be undone.

## Next steps

- [Modal Dialog](/recipes/ui-patterns/navigation/modal-dialog): a dialog that holds a full form.
- [Delete Row](/recipes/ui-patterns/lists/delete-row): the delete, without the dialog.
