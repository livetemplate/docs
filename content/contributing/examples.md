---
title: "Contributing to examples"
source_repo: "https://github.com/livetemplate/docs"
source_path: "content/contributing/examples.md"
---

# Contributing to examples

Add or change an example app in this repository. Each app lives in `examples/<slug>/`, next to the page that documents it, so a change to one shows up in review beside the other.

## Where to start

[`CONTRIBUTING.md`](https://github.com/livetemplate/docs/blob/main/CONTRIBUTING.md) in the docs repo has the steps: the four files an example needs, how to mount it in `cmd/site`, and how to run its chromedp test.

Two of its rules matter most:

- **Include code, don't retype it.** Cite the app with
  `` ```go include="/examples/foo/foo.go" lines="5-15" ``. A pasted snippet
  drifts the moment either side changes, and nothing catches it.
- **Read [`VOICE.md`](https://github.com/livetemplate/docs/blob/main/VOICE.md)
  before writing the prose.**

## Next steps

- [LiveTemplate](/contributing/livetemplate) — the Go library.
- [The browser client](/contributing/client) — the JavaScript client.
- [The CLI](/contributing/cli) — the `lvt` command.

## Appendix

### Why examples moved here

Examples used to live in `livetemplate/examples`. GitHub has that repository archived, so it is read-only, and the workflow it described no longer exists.

Both rules above cost real work before they were written down. The chat recipe documented a `Change(ctx *ActionContext)` API that never existed, for as long as it was hand-written. The ten pages under [Apps](/recipes/apps/) came from example READMEs and kept that register — Title Case headings, emoji, exclamation marks — until a later pass took it back out.
