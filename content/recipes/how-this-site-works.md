---
title: "How This Docs Site Works (Meta)"
description: "How the LiveTemplate docs site dogfoods tinkerdown, embedded recipe apps, mirrored source docs, and live data sources."
---

# How This Docs Site Works (Meta)

This site is a [tinkerdown](https://github.com/livetemplate/tinkerdown) app, running on LiveTemplate. This page shows how it ships, the framework bugs it found, and a live count from its own data source.

## Build and release loop

```mermaid
%%{init: {"theme": "base", "themeVariables": {"primaryColor": "#FBFAF8", "primaryBorderColor": "#DCD8D0", "primaryTextColor": "#1B1A17", "lineColor": "#6B6862", "fontFamily": "IBM Plex Sans, sans-serif", "fontSize": "15px"}}}%%
flowchart TD
    author["An author writes Markdown"] e1@--> site["livetemplate/docs repo"]
    sync["GitHub Action syncs docs from source repos"] e2@--> site
    site e3@--> fly["fly.io deploys it, tinkerdown serves it"]
    fly e4@--> reader["A reader opens the page"]
    reader e5@--> issue["A bug: GitHub issue or e2e failure"]
    issue e6@--> fix["A generic fix lands in tinkerdown"]
    fix e7@--> release["New tinkerdown release"]
    release e8@--> site
    e1@{ animate: true }
    e2@{ animate: true }
    e3@{ animate: true }
    e4@{ animate: true }
    e5@{ animate: true }
    e6@{ animate: true }
    e7@{ animate: true }
    e8@{ animate: true }
    classDef you fill:#E3EAF2,stroke:#2F5D8A,stroke-width:2px,color:#1B1A17
    classDef seen fill:#FFFFFF,stroke:#2F5D8A,stroke-width:2px,color:#1B1A17
    class author you
    class reader seen
```

Fixes land in tinkerdown, for every site, never as workarounds here.

## Bugs the site found

- **`ws://` on HTTPS pages** (G11). Every interactive block failed silently under HTTPS. This was the first tinkerdown deployment to serve `lvt-source` blocks over HTTPS.
- **An empty gzip tail.** The deferred `gz.Close()` in `compressionMiddleware` flushed a 23-byte gzip frame, and Chrome rejected it with `ERR_CONTENT_DECODING_FAILED`.
- **CSS order for theme overrides.** Tinkerdown declared its default CSS *after* the override, so token changes lost.

Unit tests missed all three. They needed a real site with real traffic.

## Live pattern count

```lvt
<div lvt-source="patterns">
    {{if .Error}}
    <p><mark>{{.Error}}</mark></p>
    {{else}}
    <p data-test="meta-summary">
        Right now: <strong>{{len .Data}}</strong> pattern categories, served from
        the docs-site recipes binary's <code>/apps/ui-patterns/api/index.json</code>
        endpoint, cached 5 minutes at the docs-site edge.
    </p>
    {{end}}
</div>
```

The server rendered that number when the page loaded, from a JSON endpoint on the binary serving this page.

## Next steps

- [How a LiveTemplate Update Flows](/recipes/architecture-flow) — what happens between a click and a DOM patch.
- [Live Framework Releases](/recipes/live-releases) — a second REST source, bound to GitHub.
- [UI pattern recipes](/recipes/ui-patterns/) — the catalog, itself a recipe.

## Appendix

### What lives in the docs repo

| Piece | Lives in | Why not in tinkerdown |
|---|---|---|
| Source-of-truth matrix (which repo owns which doc) | `content/_meta/source-of-truth.{md,yaml}` | Specific to *this* docs site's content layout |
| Sync program (cross-repo content mirror) | `cmd/sync/` (Go) | Specific to this site's release-tag-driven sync model |
| GitHub Actions sync workflow | `.github/workflows/sync.yml` | Per-deployment ops choice |
| Recipes content (this page included) | `content/recipes/` | Markdown |

Everything else is a generic tinkerdown feature: proxy routing, theme tokens, Mermaid bundling, `lvt-source` REST, `wss://` scheme detection and edit-on-GitHub links.
