---
title: "Resetting and keeping form input"
description: "A form clears itself after a successful submit. lvt-form:preserve keeps what the user typed and picked."
---

# Resetting and keeping form input

A form clears itself after a successful submit, unless it is told to keep its input.

```embed-lvt path="/apps/ui-patterns/forms/reset-input" upstream="http://localhost:9091" height="300px"
```

```embed-lvt path="/apps/ui-patterns/forms/preserve-inputs" upstream="http://localhost:9091" height="360px"
```

Pick a file and submit this one.

## Template

```html include="/examples/patterns/templates/forms/reset-input.tmpl"
```

```html include="/examples/patterns/templates/forms/preserve-inputs.tmpl"
```

`lvt-form:preserve` on the `<form>` skips that reset. The file is the field that needs it most. A template can render a name back with `value="{{.Name}}"`, but nothing it renders can put a file back into an input.

## Handler & state

```go include="/examples/patterns/handlers_forms.go" region="reset-input"
```

```go include="/examples/patterns/state_forms.go" region="reset-input-state"
```

```go include="/examples/patterns/handlers_forms.go" region="preserve-inputs"
```

```go include="/examples/patterns/state_forms.go" region="preserve-inputs-state"
```

A failed validation never resets a form, with or without the attribute.

## When to use

- Leave the reset on for inputs that add to a list: chat, comments, tags.
- Add `lvt-form:preserve` to a form the user submits more than once with the same values, a file included.

## Next steps

- [File Upload](/recipes/ui-patterns/forms/file-upload): two upload forms that keep the chosen file.
- [Inline Validation](/recipes/ui-patterns/forms/inline-validation): errors next to each field.
- [Avatar Upload](/recipes/apps/avatar-upload): a profile form that keeps its fields after a save.
