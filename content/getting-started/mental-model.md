---
title: "Mental Model"
description: "How a LiveTemplate app works: templates, controller methods, session state, transports, DOM patches and pubsub."
source_repo: https://github.com/livetemplate/docs
source_path: content/getting-started/mental-model.md
---

# Mental Model

You write an `html/template` and a Go controller. A click runs a controller method, and the server renders the template again and sends the browser what changed.

## The update cycle

```mermaid
%%{init: {"theme": "base", "themeVariables": {"primaryColor": "#FBFAF8", "primaryBorderColor": "#DCD8D0", "primaryTextColor": "#1B1A17", "lineColor": "#6B6862", "fontFamily": "IBM Plex Sans, sans-serif", "fontSize": "15px"}}}%%
flowchart TD
    press["A click"] e1@--> action
    tab["Your other tab"] e2@--> action
    user["Another user"] e3@--> action
    timer["A server timer"] e4@--> action
    action["Action runs, state changes"] e5@--> render["Render the template"]
    render e6@--> diff["Diff against the last render"]
    diff e7@--> patch["Patch the browser"]
    e1@{ animate: true }
    e2@{ animate: true }
    e3@{ animate: true }
    e4@{ animate: true }
    e5@{ animate: true }
    e6@{ animate: true }
    e7@{ animate: true }
    classDef you fill:#E3EAF2,stroke:#2F5D8A,stroke-width:2px,color:#1B1A17
    classDef seen fill:#FFFFFF,stroke:#2F5D8A,stroke-width:2px,color:#1B1A17
    class press,tab,user,timer you
    class patch seen
```

Every update goes through the same cycle, whatever started it. Only two things differ: when the action runs, and who gets the patch.

<details class="more">
<summary>When each action runs, and who gets the update</summary>

| What happened | When the action runs | Who gets the update |
|---|---|---|
| This user clicked | Immediately, on their connection | This connection |
| This user started slow work | Twice: now, and again when the background work finishes | This connection |
| Another tab should follow | After the action, through `ctx.Publish` | The same user's other tabs, or any subscribed connection |
| Another user should follow | After the action, through `ctx.Publish` to a shared topic ([pubsub](#when-to-use-pubsub)) | Everyone subscribed to that topic |
| The server decided | Whenever the server calls `session.TriggerAction` | The connections it names |

Because every update uses the same cycle, the counter in [Your First App](/getting-started/your-first-app) and a booking system for many users are the same kind of program, with more controller methods and [a `Subscribe`/`Publish` call](/recipes/pubsub#pubsub-or-server-push).

</details>

## What happens on a click

```html
<button name="increment">+1</button>
```

```go
func (c *CounterController) Increment(state CounterState, ctx *livetemplate.Context) (CounterState, error) {
    state.Count++
    return state, nil
}
```

A button's `name` picks the method. The method receives the current state and returns the new one; an error leaves the state unchanged.

## Where state lives

Dependencies such as databases, loggers and API clients go on the controller. The page's data goes in the state, one copy per session, so keep it serializable.

<details class="more">
<summary>Who shares a session</summary>

By default, each browser gets its own session through a cookie. Tabs in the same browser share it, and different browsers each get their own. An app with logins can group sessions by user with an authenticator; see the [Session Reference](/reference/session).

</details>

## With and without JavaScript

| Browser | What happens |
|---|---|
| JavaScript off | The form submits normally and the browser loads the page the server renders. |
| JavaScript on, WebSocket off | The client intercepts the form, sends it over HTTP, and patches the page in place. |
| JavaScript and WebSocket on | The client sends the action over the WebSocket and receives patches on the same connection. |

One set of handlers covers [all three modes](/recipes/progressive-enhancement/).

## Patching the page

The browser receives only the changed parts and patches them in place, so the template stays the single source of truth. Give repeated items a stable `data-key`, and the client patches a changed row in place instead of removing it and adding it again. [Delete Row](/recipes/ui-patterns/lists/delete-row) shows how.

<details class="more">
<summary>Nested templates and the depth limit</summary>

A `{{define}}` block can call itself, so file trees, comment threads and nested menus are ordinary templates. Editing one item five levels deep sends a patch for that item only. The [File Tree recipe](/recipes/apps/file-tree) is a full example.

Recursion stops at a depth of 128 by default, so data that refers to itself shows an error instead of overflowing the stack. Change the limit with `WithMaxTemplateDepth` or the `LVT_MAX_TEMPLATE_DEPTH` environment variable.

</details>

## When to use lvt-* attributes

Start with plain HTML: forms, button names, inputs and links. Add an `lvt-*` attribute only when HTML can't express the interaction:

- debounced input
- instant feedback while a request is pending
- client-side DOM effects
- closing a menu on an outside click
- moving between pages without losing the session

<details class="more">
<summary>Loading spinners need no attributes</summary>

`livetemplate.Async` runs slow work in the background, and the template shows the spinner with `{{.lvt.Pending}}` in an ordinary `if`.

</details>

## When to use pubsub

Add pubsub when another connection should react to an action. `Subscribe` signs a connection up for a topic, and `Publish` runs an action on every connection subscribed to it. [Step 6 of Your First App](/getting-started/your-first-app#step-6--sync-across-tabs) shows the smallest case, and [Pubsub](/recipes/pubsub) covers the rest.

## Next steps

- [Your First App](/getting-started/your-first-app) — build the counter from scratch.
- [Progressive Complexity](/guides/progressive-complexity) — when plain HTML is enough and when to add `lvt-*`.
- [Pubsub](/recipes/pubsub) and [Server push](/recipes/server-push) — updates for other connections, and actions the server starts on its own.
