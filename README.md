# livetemplate/docs

Source for the LiveTemplate documentation website, built with [tinkerdown](https://github.com/livetemplate/tinkerdown).

Production site: https://livetemplate.fly.dev (Phase 6 onwards)

## How content gets here

Most reference content is mirrored from canonical files in the source repos:

| Section | Source repo | Sync mechanism |
|---|---|---|
| Reference, Guides | [livetemplate/livetemplate](https://github.com/livetemplate/livetemplate) | GitHub Action on release tag |
| TypeScript client docs | [livetemplate/client](https://github.com/livetemplate/client) | GitHub Action on release tag |
| CLI docs | [livetemplate/lvt](https://github.com/livetemplate/lvt) | GitHub Action on release tag |
| Recipes (markdown) | this repo, under `content/recipes/` | Authored directly here |
| Runnable apps + their tests | this repo, under `examples/<slug>/` | Authored directly here |

The source-of-truth matrix lives at `content/_meta/source-of-truth.md`, and
`content/_meta/source-of-truth.yaml` is the machine-readable version the sync
reads. Where the two disagree, the YAML wins.

## Writing

Write the pages under `content/` with the rules of the
[Simple English skill](https://github.com/AminBlg/SimpleEnglish): short sentences, active voice, no contractions,
and one word for one meaning. `scripts/voice-check.sh` counts the faults that
a script can find.

Every runnable demo cited by a recipe lives at `examples/<slug>/` —
one folder per app, containing the Go package, template, chromedp
e2e test, and a `cmd/main.go` standalone runner. `cmd/site` imports
these packages and mounts them at `/apps/<slug>/` so tinkerdown's
inline `embed-lvt` blocks can render live widgets on docs pages. See
`CONTRIBUTING.md` → "Adding an example" for the per-app shape.

## Local development

```bash
# Build tinkerdown from source if you haven't already
go install github.com/livetemplate/tinkerdown/cmd/tinkerdown@latest

# Serve the site
tinkerdown serve content/

# Open http://localhost:8080
```

Use `tinkerdown serve content/ --watch` for hot reload while editing.

## Validating content

```bash
tinkerdown validate content/
```

CI runs validate on every PR.

## Running tests

If this repo is checked out under a parent `go.work` that does not include
`./docs`, run tests with `GOWORK=off` or use the Make targets below:

```bash
make test-unit      # fast package checks
make test-examples  # runnable example packages
make test-e2e       # browser-backed docs checks
make test-e2e-local # same e2e checks against a local server on :8084
make test           # full suite
```

## Build & deploy

Phase 1 wires up the staging Dockerfile + fly.toml. Phase 6 promotes to production at `livetemplate.fly.dev`.

## Plan

The full multi-phase build plan lives at `/home/adnaan/.claude/plans/i-jaunty-boot.md` (in Claude's plan store, not in this repo). Per-phase progress and learnings are tracked at `/home/adnaan/.claude/plans/learnings/`.
