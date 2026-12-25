---
title: "How a page updates"
description: "What happens between a click and the patch: the method runs, the server renders the template again and sends the browser only the values that changed."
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
%%{init: {"theme": "base", "themeVariables": {"primaryColor": "#FFFFFF", "primaryBorderColor": "#CED6DF", "primaryTextColor": "#0F1A2B", "lineColor": "#5A6472", "fontFamily": "Go, sans-serif", "fontSize": "15px"}}}%%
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
    classDef browser fill:#DDF4FB,stroke:#00ADD8,stroke-width:2px,color:#0F1A2B
    classDef server fill:#FFF4B8,stroke:#C79A00,stroke-width:2px,color:#0F1A2B
    classDef result fill:#DDF5E6,stroke:#1F9D63,stroke-width:2px,color:#0F1A2B
    class press,send browser
    class method,render,diff server
    class patch result
```

A [publish](/recipes/pubsub) or [server push](/recipes/server-push) starts at the method instead.

## What the server sends

For `<h1>Counter: {{.Counter}}</h1>`, the first render sends:

```json
{"s": ["<h1>Counter: ", "</h1>"], "0": "1"}
```

Each click after that sends:

```json
{"0": "2"}
```

The statics under `"s"` are the HTML between template actions, and the browser keeps them. Statics come again when a part's structure changes, such as an `{{if}}` switching branch.

## Watching it happen

```embed-lvt path="/apps/counter/" upstream="http://localhost:9091" height="220px"
```

The client keeps a WebSocket open to the server. Open DevTools at Network, then WS, and click `+1`.

## Lists and keys

```html
{{range .Items}}
  <li data-key="{{.ID}}">{{.Title}}</li>
{{end}}
```

The key goes on the first tag of the row, in double quotes. An `id` works too, if there is no `data-key`. No other attribute counts, for example `data-id`. Without a key, the server makes a key from the content, so it sends an edited row in full, and the row can lose its focus and its state.

A key must not change while the row is on the page. If a new row gets its database ID only at the first save, and that ID is the key, the browser takes it for another row, and unsaved text in it is gone. Give such a row a `data-key` that it has from the start.

[Delete Row](/recipes/ui-patterns/lists/delete-row) shows a keyed list.

## Where the state lives

The state stays on the server, one copy per [session](/guides/sessions). With JavaScript off, the browser loads whole pages instead ([transports](/recipes/progressive-enhancement/)).

## Next steps

- [Install](/getting-started/install): the client tags, and the `lvt` CLI.
- [Forms and actions](/guides/standard-html-reactivity): buttons, forms and their data.

## Recipes and patterns

- [Delete Row](/recipes/ui-patterns/lists/delete-row): a keyed list that removes one row.
- [Highlight on Change](/recipes/ui-patterns/feedback/highlight): flash the part of the page a patch touched.
- [Large Table](/recipes/ui-patterns/lists/large-table): a 10,000-row table that filters, sorts and updates.

## Reference

- [Template Support](/reference/template-support-matrix): which template constructs the diff handles.
- [Limitations](/reference/limitations): what the model cannot do.
