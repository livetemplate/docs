---
title: "Source of Truth"
sidebar: false
---

# Source of Truth

Every page on this site is written and maintained in this repo, except the three changelogs.

| Page | Copied from | When |
|---|---|---|
| `/changelog/livetemplate` | `livetemplate/livetemplate` `CHANGELOG.md` | each livetemplate release |
| `/changelog/client` | `livetemplate/client` `CHANGELOG.md` | each client release |
| `/changelog/cli` | `livetemplate/lvt` `CHANGELOG.md` | each lvt release |

`cmd/sync` copies them, driven by `content/_meta/source-of-truth.yaml` and run by `.github/workflows/sync.yml`. Don't edit a changelog page here: the next release overwrites it.

Until 2026-11-29 the guides, reference, CLI, client and contributing pages were copied from those repos too. They were copied one last time (livetemplate v0.27.1, lvt v0.3.2, client v0.27.0) and are now edited here. The upstream copies are separate documents from then on.
