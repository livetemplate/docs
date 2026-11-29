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

`required`, `type="email"` and `minlength` are plain HTML, and the browser checks them first. The server reads the same attributes from the template, so each rule is written once. `{{.lvt.AriaInvalid "email"}}` marks the field and `{{.lvt.ErrorTag "email"}}` prints its message.

## Handler & state

```go include="/examples/patterns/handlers_forms.go" region="inline-validation"
```

```go include="/examples/patterns/state_forms.go" region="inline-validation-state"
```

`Change` stores the field being edited and returns its validation errors, so a message appears under that field as the user types. A change carries only one field, so `errorsForSentFields` drops the errors for fields the user hasn't reached yet. `Submit` validates the whole form.

<details class="more">
<summary>Where the rules come from</summary>

`ValidateForm` checks the submitted data against a schema the library extracts from the template's form attributes. It merges every form in a template into one schema, so a template with several forms needs `BindAndValidate` instead.

</details>

## When to use

- Forms whose HTML rules the server has to enforce too, without a second copy of them in Go.
