---
title: "How a page updates"
description: "What happens between a click and the patch: the method runs, the server renders the template again and sends the browser only the values that changed."
source_repo: https://github.com/livetemplate/docs
source_path: content/getting-started/mental-model.md
---

# How a page updates

Follow one click from the browser to a Go method and back. Every update takes this path.

The page uses the counter from the [Introduction](/getting-started/introduction):

```html include="/examples/counter/counter.tmpl" lines="12-16"
```

The button calls this method:

```go include="/examples/counter-basic/counter.go" lines="18-21"
```

## The update cycle

```mermaid
%%{init: {"theme": "base", "themeVariables": {"primaryColor": "#FBFAF8", "primaryBorderColor": "#DCD8D0", "primaryTextColor": "#1B1A17", "lineColor": "#6B6862", "fontFamily": "IBM Plex Sans, sans-serif", "fontSize": "15px"}}}%%
flowchart TD
    press["Click +1"] e1@--> send["Client sends the action"]
    send e2@--> method["Increment() returns the new state"]
    method e3@--> render["Render the template"]
    render e4@--> diff["Diff against the last render"]
    diff e5@--> patch["Browser patches the changed text"]
    e1@{ animate: true }
    e2@{ animate: true }
    e3@{ animate: true }
    e4@{ animate: true }
    e5@{ animate: true }
    classDef browser fill:#E3EAF2,stroke:#2F5D8A,stroke-width:2px,color:#1B1A17
    classDef server fill:#FBF1DC,stroke:#A8741A,stroke-width:2px,color:#1B1A17
    classDef result fill:#E4F0E6,stroke:#3B7A4A,stroke-width:2px,color:#1B1A17
    class press,send browser
    class method,render,diff server
    class patch result
```

The first two steps run in the browser, the rest on the server. A [publish](/recipes/pubsub) or [server push](/recipes/server-push) starts at the method instead.

## What the server sends

For `<h1>Counter: {{.Counter}}</h1>`, the first render sends:

```json
{"s": ["<h1>Counter: ", "</h1>"], "0": "1"}
```

Each click after that sends:

```json
{"0": "2"}
```

The statics under `"s"` are the HTML between template actions, and the browser keeps them. After that, only changed dynamic values travel. Statics come again when a part's structure changes, such as an `{{if}}` switching branch.

## Watching it happen

```embed-lvt path="/apps/counter/" upstream="http://localhost:9091" height="220px"
```

Open DevTools at Network, then WS, and click `+1`. One frame goes up, and one changed value comes back.

<details class="more">
<summary>What the client does with it</summary>

The client patches the live page in place instead of replacing it, so a text input keeps its focus and cursor.

</details>

## Lists and keys

```html
{{range .Items}}
  <li data-key="{{.ID}}">{{.Title}}</li>
{{end}}
```

A list changes by operations on its items: append, prepend, insert, remove, update, reorder. Without a `data-key` (or `id`), an item is keyed by its content, so editing a row replaces it. [Delete Row](/recipes/ui-patterns/lists/delete-row) shows a keyed list.

## Where the state lives

The state stays on the server, one copy per [session](/guides/sessions). With JavaScript off, the browser loads whole pages instead ([transports](/recipes/progressive-enhancement/)).

## Next steps

- [Install](/getting-started/install) — the client tags, and the `lvt` CLI.
- [Forms and actions](/guides/standard-html-reactivity) — buttons, forms and their data.

## Recipes and patterns

- [Delete Row](/recipes/ui-patterns/lists/delete-row) — a keyed list that removes one row.
- [Highlight on Change](/recipes/ui-patterns/feedback/highlight) — flash the part of the page a patch touched.
- [Large Table](/recipes/ui-patterns/lists/large-table) — a 10,000-row table that filters, sorts and updates.

## Reference

- [Template Support](/reference/template-support-matrix) — which template constructs the diff handles.
- [Limitations](/reference/limitations) — what the model can't do.
