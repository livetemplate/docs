---
title: "Limitations"
---

# Limitations

What the library can't do, and what to do in its place. Each table gives the limit and the way around it.

## Templates

Seven `html/template` constructs, `{{break}}` and `{{continue}}` among them, render correctly but lose the fine-grained update. [Template Support](/reference/template-support-matrix#constructs-that-fall-back) lists them with a replacement for each.

## Without JavaScript

A page with no JavaScript submits forms and gets a full page back. These features need the client script:

| Feature | With no JavaScript |
|---------|--------------------|
| A button outside a `<form>` | Nothing happens. Wrap it in `<form method="POST">` |
| Live input through `Change()` | Input arrives on submit only |
| A `<form name="...">` picking the action | The browser doesn't send the form's name. Put the name on the button |
| `lvt-*` attributes | The browser ignores them. [When HTML isn't enough](/guides/progressive-complexity) names the HTML equivalent where one exists |
| Updates from the server or another tab | None arrive until the next page load |
| Links that swap the page in place | The browser loads the full page |

[Transports and no JavaScript](/recipes/progressive-enhancement/#what-each-mode-cant-do) explains each mode.

## HTTP vs WebSocket feature split

Some `Context` methods work over one transport only. Call `ctx.IsHTTP()` in an action to find out which one carried the request.

| HTTP only | WebSocket only |
|-----------|----------------|
| `ctx.SetCookie()`, `ctx.GetCookie()`, `ctx.DeleteCookie()` | `ctx.Publish()` reaching other tabs and users |
| `ctx.Redirect()` | `Session.TriggerAction()` |
| Query parameters merged into the form data | Updates the user didn't ask for |

The cookie methods and `ctx.Redirect()` return `ErrNoHTTPContext` from a WebSocket action. `ctx.Publish()` from an HTTP action still runs for the tab that sent it. Other tabs get it only if they hold an open WebSocket.

## State and sessions

| Limit | Detail | What to do |
|-------|--------|------------|
| State must survive JSON | The server copies state through a JSON round trip. Functions, channels and unexported fields don't survive it | Keep a database handle or a client on the controller |
| The server copies state once per session | Large state costs more on each new session | Keep state structs small |
| `AsState[T]()` catches known dependency types only | It panics on `*sql.DB`, `*http.Client`, `*redis.Client` and a few others. Your own wrapper type passes unnoticed | `AssertPureState[T](t)` runs the same check in a test. Review wrapper types by hand |
| Tabs don't update each other by default | Each connection holds its own copy of state | Subscribe to a topic. See [Sync across tabs and users](/recipes/pubsub) |
| One HTTP action at a time per session group | A lock makes HTTP requests from the same group wait their turn | Nothing. The lock prevents a data race |
| Session isolation depends on the authenticator | An authenticator that returns the same group ID for two users gives them the same state | Return a distinct group per user. See [Authentication](/reference/authentication) |

[Session](/reference/session) covers stores and the state checks in full.

## Validation

| Limit | Detail | What to do |
|-------|--------|------------|
| `ctx.ValidateForm()` uses one rule set per template | The rules of every form in the template merge into one schema | Use `ctx.BindAndValidate()` with struct tags when two forms need different rules |
| `formnovalidate` with no JavaScript needs a button without a `value` | The server finds the button that submitted by its empty form value. A button that sends a `value` goes unrecognised, and validation runs | Leave `value` off the draft button, or skip validation in the action |

[Validation and errors](/reference/error-handling) teaches both validators.

## Compared with LiveView

LiveView is the older and larger project, and it has features this library doesn't.

| LiveView feature | Here |
|------------------|------|
| `LiveComponent`, with its own state and events | A `{{template}}` has no state of its own. Its buttons call the page's controller |
| `stream/3`, a list the server doesn't keep in memory | The whole list lives in state |
| `JS` commands the server composes | [`lvt-el:` attributes](/reference/client-attributes) written in the template. They cover classes, attributes and form reset |
| `Phoenix.Presence` | Not built in. Build it on [pubsub](/recipes/pubsub) |
| `live/2` and `render_click/3` test helpers | `AssertPureState` is the only test helper. Test a page with a browser |

The [comparison on the home page](/#compare) also covers htmx, templ, Alpine.js and React.

## Next steps

- [Template Support](/reference/template-support-matrix) lists every template construct and its status.
- [Transports and no JavaScript](/recipes/progressive-enhancement/) shows one controller under all three modes.
- [Session](/reference/session) lists what state survives a reload, a reconnect and a restart.
