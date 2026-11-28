---
title: "App Recipes"
description: "Runnable LiveTemplate applications that demonstrate todos, chat, auth, uploads, progressive enhancement, and other app-level patterns."
source_repo: "https://github.com/livetemplate/docs"
source_path: "content/recipes/apps/index.md"
---

# App Recipes

Whole apps you can run, each with its source in [`examples/`](https://github.com/livetemplate/docs/tree/main/examples) beside its page. Pick the one closest to what you're building.

Most use plain HTML forms, and add `lvt-*` attributes only where HTML can't express the interaction. That rule is [progressive complexity](https://github.com/livetemplate/livetemplate/blob/main/docs/guides/progressive-complexity.md).

## Start here

- [Counter](/recipes/apps/counter) — actions and per-session state.
- [Progressive Enhancement](/recipes/apps/progressive-enhancement) — the same forms with and without JavaScript.
- [HTTP Only](/recipes/apps/ws-disabled) — the client over HTTP, no WebSocket.
- [Flash Messages](/recipes/apps/flash-messages) — one-time notices after an action.

## Sync across tabs and users

- [Chat](/recipes/apps/chat) — a message log your tabs share.
- [Seat Picker](/recipes/apps/seat-picker) — one seat map, many users.

## Bigger apps

- [Todos](/recipes/todos/) — a database, sign-in, a modal and toasts.
- [Login](/recipes/login/) — cookie sessions.
- [Shared Notepad](/recipes/shared-notepad/) — notes per user, behind BasicAuth.
- [File Tree](/recipes/apps/file-tree) — a template that calls itself.

## Uploads

- [Avatar Upload](/recipes/apps/avatar-upload) — one image on an ordinary form submit.
- [Upload Modes](/recipes/apps/upload-modes) — one input, four destinations.

## Next steps

- [Live Preview](/recipes/ui-patterns/realtime/live-preview) — `Change()` updates as you type.
- [Contributing an example](/contributing/examples) — how to add an app here.

## Appendix

### Running an app

Apps with a `cmd/` directory run from the repository root:

```bash
go run ./examples/<app>/cmd --dev
```

Apps with a `main.go` at the top of their folder, such as `chat` and `upload-modes`, load their template from the working directory. Run them from inside it:

```bash
cd examples/<app>
GOWORK=off go run main.go
```

### Loading the client

The apps load the client from the CDN through `{{lvtClientScriptURL}}` and `{{lvtClientStyleURL}}`. [Install](/getting-started/install) explains the pinned URLs and how to host the client yourself.

### Related projects

- [LiveTemplate Core](https://github.com/livetemplate/livetemplate) — the Go library
- [Client Library](https://github.com/livetemplate/client) — the TypeScript client for browsers
- [LVT CLI](https://github.com/livetemplate/lvt) — code generator and development server
