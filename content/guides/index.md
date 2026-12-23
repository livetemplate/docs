---
title: "Concepts"
description: "How LiveTemplate works, one concept per page: forms and actions, controller and state, validation, transports, sessions, sync, server push and lvt-* attributes."
---

# Concepts

One concept per page, in the order to read them. Each page uses only what the pages above it explain. They follow on from [Learn](/getting-started/).

## Forms and state

- [Forms and actions](/guides/standard-html-reactivity): a button or form calls a Go method.
- [Controller and state](/reference/controller-pattern): where dependencies and per-session data live.
- [Validation and errors](/reference/error-handling): field errors, action errors and flash messages.

## Connections and sessions

- [Transports and no JavaScript](/recipes/progressive-enhancement/): one controller over WebSocket, HTTP and plain form posts.
- [Sessions](/guides/sessions): which tabs share state, and what survives a reload.

## Updates the user did not click for

- [Sync across tabs and users](/recipes/pubsub): `Subscribe` and `Publish`.
- [Server push and slow work](/recipes/server-push): `Async`, and `TriggerAction` from a goroutine.

## Beyond plain HTML

- [When HTML is not enough](/guides/progressive-complexity): when to add an `lvt-*` attribute, and which one.
- [Custom attributes](/guides/custom-attributes): your own `lvt-x:*` behaviour.

## When something looks wrong

- [Read an update](/guides/read-an-update): what the server sent, why, and if the page is correct.
