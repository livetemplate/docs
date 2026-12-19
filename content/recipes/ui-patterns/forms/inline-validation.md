---
title: "Inline Validation"
description: "Validate fields on the server as the user types, rendering errors inline."
---

# Inline Validation

The server checks the form against the rules in its own HTML and shows each error next to its field.

```embed-lvt path="/apps/ui-patterns/forms/inline-validation" upstream="http://localhost:9091" height="320px"
```

## Template

```html include="/examples/patterns/templates/forms/inline-validation.tmpl"
```

The browser checks the plain HTML rules first. The server [reads the same attributes](/reference/error-handling#rules-from-html-attributes) from the template, so you write each rule once.

## Handler & state

```go include="/examples/patterns/handlers_forms.go" region="inline-validation"
```

```go include="/examples/patterns/state_forms.go" region="inline-validation-state"
```

[`Change`](/reference/controller-pattern#live-input-with-change) returns the errors for the field being edited, so a message appears under that field as the user types.

## When to use

- Forms whose HTML rules the server has to enforce too, without a second copy of them in Go.

## Next steps

- [Resetting and keeping form input](/recipes/ui-patterns/forms/form-reset): what happens to the fields after a submit that passes.
- [Skip validation with formnovalidate](/recipes/formnovalidate): a "save draft" button that skips the rules.
- [Live Preview](/recipes/ui-patterns/realtime/live-preview): `Change` renders what the user types.
