---
title: "Concepts"
description: "How LiveTemplate works: standard-HTML reactivity, progressive complexity, the controller & state pattern, error handling, transports, and how an update flows."
source_repo: https://github.com/livetemplate/docs
source_path: content/guides/index.md
---

# Concepts

How LiveTemplate works, from the HTML-first model to how an update flows. After [Learn](/getting-started/), start with the first two.

## The model

- [Standard HTML Reactivity](/guides/standard-html-reactivity) — plain HTML first, reactivity on top.
- [Progressive Complexity](/guides/progressive-complexity) — add capability only when an interaction needs it.
- [The lvt-* Decision Tree](/recipes/progressive-complexity-tree) — when to add an `lvt-*` attribute.

## Writing apps

- [Controller & State Pattern](/reference/controller-pattern) — controllers and per-session state.
- [Error Handling](/reference/error-handling) — server errors, validation and flash messages.
- [Transports & Progressive Enhancement](/recipes/progressive-enhancement/) — one controller over WebSocket, HTTP and no JavaScript.

## How it works

- [The Update Flow](/recipes/architecture-flow) — one action, from click to DOM patch.
- [Pubsub](/recipes/pubsub) — sync across tabs and users with `Subscribe` and `Publish`.
- [Server push](/recipes/server-push) — `TriggerAction` from goroutines and background jobs.
