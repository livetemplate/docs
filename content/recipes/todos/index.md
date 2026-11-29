---
title: "Todos"
description: "A todo list for several users: BasicAuthenticator gives each user their own list, sqlc queries store it in SQLite, and the lvt/components modal and toast confirm deletes and report saves."
source_repo: https://github.com/livetemplate/docs
source_path: content/recipes/todos/index.md
---

# Todos

Build a todo list where each user signs in and sees only their own todos. It has sign-in, a database and two reusable components, a modal and a toast.

## Try it

<a href="/apps/todos/" target="_blank" rel="noopener"><strong>→ Launch the live demo</strong> &middot; <code>alice / password</code> or <code>bob / password</code></a>

Add a few todos as alice. Then open the link in a private window and sign in as bob: his list is empty, though both browsers talk to the same Go process.

## The handler

```go include="/examples/todos/handler.go" lines="87-138"
```

Three options set up the app: `WithParseFiles` for the template, `WithAuthenticator` for sign-in, and `WithComponentTemplates` for the modal and toast.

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

`BasicAuthenticator` uses the username as the user ID and as the [session group](/guides/sessions#choosing-an-authenticator). So alice sees the same list on her phone and her laptop, and bob never sees it. Every query takes a `user_id`, and every action passes `ctx.UserID()`.

Each action that changes a todo also [publishes](/recipes/pubsub) `RefreshTodos` to `ctx.SelfTopic()`, which keeps the user's other tabs in step.

<details class="more">
<summary>What stops a query leaking another user's todos</summary>

A controller that forgot `ctx.UserID()` would return every user's todos. The generated `GetAllTodos(ctx, userID)` signature makes that mistake hard to write, because the code doesn't compile without the argument.

A production app would also enforce it in the database with a row-level security policy. The in-memory SQLite here skips that, but the `user_id` column is in place for it.

</details>

## Components after a reconnect

```go include="/examples/todos/state.go" lines="63-94"
```

The search query, the page number and the pending delete ID carry [`lvt:"persist"`](/guides/sessions#fields-that-survive-a-reload), so they come back after a reconnect. `Toasts` and `DeleteConfirm` have no tag and come back `nil`, so the controller builds them again.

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

The demo keeps its todos in an in-memory SQLite database, so a restart loses them, and it checks two hardcoded passwords. Put the database on disk or use Postgres, and replace the password map with a check against real accounts. The controller methods, the state struct and the components stay as they are. With [more than one instance](/guides/scaling), a publish also has to reach the tabs connected to the others.

## Next steps

- [Authentication reference](/reference/authentication) — the `Authenticator` interface and what `BasicAuthenticator` implements.
- [Components](/cli/components) — the modal and toast APIs, and the rest of `lvt/components`.
- [Login](/recipes/login/) — a sign-in form in place of the browser's password prompt.
