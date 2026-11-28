---
title: "Mental Model"
description: "How a LiveTemplate app works: templates, controller methods, session state, transports, DOM patches and pubsub."
source_repo: https://github.com/livetemplate/docs
source_path: content/getting-started/mental-model.md
---

# Mental Model

You write standard `html/template` markup and a Go controller. The browser sends ordinary form data, and the server runs a controller method, renders the template again and sends the browser what changed. Start with HTML that works as a plain form POST, and add richer behavior only where you need it.

## The update cycle

Every update goes through the same four steps:

```
state changes  →  re-render the template  →  diff against the last render  →  patch the browser
```

Clicks, other tabs, other users and timers on the server all use these steps. Two things differ: when the action runs, and which connections get the update:

| What happened | When the action runs | Who gets the update |
|---|---|---|
| This user clicked | Immediately, on their connection | This connection |
| This user started slow work | Twice: now, and again when the background work finishes | This connection |
| Another tab should follow | After the action, through `ctx.Publish` | The same user's other tabs, or any subscribed connection |
| Another user should follow | After the action, through `ctx.Publish` to a shared topic ([pubsub](#when-to-use-pubsub)) | Everyone subscribed to that topic |
| The server decided | Whenever the server calls `session.TriggerAction` | The connections it names |

So an app doesn't change shape as it grows. The counter in [Your First App](/getting-started/your-first-app) and a booking system for many users are the same kind of program, with more controller methods and a `Subscribe`/`Publish` call.

## Files in an app

A small app usually has three files:

- `main.go` sets up the template, controller, initial state and HTTP handler.
- A Go file defines the state struct and the controller's action methods.
- A `.tmpl` file holds ordinary HTML and Go template expressions.

[Your First App](/getting-started/your-first-app) uses these: `main.go`, `counter.go` and `counter.tmpl`.

## What happens on a click

A button's `name` is the action it runs. This button:

```html
<button name="increment">+1</button>
```

calls this controller method:

```go
func (c *CounterController) Increment(state CounterState, ctx *livetemplate.Context) (CounterState, error) {
    state.Count++
    return state, nil
}
```

The method receives the current state and returns the new state. If it returns an error, the state doesn't change, and the template can show the error.

## Where state lives

Put dependencies such as databases, loggers and API clients on the controller. State belongs to a session and holds the page's data, so keep it serializable.

By default, each browser gets its own session through a cookie. Tabs in the same browser share it, and different browsers each get their own. An app with logins can group sessions by user with an authenticator.

## With and without JavaScript

The same controller action works in three modes:

| Browser | What happens |
|---|---|
| JavaScript off | The form submits normally and the browser loads the page the server renders. |
| JavaScript on, WebSocket off | The client intercepts the form, sends it over HTTP, and patches the page in place. |
| JavaScript and WebSocket on | The client sends the action over the WebSocket and receives patches on the same connection. |

You don't write separate handlers for these modes. Progressive enhancement changes how actions travel, not how you write the app.

## Patching the page

After an action, the server renders the template again and compares it with the previous render. The browser receives only the parts that changed and patches the page in place.

So the template stays the single source of truth. The browser client submits actions, applies patches, keeps focus where it was, and runs any `lvt-*` attributes. It holds no app state of its own.

Give repeated items a stable `data-key`, and the client patches a changed row in place instead of removing it and adding it again. [Delete Row](/recipes/ui-patterns/lists/delete-row) shows how.

This works for nested data too. A `{{define}}` block can call itself, so file trees, comment threads and nested menus are ordinary templates. Editing one item five levels deep sends a patch for that item only. The [File Tree recipe](/recipes/apps/file-tree) is a full example.

Recursion stops at a depth of 128 by default, so data that refers to itself shows an error instead of overflowing the stack. Change the limit with `WithMaxTemplateDepth` or the `LVT_MAX_TEMPLATE_DEPTH` environment variable.

## When to use lvt-* attributes

Start with plain HTML:

- Use `<form method="POST">` to submit.
- Use a button's `name` to pick the action.
- Use normal inputs for form data.
- Use links when a full page load is the right behavior.

Add an `lvt-*` attribute when HTML can't express the interaction:

- debounced input
- instant feedback while a request is pending
- client-side DOM effects
- closing a menu on an outside click
- moving between pages without losing the session

Loading spinners for slow work don't need attributes. `livetemplate.Async` runs the work in the background, and the template shows the spinner with `{{.lvt.Pending}}` in an ordinary `if`.

## When to use pubsub

A single form updating a single tab doesn't need pubsub. Add it when another connection should react to an action.

`Subscribe` signs the current connection up for a topic. `Publish` runs an action on every connection subscribed to that topic, after the current action succeeds. Other connections update only when you call both. [Step 6 of Your First App](/getting-started/your-first-app#step-6--sync-across-tabs) shows the smallest case, syncing one user's tabs, and [Pubsub](/recipes/pubsub) covers the rest.

## Next steps

- [Your First App](/getting-started/your-first-app) — build the counter from scratch.
- [Progressive Complexity](/guides/progressive-complexity) — when plain HTML is enough and when to add `lvt-*`.
- [Pubsub](/recipes/pubsub) — `Subscribe` and `Publish` in detail. [Server push](/recipes/server-push) covers actions the server starts on its own.
- [Session Reference](/reference/session) — storing state and grouping sessions.
