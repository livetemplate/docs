---
title: "Validation and errors"
description: "Check a form on the server with ValidateForm or BindAndValidate, return field errors from an action, show each one next to its input, and tell the user what happened with a flash message."
---

# Validation and errors

Check a form on the server, show each error next to its field, and tell the user what happened with a flash message.

## Try it

```embed-lvt path="/apps/greet-validate/" upstream="http://localhost:9091" height="260px"
```

```html include="/examples/greet-validate/greet.tmpl" lines="13-17"
```

```go include="/examples/greet-validate/greet.go" lines="31-41"
```

Type `admin` and press the button. `required` is one rule, and `ctx.ValidateForm()` checks it again on the server. Refusing `admin` is a rule HTML can't say, so the action returns it with `NewFieldError`. `ErrorTag` and `AriaInvalid` put the message by the input.

```mermaid
%%{init: {"theme": "base", "themeVariables": {"primaryColor": "#FFFFFF", "primaryBorderColor": "#CED6DF", "primaryTextColor": "#0F1A2B", "lineColor": "#5A6472", "fontFamily": "Go, sans-serif", "fontSize": "15px"}}}%%
flowchart TD
    send["Submit the name admin"] e1@--> check["ValidateForm passes"]
    check e2@--> err["Greet returns a field error"]
    err e3@--> keep["State stays as it was"]
    keep e4@--> seen["Message shows under the input"]
    e1@{ animate: true }
    e2@{ animate: true }
    e3@{ animate: true }
    e4@{ animate: true }
    classDef browser fill:#DDF4FB,stroke:#00ADD8,stroke-width:2px,color:#0F1A2B
    classDef server fill:#FFF4B8,stroke:#C79A00,stroke-width:2px,color:#0F1A2B
    classDef result fill:#DDF5E6,stroke:#1F9D63,stroke-width:2px,color:#0F1A2B
    class send browser
    class check,err,keep server
    class seen result
```

Leave the field empty and the browser stops the submit itself. But a request can skip the browser, with JavaScript off or sent directly, so `ValidateForm` checks `required` on the server too.

## Rules from HTML attributes

```html
<input type="email" name="email" required maxlength="100">
<input type="number" name="age" min="18" max="120">
<input name="code" pattern="[A-Z]{3}">
```

```go
if err := ctx.ValidateForm(); err != nil {
    return state, err
}
```

`ValidateForm` reads the rules from the template's inputs: `required`, `minlength`, `maxlength`, `min`, `max`, `pattern`, and `type="email"` or `type="url"`. Messages use the input's name: "email is required", "age must be at least 18". You wire nothing up; the library extracts the rules when it parses the template.

<details class="more">
<summary>Shared schemas, key names, numbers and formnovalidate</summary>

- **One schema per template.** The server merges the rules of every form in a template, so a page with a login form and a search form validates both against each. Use [`BindAndValidate`](#rules-from-struct-tags) on such pages.
- **Error keys are snake_case.** `name="Email"` reports under `email`. Name inputs in lowercase and the keys match.
- **`type="number"` checks nothing.** `min` and `max` compare only a value that parses as a number, so `abc` passes both. Check the number in Go when it matters.
- **`formnovalidate` skips it.** A submit button with `formnovalidate` skips `ValidateForm` for that press, which suits a "save draft" button ([formnovalidate](/recipes/formnovalidate)). The browser decides that, so enforce the rules that matter some other way too.

</details>

## Rules from struct tags

```go
var validate = validator.New() // github.com/go-playground/validator/v10

type SignupInput struct {
    Username    string `json:"username" validate:"required,min=3,max=20,alphanum"`
    Email       string `json:"email" validate:"required,email"`
    PhoneNumber string `json:"phone_number" validate:"required"`
}

func (c *AuthController) Signup(state AuthState, ctx *livetemplate.Context) (AuthState, error) {
    var input SignupInput
    if err := ctx.BindAndValidate(&input, validate); err != nil {
        return state, err
    }
    // input is valid
    return state, nil
}
```

`BindAndValidate` fills the struct from the form and runs [validator](https://pkg.go.dev/github.com/go-playground/validator/v10) tags on it. It matches fields by their `json` tag, so `phone_number` fills `PhoneNumber`, and it converts each value to the field's type. Each failure becomes a field error keyed by the snake_case field name, `phone_number`, with a message such as "Phone Number is required". Use it when a rule is more than HTML can say, or when a template has several forms.

## Errors an action returns

```go
// One field
return state, livetemplate.NewFieldError("username", errors.New("username already taken"))

// Several fields
var errs livetemplate.MultiError
errs = append(errs, livetemplate.NewFieldError("email", errors.New("invalid email")))
errs = append(errs, livetemplate.NewFieldError("password", errors.New("at least 8 characters")))
return state, errs

// Not about a field
return state, fmt.Errorf("save failed: %w", err)
```

A `FieldError` lands under its field. A `MultiError` lands one entry per field. Any other error lands under `_general`, so show it with `{{.lvt.ErrorTag "_general"}}`.

An error whose type is a map from field name to error also lands one entry per field, sorted by field name. Validation libraries return this shape, for example `validation.Errors` from ozzo-validation, which the `app.Save` of PocketBase returns. So an action can return such an error as it is:

```go
return state, c.app.Save(rec) // a blank title shows under the title input
```

This works through `%w` wrapping and `errors.Join`, and in an `errors.Join` the first map wins. The field errors replace the whole error, so a wrapping message such as `save task:` goes to the debug log and not to the page. Each message is the `Error()` text of its entry, so a nested map gives one message for its top-level field. It applies to actions. An error from `Mount` works as before. It needs livetemplate v0.29.0 or later.

The catch: when an action returns an error, the server drops the state it returns and the session keeps the state from before. So a half-finished change never sticks. A flash the action set before failing still shows.

## Showing errors

```html
<input type="email" name="email" {{.lvt.AriaInvalid "email"}}>
{{.lvt.ErrorTag "email"}}

<button {{.lvt.AriaDisabled "email" "name"}}>Save</button>

{{if .lvt.HasAnyError}}
  <ul>
    {{range $field, $msg := .lvt.AllErrors}}<li>{{$msg}}</li>{{end}}
  </ul>
{{end}}
```

| Helper | Gives |
|---|---|
| `.lvt.ErrorTag "f"` | `<small>message</small>`, or nothing |
| `.lvt.AriaInvalid "f"` | `aria-invalid="true"`, or nothing |
| `.lvt.AriaDisabled "f" "g"` | `aria-disabled="true"` if any listed field has an error |
| `.lvt.Error "f"` | the message as a string |
| `.lvt.HasError "f"` | `true` if the field has an error |
| `.lvt.HasAnyError` | `true` if any field has an error |
| `.lvt.AllErrors` | every field error, as a map |

Use `ErrorTag` and `AriaInvalid` first. Reach for `HasError` and `Error` when the markup around the message needs to change, such as a class on a wrapper.

<details class="more">
<summary>AriaInvalid, AriaDisabled and the browser events</summary>

Put `AriaInvalid` in the template. A response over plain HTTP adds `aria-invalid` on its own as a fallback, but a WebSocket update doesn't, so the attribute comes only from the template there.

`AriaDisabled` goes on something else, such as the submit button, never the field with the error, which the user still has to fix. It tells assistive technology the button is unavailable but doesn't stop a click. Add `disabled` for that.

Each response also fires an `lvt:error` or `lvt:success` event on the form, with the field errors in `event.detail.errors`. Use it to focus the first invalid field ([client attributes](/reference/client-attributes)).

</details>

## Flash messages

```go
func (c *ProfileController) Update(state ProfileState, ctx *livetemplate.Context) (ProfileState, error) {
    if err := c.DB.UpdateProfile(ctx, ctx.GetString("name")); err != nil {
        return state, err
    }
    ctx.SetFlash("success", "Profile saved", livetemplate.FlashExpiry(5*time.Second))
    return state, nil
}
```

```html
{{.lvt.FlashTag "success"}}
{{.lvt.FlashTag "error"}}
```

A flash is a message about the page, not a field: "Saved", "Connection lost". `FlashTag` renders it as an `<output>` with `role="status"`, or `role="alert"` for the `error` key, and renders nothing when the key is unset. The [flash message pattern](/recipes/ui-patterns/feedback/flash-messages) has it running.

| | Flash | Field error |
|---|---|---|
| Set by | `ctx.SetFlash(key, msg)` | returning an error |
| Marks the response failed | No | Yes |
| Read with | `.lvt.Flash "key"` | `.lvt.Error "field"` |
| Lasts | until cleared or expired, on a WebSocket | until the next action |

Over a WebSocket a flash stays until `ctx.ClearFlash(key)` or `ctx.ClearAllFlash()` removes it, or until `FlashExpiry` runs out. Over HTTP each request starts empty, so a flash shows once ([Transports and no JavaScript](/recipes/progressive-enhancement/)). The [lifecycle](#flash-message-lifecycle) in the appendix has the rest.

## Next steps

- [Transports and no JavaScript](/recipes/progressive-enhancement/) — how errors and flash behave without JavaScript.

## Recipes and patterns

- [Inline Validation](/recipes/ui-patterns/forms/inline-validation) — check each field as the user types.
- [Flash Messages](/recipes/ui-patterns/feedback/flash-messages) — toasts that set, expire and dismiss.
- [Skip validation with `formnovalidate`](/recipes/formnovalidate) — a draft button that skips validation.

## Reference

- [Error types](/reference/api#error-types) — `FieldError`, `MultiError` and the sentinel errors.
- [Flash methods](/reference/api#flash-messages) — every flash method on `ctx`.

## Appendix

### Flash helpers

| Helper | Gives |
|---|---|
| `.lvt.FlashTag "key"` | the message in an `<output>` with an ARIA role, or nothing |
| `.lvt.Flash "key"` | the message as a string |
| `.lvt.HasFlash "key"` | `true` if the key is set |
| `.lvt.HasAnyFlash` | `true` if any key is set |
| `.lvt.AllFlash` | every flash, as a map from key to message |

Keys are free-form. `success`, `error`, `warning` and `info` are the usual ones; keys starting with `_flash:` are reserved.

### Flash message lifecycle

| Step | What happens |
|---|---|
| Set | an action calls `ctx.SetFlash("success", "Saved")` |
| Render | the template shows it with `FlashTag` or `Flash` |
| Persist | it survives later renders on the same WebSocket, pushes included |
| Clear | `ClearFlash(key)`, `ClearAllFlash()`, or the `FlashExpiry` time passing |

- **One connection.** A flash belongs to the connection that set it. Another tab doesn't see it, even one whose state follows along ([Sync across tabs and users](/recipes/pubsub)).
- **Not saved.** A reload or a new WebSocket starts with no flash.
- **Expiry needs a render.** An expired flash goes on the next render after its time, not on a timer. Nothing renders, nothing goes.
- **Over HTTP, one request.** A flash shows once. The no-JavaScript submit carries it across its own redirect in a cookie ([Transports and no JavaScript](/recipes/progressive-enhancement/)), but a flash set in an action that calls `ctx.Redirect()` is lost.
