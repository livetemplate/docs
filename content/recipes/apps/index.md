---
title: "App Recipes"
description: "Runnable LiveTemplate apps: a reading list, chat, a seat picker, todos, login, a notepad, a file tree and two upload apps."
---

# App Recipes

Whole apps you can run, each with its source in [`examples/`](https://github.com/livetemplate/docs/tree/main/examples) beside its page. Pick the one closest to what you're building.

## Forms

- [Reading List](/recipes/apps/reading-list) — the app on the landing page: a plain form and a search box.

## Sync across tabs and users

- [Chat](/recipes/apps/chat) — a message log your tabs share.
- [Seat Picker](/recipes/apps/seat-picker) — one seat map, many users.

## Sign-in and data

- [Todos](/recipes/todos/) — a database, sign-in, a modal and toasts.
- [Login](/recipes/login/) — cookie sessions.
- [Shared Notepad](/recipes/shared-notepad/) — notes per user, behind BasicAuth.
## Templates

- [File Tree](/recipes/apps/file-tree) — a template that calls itself.

## Uploads

- [Avatar Upload](/recipes/apps/avatar-upload) — one image on an ordinary form submit.
- [Upload Modes](/recipes/apps/upload-modes) — one input, four destinations.

## Running an app

Apps with a `cmd/` directory run from the repository root:

```bash
go run ./examples/<app>/cmd --dev
```

Apps with a `main.go` at the top of their folder, such as `chat` and `upload-modes`, load their template from the working directory. Run them from inside it:

```bash
cd examples/<app>
GOWORK=off go run main.go
```

## Next steps

- [UI patterns](/recipes/ui-patterns/) — one idiom per page, each with a live demo.
- [Introduction](/getting-started/introduction) — the counter, built step by step.
