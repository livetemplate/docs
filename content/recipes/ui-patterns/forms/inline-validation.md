---
title: "Inline Validation"
description: "Validate fields on the server as the user types, rendering errors inline."
source_repo: "https://github.com/livetemplate/docs"
source_path: "examples/patterns/templates/forms/inline-validation.tmpl"
---

# Inline Validation

The server checks the form against the rules in its own HTML and shows each error next to its field.

```embed-lvt path="/apps/ui-patterns/forms/inline-validation" upstream="http://localhost:9091" height="320px"
```

## Template

```html include="/examples/patterns/templates/forms/inline-validation.tmpl"
```

`required`, `type="email"` and `minlength` are plain HTML, and the browser checks them first. The server [reads the same attributes](/reference/error-handling#rules-from-html-attributes) from the template, so each rule is written once. `{{.lvt.AriaInvalid "email"}}` marks the field and `{{.lvt.ErrorTag "email"}}` prints its message.

## Handler & state

```go include="/examples/patterns/handlers_forms.go" region="inline-validation"
```

```go include="/examples/patterns/state_forms.go" region="inline-validation-state"
```

[`Change`](/reference/controller-pattern#live-input-with-change) stores the field being edited and returns its validation errors, so a message appears under that field as the user types. `Submit` validates the whole form.

A change carries one field, and `ValidateForm` checks them all. So `errorsForSentFields` drops the errors for fields the user hasn't reached yet.

## When to use

- Forms whose HTML rules the server has to enforce too, without a second copy of them in Go.

## Next steps

- [Resetting and keeping form input](/recipes/ui-patterns/forms/form-reset): what happens to the fields after a submit that passes.
- [Skip validation with formnovalidate](/recipes/formnovalidate): a "save draft" button that skips the rules.
- [Live Preview](/recipes/ui-patterns/realtime/live-preview): `Change` used to render what the user types.
