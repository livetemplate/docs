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

Type some text and click Save. Open this page in a second tab and save in one: the other updates. The embed can't send a password, so it runs without the sign-in that the code below adds, and keeps one notepad per browser.

## The state

```go include="/examples/shared-notepad/controller.go" region="state"
```

The three [`lvt:"persist"`](/guides/sessions#fields-that-survive-a-reload) fields keep the note across reconnects. `Username` has no tag. `Mount` reads it from `ctx.UserID()` each time, so it always matches the signed-in user.

## BasicAuth sign-in

```go include="/examples/shared-notepad/handler.go" region="basicauth"
```

`NewDemoBasicAuth` accepts any username with the password `demo`; a real app checks a user table. The username becomes `ctx.UserID()` and the [session group](/guides/sessions#choosing-an-authenticator), so alice's tabs share a note, and alice and bob share nothing.

## Loading notes in Mount

```go include="/examples/shared-notepad/controller.go" region="mount"
```

`Mount` subscribes the tab, sets `Username` from `ctx.UserID()`, and reads the note from the map under a read lock. `noteKey` is the user ID, or the browser's group ID when nobody is signed in.

The `c.mu` lock is the only concurrency control in the app. `Save` takes the write lock, and `Mount` and `Refresh` take the read lock. A production app would use a database in place of `map[string]NotepadState`, with the controller unchanged.

## Saving a note

```go include="/examples/shared-notepad/controller.go" region="save"
```

After the write, `Save` [publishes](/recipes/pubsub) `Refresh` to `ctx.SelfTopic()`, and the user's other tabs run it.

## The Refresh action

```go include="/examples/shared-notepad/controller.go" region="refresh"
```

`Refresh` is an ordinary controller method, and it reads the note back from the map. Its name has to match the string in `Publish`.

<details class="more">
<summary>Renaming Refresh</summary>

Rename the method and the `Publish` call together. During a deploy, a tab on the old build receives the new action name and can't route it.

</details>

## Keeping the text after Save

```html include="/examples/shared-notepad/notepad.tmpl" region="textarea"
```

The client resets a form after a successful submit. `lvt-form:preserve` turns that off, so the textarea keeps the note after Save.

## Before production

The notes live in a map in memory, and the one password is hardcoded. Store one row per user in a database, so `Save` becomes an `UPDATE`, and check passwords against bcrypt hashes. The controller's methods stay as they are. With [more than one instance](/guides/scaling), a publish also has to reach the tabs connected to the others.

## Next steps

- [Todos](/recipes/todos/) — the same sign-in with a database behind it.
- [Login](/recipes/login/) — a sign-in form and a cookie in place of BasicAuth.
- [Authentication reference](/reference/authentication) — the full `Authenticator` interface.
