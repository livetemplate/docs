---
title: "Changelog"
description: "Release history for the LiveTemplate library, the browser client and the lvt CLI."
---

# Changelog

Three packages release separately, and each has its own changelog. Each page is a copy of that repository's `CHANGELOG.md`, [refreshed on every release](/recipes/how-this-site-works#where-the-changelogs-come-from).

- [Core library](/changelog/livetemplate): `github.com/livetemplate/livetemplate`, the Go server.
- [Browser client](/changelog/client): `@livetemplate/client`, the TypeScript client.
- [CLI](/changelog/cli): `github.com/livetemplate/lvt`, the app generator.

## How the versions relate

Each library release names the one client version it works with, and [upgrading the Go module moves the client](/getting-started/install). The two numbers can differ, so read the client version from `livetemplate.ClientVersion`. The CLI has its own version numbers.
