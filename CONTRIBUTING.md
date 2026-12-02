# Contributing to livetemplate/docs

This repo is the source for the LiveTemplate documentation website. Every page is written here, except the three changelog pages.

## Where content lives

- **`content/`**: every docs page. Edit it here and open a pull request. Read [`VOICE.md`](VOICE.md) first, and run `scripts/voice-check.sh`.
- **`content/changelog/{livetemplate,client,cli}.md`**: copied from each repo's `CHANGELOG.md` on every release. Don't edit them here; fix a changelog in its own repo. `content/_meta/source-of-truth.yaml` lists the three.
- **`examples/<slug>/`**: the runnable apps the pages embed. `cmd/site` imports these packages and mounts them at `/apps/<slug>/`, and a page shows one with an `embed-lvt` block.
- **`content/tinkerdown.yaml`**: the nav. A page is served only when the nav lists it. When you rename or remove a page, add its old path to `redirects:`.

## Adding an example

Every runnable app — whether it has a recipe write-up or not — lives at `examples/<slug>/`. Pattern:

```
examples/foo/
├── handler.go              # exports Handler(opts ...livetemplate.Option) http.Handler
├── foo.tmpl                # //go:embed-ed by handler.go
├── foo_test.go             # chromedp e2e (package foo_test); spawns `go run ./cmd`
└── cmd/
    └── main.go             # standalone runner — supports PORT env + --dev flag
```

Steps:

1. Create the folder + four files (use `examples/counter/` as the template — it's the smallest runnable shape).
2. Optional: add `content/recipes/foo/index.md` if you want a recipe write-up. Cite source via site-rooted includes: `` ```go include="/examples/foo/foo.go" lines="5-15" `` ``.

   **Include the code, don't retype it.** A pasted snippet drifts from the app
   the moment either changes, and nothing catches it —
   `content/recipes/apps/chat.md` documented a `Change(ctx *ActionContext)` API
   that never existed, plus an undefined variable, for as long as it was
   hand-written. `include=` cannot drift that way.

   **Read [`VOICE.md`](VOICE.md) before writing the prose.** The ten pages under
   `content/recipes/apps/` were ported from example READMEs and carried that
   register — Title Case headings, emoji, "The magic:" — until #137. The
   `livetemplate/examples` repo that taught it is archived, so this file is now
   the only place that guidance lives.
3. Wire `cmd/site/main.go`: import `"github.com/livetemplate/docs/examples/foo"` and add a `mux.Handle("/apps/foo/", ...)` line.
4. `go build ./...` + `go test ./examples/foo` to confirm.

No `livetemplate/livetemplate` CI changes required — the cross-repo workflow runs `go test ./examples/...` and picks up the new folder automatically.

## Local dev

```bash
tinkerdown serve content/ --watch        # docs site
go run ./examples/counter/cmd --dev      # any example, standalone
make serve                               # both together (cmd/site + tinkerdown)
```

## Validation & tests

```bash
tinkerdown validate content/         # parses every page (includes resolve, etc.)
go test ./cmd/sync/...               # sync tool unit tests
go test ./examples/...               # all example e2e tests (chromedp)
go test ./e2e/...                    # site-level browser tests
```

The `examples/` tests need Docker Chrome (chromedp pulls it on first use); they pass under `-short` by compiling but skip the browser-driven parts.

## Changelog sync

`cmd/sync` copies the three changelog pages, reading `content/_meta/source-of-truth.yaml`. `.github/workflows/sync.yml` runs it when one of the repos releases (a `repository_dispatch` event named `sync-source`) and opens a pull request titled `Sync from <repo>@<ref>`.

To run it by hand:

```bash
gh workflow run sync.yml \
  -f source_repo=https://github.com/livetemplate/livetemplate \
  -f ref=<tag>
```

## Conventions

- No inline `<style>` or `<script>` (CSP-clean).
- Frontmatter required on every page (`title:` minimum).
- Use site-relative links (`/reference/...`), not full GitHub URLs.
- The changelog pages keep their `source_repo` and `source_path` front matter, which points their "Edit on GitHub" link at the source repo. Other pages need neither.
