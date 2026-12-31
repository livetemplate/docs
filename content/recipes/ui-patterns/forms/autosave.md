---
title: "Autosave"
description: "A form that saves while the user types, and which fields it leaves out."
---

# Autosave

Type a name, then type in the three secret fields. Only the name and the plan go to `Change` while you type.

```embed-lvt path="/apps/ui-patterns/forms/autosave" upstream="http://localhost:9091" height="620px"
```

## Template

```html include="/examples/patterns/templates/forms/autosave.tmpl"
```

The form gives each field to the server at a different time:

| Field | In `Change` | At the submit |
|---|---|---|
| Name, plan | yes | yes |
| Password: `type="password"` | no | yes |
| Card number: `autocomplete="cc-number"` | no | yes |
| Passport number: `data-lvt-redact` | no | no, the server gets a placeholder |

`lvt-form:preserve` keeps the text in the fields after the submit.

## Handler & state

```go include="/examples/patterns/handlers_forms.go" region="autosave"
```

```go include="/examples/patterns/state_forms.go" region="autosave-state"
```

`Name` and `Plan` have `lvt:"persist"`, so the saved text is there after a reload. The answer to `Change` does not move the cursor.

`Change` gets one field in each call, so it asks with `ctx.Has` which one it is. `GetString` gives an empty text for the placeholder of a redacted field.

A plain text field with a secret in it does go to `Change`. [Keep secrets out of Change](/reference/controller-pattern#keep-secrets-out-of-change) says how to mark a PIN, a token or a password that the page shows.

## When to use

- Drafts, settings and profile forms that save without a button.
- Forms with a secret field next to fields that save themselves.

## Next steps

- [Live Preview](/recipes/ui-patterns/realtime/live-preview): show the result while the user types.
- [Inline Validation](/recipes/ui-patterns/forms/inline-validation): check a field while the user types.
