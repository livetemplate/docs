---
title: "Modal Dialog"
description: "Open a native dialog element with the Invoker Commands API — no inline JS — and keep it open on validation errors."
source_repo: "https://github.com/livetemplate/docs"
source_path: "examples/patterns/templates/navigation/modal-dialog.tmpl"
---

# Modal Dialog

A button opens a native `<dialog>` with a form. A valid save closes it, and an error keeps it open.

```embed-lvt path="/apps/ui-patterns/navigation/modal-dialog" upstream="http://localhost:9091" height="360px"
```

## Template

```html include="/examples/patterns/templates/navigation/modal-dialog.tmpl"
```

`command="show-modal"` and `commandfor` open the dialog with no script, as does the `#edit-dialog` link. [`AriaInvalid` and `ErrorTag`](/reference/error-handling#showing-errors) show each field's error.

<details class="more">
<summary>Why the dialog stays open on an error</summary>

The form posts through LiveTemplate. When the response reports success, the client closes the `<dialog>` around the form and resets the form. An error leaves the dialog open, and the re-render shows the messages inside it.

</details>

## Handler & state

```go include="/examples/patterns/handlers_navigation.go" region="modal-dialog"
```

```go include="/examples/patterns/state_navigation.go" region="modal-dialog-state"
```

`Save` returns the error from `BindAndValidate`, which carries the field messages. On success it sets a five-second flash.

## When to use

- A focused edit that overlays the page without a route change.
- The browser's own modal behaviour: backdrop, focus, `Escape`.

## Next steps

- [Confirm Dialog](/recipes/ui-patterns/navigation/confirm-dialog): a yes/no dialog before a destructive action.
- [Inline Validation](/recipes/ui-patterns/forms/inline-validation): the same field errors on a form in the page.
