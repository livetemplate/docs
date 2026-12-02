---
title: "How This Site Works"
description: "How a docs page with a live demo is put together, and where the changelog pages come from."
---

# How This Site Works

Every demo on this site is a real app running on the server that sent the page. This page shows how a page and its demo reach the browser, the two blocks that read live data, and where the changelog pages come from.

## A page with a live demo

```mermaid
%%{init: {"theme": "base", "themeVariables": {"primaryColor": "#FBFAF8", "primaryBorderColor": "#DCD8D0", "primaryTextColor": "#1B1A17", "lineColor": "#6B6862", "fontFamily": "IBM Plex Sans, sans-serif", "fontSize": "15px"}}}%%
flowchart TD
    reader["A reader opens a page"] e1@--> docs["tinkerdown renders the Markdown"]
    docs e2@--> demo["The site binary runs the demo app"]
    demo e3@--> docs
    docs e4@--> reader
    e1@{ animate: true }
    e2@{ animate: true }
    e3@{ animate: true }
    e4@{ animate: true }
    classDef you fill:#E3EAF2,stroke:#2F5D8A,stroke-width:2px,color:#1B1A17
    classDef app fill:#FFFFFF,stroke:#2F5D8A,stroke-width:2px,color:#1B1A17
    class reader you
    class demo app
```

Two processes run in one container. [tinkerdown](https://github.com/livetemplate/tinkerdown) serves the Markdown in `content/` as pages. The site binary, `cmd/site`, serves every demo app from `examples/` under `/apps/`.

A page places a demo with an `embed-lvt` code fence that names the app's path, such as `/apps/counter/`. tinkerdown fetches the app's HTML from the site binary and puts it in the page. Because tinkerdown also proxies `/apps/` to the site binary, the demo's clicks and its WebSocket reach the app itself.

On every pull request, CI builds the container and runs the browser tests against it. A push to `main` deploys it to fly.io.

## The pattern catalog

```lvt
<div lvt-source="patterns">
    {{if .Error}}
    <p><mark>{{.Error}}</mark></p>
    {{else}}
    <p data-test="meta-summary">
        Right now: <strong>{{len .Data}}</strong> pattern categories.
    </p>
    {{end}}
</div>
```

The server filled in that number from a JSON endpoint on the site binary, `/apps/ui-patterns/api/index.json`. The [UI pattern catalog](/recipes/ui-patterns/) is the same kind of block, an `lvt` code fence whose `lvt-source="patterns"` attribute names a source in the site's `tinkerdown.yaml`:

```yaml
sources:
  patterns:
    type: rest
    from: http://localhost:9091/apps/ui-patterns/api/index.json
    result_path: categories
    cache:
      ttl: 5m
```

tinkerdown fetches the JSON on the server and keeps it for five minutes. A new pattern can take that long to appear in the catalog.

## Live releases

```lvt
<div lvt-source="releases" class="releases-feed">
    {{if .Error}}
    <p><mark>Could not fetch releases: {{.Error}}</mark></p>
    <p>The GitHub API rate-limits unauthenticated requests to 60/hour. If you're seeing this and the docs site has been busy, try again in a few minutes — or visit <a href="https://github.com/livetemplate/livetemplate/releases">the releases page directly</a>.</p>
    {{else if not .Data}}
    <p>No releases found.</p>
    {{else}}
    <p data-test="releases-summary">Showing the latest <strong>{{len .Data}}</strong> releases of <code>livetemplate/livetemplate</code>.</p>
    <table>
        <thead>
            <tr><th>Tag</th><th>Published</th><th>Highlights</th></tr>
        </thead>
        <tbody>
            {{range .Data}}
            <tr data-test="release-row" data-tag="{{.TagName}}">
                <td><a href="{{.HtmlUrl}}"><strong>{{.TagName}}</strong></a></td>
                <td>{{.PublishedAt}}</td>
                <td>
                    {{if .Name}}<em>{{.Name}}</em>{{end}}
                </td>
            </tr>
            {{end}}
        </tbody>
    </table>
    {{end}}
</div>
```

That table comes from the GitHub Releases API. The block is the same as the catalog's, bound to a source with a different URL:

```yaml
sources:
  releases:
    type: rest
    from: https://api.github.com/repos/livetemplate/livetemplate/releases
    cache:
      ttl: 1h
```

GitHub allows 60 requests an hour without a token. Because of the one-hour cache, each machine asks once an hour.

## Where the changelogs come from

The three [changelog](/changelog) pages are copies of each repository's `CHANGELOG.md`. When the library, the client or the CLI releases, `cmd/sync` copies the file and opens a pull request here. The docs repository is the only home of every other page.

## Next steps

- [How a page updates](/getting-started/mental-model): what happens between a click and a patch to the page.
- [UI pattern catalog](/recipes/ui-patterns/): the page the patterns source feeds.
- [Changelog](/changelog): release history for the library, the client and the CLI.
