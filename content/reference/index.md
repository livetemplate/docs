---
title: "Reference"
description: "Lookup pages: the Go API, client attributes, server actions, navigation, template support, limitations and uploads."
source_repo: https://github.com/livetemplate/docs
source_path: content/reference/index.md
---

# Reference

Lookup pages. Each one lists every option, signature and rule for its subject. The [Concepts](/getting-started/mental-model) pages explain how the parts work.

- [Server API (Go)](/reference/api): the signature of every exported function, type and option.
- [Client Attributes](/reference/client-attributes): every `lvt-*` attribute the client reads.
- [Server Actions](/reference/server-actions): the `Session` interface and `TriggerAction`, for running an action from server code.
- [Navigate](/reference/navigate): the `__navigate__` action, which re-runs `Mount` when a link changes the query string.
- [Template Support](/reference/template-support-matrix): which `html/template` constructs give fine-grained updates.
- [Limitations](/reference/limitations): what the library can't do, and what to do in its place.
- [Uploads](/reference/uploads): the four upload modes, `UploadConfig`, template helpers and client events.

## Deploy and operate

- [Configuration](/reference/configuration): every option and environment variable.
- [Authentication](/reference/authentication): authenticators and session groups.
- [Session](/reference/session): session stores, and what state survives a reload or a restart.
- [Observability](/guides/observability): logs and metrics.
- [Scaling](/guides/scaling): Redis and running several instances.
