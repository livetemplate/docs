---
title: "UI Pattern Recipes"
description: "A catalog of focused LiveTemplate UI recipes for forms, lists, loading states, feedback, navigation, realtime, and search."
---

# UI Pattern Recipes

Each pattern is one handler that shows one idiom, with a live demo and its template, handler and state source.

```lvt
<div lvt-source="patterns" class="patterns-catalog">
    {{if .Error}}
    <p><mark>Failed to load catalog: {{.Error}}.</mark></p>
    {{else}}
    <p data-test="catalog-summary">Loaded <strong>{{len .Data}}</strong> categories from the in-process patterns endpoint.</p>
    {{range .Data}}
    <section data-category="{{.Slug}}">
        <h2 id="cat-{{.Slug}}">{{.Name}}</h2>
        <ul>
            {{range .Patterns}}
            <li data-test="pattern-row" data-pattern-slug="{{.Slug}}">
                <a href="{{.Path}}"><strong>{{.Name}}</strong></a> — {{.Description}}
            </li>
            {{end}}
        </ul>
    </section>
    {{end}}
    {{end}}
</div>
```

## Appendix

### How this page works

The catalog above is one `lvt-source="patterns"` block, bound to a REST source in the site's `tinkerdown.yaml`:

```yaml
sources:
  patterns:
    type: rest
    from: http://localhost:9091/apps/ui-patterns/api/index.json
    result_path: categories
    cache:
      ttl: 5m
```

<details class="more">
<summary>What happens on each visit</summary>

1. The server renders a `<div class="loading">Connecting...</div>` placeholder.
2. The page opens a WebSocket to the docs server.
3. The server fetches `/apps/ui-patterns/api/index.json` from the recipes binary (`cmd/site`), cached for five minutes, and exposes the JSON as `.Data`.
4. The server renders the inner template with that data and patches it into the page.

The binary builds the catalog from `data.go` in [`docs/examples/patterns/`](https://github.com/livetemplate/docs/tree/main/examples/patterns), so a new pattern shows up here on the next deploy. If this catalog and a page at `/recipes/ui-patterns/<category>/<slug>` disagree, the package is right: open an issue or PR against [livetemplate/docs](https://github.com/livetemplate/docs).

</details>
