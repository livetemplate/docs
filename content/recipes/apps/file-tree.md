---
title: "File Tree"
description: "A directory tree of any depth, rendered by a template that invokes itself. A change deep in the tree updates one node, and a depth limit stops data that refers to itself."
source_repo: "https://github.com/livetemplate/docs"
source_path: "content/recipes/apps/file-tree.md"
---

# File Tree

Render a directory tree of any depth with a template that invokes itself. The full source is [`examples/file-tree/`](https://github.com/livetemplate/docs/tree/main/examples/file-tree).

## Try it

```embed-lvt path="/apps/file-tree/" upstream="http://localhost:9091" height="520px"
```

Expand a folder or star a file. Each control is a plain `<button name="...">` inside a form, with no hand-written JavaScript.

## The template

```html include="/examples/file-tree/file-tree.tmpl" lines="30-50"
```

`node` renders one entry. For a directory, it loops over the children and invokes `node` again, to whatever depth the data goes.

Each `<li>` takes its [`data-key`](/getting-started/mental-model#lists-and-keys) from the full path, not the name. Two `README.md` files in different folders are different nodes, and a key on the name would let the diff move the wrong row.

A change deep in the tree stays small. Starring `query.go`, four levels down, sends an update addressed to that one node, and its sibling `migrate.go` keeps its DOM node.

<details class="more">
<summary>The depth limit</summary>

Data that refers to itself would recurse forever, so invocation depth stops at 128 by default with an error instead of a stack overflow. Raise it with `WithMaxTemplateDepth(n)`, or `LVT_MAX_TEMPLATE_DEPTH` through `LoadEnvConfig`, only when the data is that deep. The [template support matrix](/reference/template-support-matrix#recursion-depth) covers the rest, including why a cap set too low can go unnoticed on first render.

</details>

## Next steps

- [Sortable List](/recipes/ui-patterns/lists/sortable) — keyed rows that the user reorders.
- [Delete Row](/recipes/ui-patterns/lists/delete-row) — a keyed list that loses one row.
