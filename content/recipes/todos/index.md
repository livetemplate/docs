---
title: "Todos"
description: "A todo list for several users: BasicAuthenticator gives each user their own list, sqlc queries store it in SQLite, and the lvt/components modal and toast confirm deletes and report saves."
source_repo: https://github.com/livetemplate/docs
source_path: content/recipes/todos/index.md
---

# Todos

Build a todo list where each user signs in and sees only their own todos. It adds sign-in, a database and two reusable components to what the counter has.

## Try it

<a href="/apps/todos/" target="_blank" rel="noopener"><strong>→ Launch the live demo</strong> &middot; <code>alice / password</code> or <code>bob / password</code></a>

Add a few todos as alice. Then open the link in a private window and sign in as bob: his list is empty, though both browsers talk to the same Go process.

<details class="more">
<summary>Why the demo opens in a new tab</summary>

HTTP BasicAuth guards the demo, and the browser asks for the password on a page of its own. An inline embed can't show that prompt.

</details>

## The handler

```go include="/examples/todos/handler.go" lines="87-138"
```

Three options set up the app: `WithParseFiles` for the template, `WithAuthenticator` for sign-in, and `WithComponentTemplates` for the modal and toast. The `opts...` from the caller carry origin settings.

## One list per user

```mermaid
%%{init: {"theme": "base", "themeVariables": {"primaryColor": "#FBFAF8", "primaryBorderColor": "#DCD8D0", "primaryTextColor": "#1B1A17", "lineColor": "#6B6862", "fontFamily": "IBM Plex Sans, sans-serif", "fontSize": "15px"}}}%%
flowchart TD
    alice["alice signs in"] e1@--> ga["Group: alice"]
    bob["bob signs in"] e2@--> gb["Group: bob"]
    ga e3@--> ta["Only alice's todos"]
    gb e4@--> tb["Only bob's todos"]
    e1@{ animate: true }
    e2@{ animate: true }
    e3@{ animate: true }
    e4@{ animate: true }
    classDef you fill:#E3EAF2,stroke:#2F5D8A,stroke-width:2px,color:#1B1A17
    classDef seen fill:#FFFFFF,stroke:#2F5D8A,stroke-width:2px,color:#1B1A17
    class alice,bob you
    class ta,tb seen
```

```sql include="/examples/todos/db/queries.sql" lines="1-15"
```

`BasicAuthenticator` uses the username as the user ID and as the session group. Every query takes a `user_id`, and every action passes `ctx.UserID()`.

<details class="more">
<summary>Who sees which list</summary>

- **One user, several tabs:** one group. `ctx.Subscribe(ctx.SelfTopic())` in `Mount` and `ctx.Publish(ctx.SelfTopic(), "RefreshTodos", nil)` from each action that changes a todo keep the tabs in sync.
- **Two users on one machine:** two groups, two lists.
- **One user on two devices:** the username is the group, so alice sees the same list on her phone and her laptop.

</details>

<details class="more">
<summary>What stops a query leaking another user's todos</summary>

A controller that forgot `ctx.UserID()` would return every user's todos. The generated `GetAllTodos(ctx, userID)` signature makes that mistake hard to write, because the code doesn't compile without the argument.

A production app would also enforce it in the database with a row-level security policy. The in-memory SQLite here skips that, but the `user_id` column is in place for it.

</details>

## State that survives a reconnect

```go include="/examples/todos/state.go" lines="63-94"
```

Fields tagged `lvt:"persist"` come back after a reconnect: the search query, the page number, the pending delete ID. `Toasts` and `DeleteConfirm` have no tag and come back `nil`, so the controller builds them again.

```go include="/examples/todos/controller.go" lines="19-34"
```

```go include="/examples/todos/controller.go" lines="277-298"
```

`Mount` and `OnConnect` each call `initComponents`, because both may have restored state.

<details class="more">
<summary>Why the components have no persist tag</summary>

State goes through JSON on a reconnect. A modal stack or a toast queue holds runtime objects that don't serialize well. And a restored toast queue would show the same notifications again after every reconnect.

</details>

## Confirming a delete

```go include="/examples/todos/controller.go" lines="112-153"
```

Delete on a row runs `ConfirmDelete`, which opens the modal and touches nothing in the database. The modal's buttons send its id, `delete_confirm`, with confirm or cancel in front. So `ConfirmDeleteConfirm` deletes the row saved in `state.DeleteID`, and `CancelDeleteConfirm` closes the modal.

The modal opens and closes with `state.DeleteConfirm.Show()` and `.Hide()`. It makes no request of its own.

## Showing a toast

```go include="/examples/todos/controller.go" lines="41-71" highlight="61"
```

`state.Toasts.AddSuccess(...)` queues a notification from any action. The template renders `state.Toasts`, and the client dismisses each toast on a timer.

## Before production

| Concern | This recipe | Production |
|---|---|---|
| Storage | In-memory SQLite, lost on restart | SQLite on disk or Postgres, with backups |
| Sign-in | alice and bob, plaintext passwords | OAuth or SSO, and an `Authenticator` that checks session tokens |
| Several servers | One Fly machine | `WithPubSubBroadcaster` (Redis), so `Publish` reaches every instance |
| Sign-up | None | A sign-up endpoint with `lvt/components/form` validation |
| Audit trail | None | An append-only log table |

Each change swaps an implementation. The controller methods, the state struct and the components stay as they are.

## Next steps

- [Sync across tabs and users](/recipes/pubsub) — the `Subscribe(SelfTopic())` and `Publish` pair this app uses to sync across tabs, on its own.
- [Reference — Authentication](/reference/authentication) — the `Authenticator` interface and what `BasicAuthenticator` implements.
- [Reference — Components](/reference/components) — the modal and toast APIs, and the rest of `lvt/components`.
- [Pubsub](/recipes/pubsub) and [Server push](/recipes/server-push) — `Publish` to sync across tabs, and `TriggerAction` for updates the server starts.
