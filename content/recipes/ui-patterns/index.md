---
title: "UI Pattern Recipes"
description: "A catalog of focused LiveTemplate UI recipes for forms, lists, loading states, feedback, navigation, realtime, and search."
---

# UI Pattern Recipes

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
