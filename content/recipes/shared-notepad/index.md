---
title: "Shared Notepad"
description: "A notepad with BasicAuth sign-in, notes kept per user in a map keyed by ctx.UserID(), and a Save that syncs across the user's tabs with ctx.Subscribe and ctx.Publish on ctx.SelfTopic()."
source_repo: https://github.com/livetemplate/docs
source_path: content/recipes/shared-notepad/index.md
---

# Shared Notepad

Build a notepad where each user signs in with BasicAuth, keeps their own notes, and sees a save in one tab appear in their other tabs.

```embed-lvt path="/apps/shared-notepad/" upstream="http://localhost:9091" height="520px"
```

Type some text and click Save. Open this page in a second tab and save in one: the other updates. A private window gets a different user and separate notes.

<details class="more">
<summary>Why the demo above skips the sign-in</summary>

The code below uses `NewDemoBasicAuth`, as do `examples/shared-notepad/` and the e2e suite. The username from the `Authorization` header becomes `ctx.UserID()`.

The embed can't send a password, so it uses `AnonymousAuthenticator`. The controller stays the same.

</details>

<details class="more">
<summary>How older versions synced tabs</summary>

Before v0.10.0, LiveTemplate ran a controller method named `Sync` on every other tab after every action. [livetemplate#406](https://github.com/livetemplate/livetemplate/pull/406) removed that in favour of an explicit `Publish`, and v0.10.0 made the receiving side opt in with `Subscribe` too.

</details>

## How a save reaches your other tabs

```mermaid
%%{init: {"theme": "base", "themeVariables": {"primaryColor": "#FBFAF8", "primaryBorderColor": "#DCD8D0", "primaryTextColor": "#1B1A17", "lineColor": "#6B6862", "fontFamily": "IBM Plex Sans, sans-serif", "fontSize": "15px"}}}%%
flowchart TD
    save["Save in tab A"] e1@--> store["Write to the user's map"]
    store e2@--> pub["Publish Refresh to your topic"]
    pub e3@--> b["Tab B runs Refresh"]
    b e4@--> reread["Tab B shows the new note"]
    e1@{ animate: true }
    e2@{ animate: true }
    e3@{ animate: true }
    e4@{ animate: true }
    classDef you fill:#E3EAF2,stroke:#2F5D8A,stroke-width:2px,color:#1B1A17
    classDef seen fill:#FFFFFF,stroke:#2F5D8A,stroke-width:2px,color:#1B1A17
    class save you
    class reread seen
```

Every tab subscribes to `ctx.SelfTopic()` in `Mount`.

## The state

```go include="/examples/shared-notepad/controller.go" region="state"
```

The three `lvt:"persist"` fields keep the note across reconnects. `Username` has none, because a username sent back by the client can't be trusted, so `Mount` reads it from `ctx.UserID()` each time.

## BasicAuth sign-in

```go include="/examples/shared-notepad/handler.go" region="basicauth"
```

`NewDemoBasicAuth` accepts any username with the password `demo`; a real app checks a user table. `NewBasicAuthenticator` makes the username `ctx.UserID()`, so `SelfTopic()` becomes `lvt:user:<username>`. Two tabs signed in as alice share it, and alice and bob share nothing.

## Loading notes in Mount

```go include="/examples/shared-notepad/controller.go" region="mount"
```

`Mount` subscribes the tab, sets `Username` from `ctx.UserID()`, and reads the note from the map under a read lock.

<details class="more">
<summary>The Subscribe error, and the lock</summary>

`Mount` returns the `Subscribe` error anyway, though [`SelfTopic()`](/recipes/pubsub) needs no ACL entry.

The `c.mu` lock is the only concurrency control in the recipe. `Save` takes the write lock, and `Mount`, `Refresh` and page loads take the read lock. A production app would use a database transaction in place of `map[string]NotepadState`, with the controller unchanged.

</details>

## Saving a note

```go include="/examples/shared-notepad/controller.go" region="save"
```

After the write, `ctx.Publish(ctx.SelfTopic(), "Refresh", nil)` queues `Refresh` for the user's other tabs, which run it after this tab gets its response. [How Publish delivers an action](/recipes/counter/#how-publish-delivers-an-action) covers the rest.

## The Refresh action

```go include="/examples/shared-notepad/controller.go" region="refresh"
```

`Refresh` is an ordinary controller method. The framework reserves no name; it has to match the string in `Publish`.

<details class="more">
<summary>Renaming Refresh</summary>

Rename the method and the `Publish` call together. During a deploy, a tab on the old build receives the new action name and can't route it.

</details>

## Keeping the textarea on re-render

```html include="/examples/shared-notepad/notepad.tmpl" region="textarea"
```

`lvt-form:preserve` keeps what the user typed while Save re-renders the article.

<details class="more">
<summary>What happens without preserve</summary>

Save re-renders the article with a new `SavedAt` time. Without `lvt-form:preserve`, the textarea flashes empty until `{{.Content}}` binds again. [Preserve inputs](/recipes/ui-patterns/forms/preserve-inputs) shows how it combines with `Change()` for a live preview.

</details>

## Before production

| Concern | This recipe | Production |
|---|---|---|
| Persistence | `map[string]NotepadState` in memory | SQLite or Postgres, one row per user; `Save` becomes an `UPDATE` |
| Auth | BasicAuth with a hardcoded password | `BasicAuthenticator` with bcrypt, or a custom `Authenticator` that checks session tokens |
| Several instances | One Fly machine, tabs tracked in memory | `WithPubSubBroadcaster` with Redis, so `Publish` reaches the other instances |
| Audit | No event log | An append-only `audit` table that `Save` writes before returning |

None of these changes the four action methods on `NotepadController`.

## Next steps

- [Login](../login/) — form-based session auth with cookies, `OnConnect` and `session.TriggerAction`.
- [Server push](/recipes/server-push) — `TriggerAction` for work the server starts.
- [Pubsub](/recipes/pubsub) — sync across tabs and users with `Subscribe` and `Publish`.
- [Preserve inputs](/recipes/ui-patterns/forms/preserve-inputs) — `lvt-form:preserve` on its own.
- [Authentication reference](/reference/authentication) — the full `Authenticator` interface.
