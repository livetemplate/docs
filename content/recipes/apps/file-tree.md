---
title: "File Tree"
description: "A directory tree rendered by a template that invokes itself — the recursive shape template inlining cannot express, with updates that scope to a single leaf instead of re-sending the branch."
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

Each `<li>` takes its `data-key` from the full path, not the name. Two `README.md` files in different folders are different nodes, and a key on the name would let the diff move the wrong row.

<details class="more">
<summary>Why recursion failed before v0.19.0</summary>

LiveTemplate inlines `{{template}}` calls when it parses: it splices the invoked body into the caller and gets one flat template to split into statics and dynamics. A call to itself never stops expanding, so the parser rejected recursion.

From v0.19.0, the parser finds templates that reach themselves and leaves those calls un-inlined. It evaluates them at build time as nested tree nodes, which keeps the recursive part inside the reactive tree instead of falling back to plain HTML.

</details>

<details class="more">
<summary>How a change deep in the tree stays small</summary>

The recursion produces nested structure, so a change diffs against it. Starring `query.go`, four levels down, sends an update addressed to that one node. The sibling `migrate.go` keeps its DOM node, and the end-to-end test checks that.

Before per-leaf diffing, a change under a branch re-sent the whole branch. On a five-level tree that was about 100 times the bytes of the change.

</details>

<details class="more">
<summary>The depth limit</summary>

Data that refers to itself would recurse forever, so invocation depth stops at 128 by default with an error instead of a stack overflow. Raise it with `WithMaxTemplateDepth(n)`, or `LVT_MAX_TEMPLATE_DEPTH` through `LoadEnvConfig`, only when the data is that deep. The [template support matrix](/reference/template-support-matrix#recursion-depth) covers the rest, including why a cap set too low can go unnoticed on first render.

</details>

## Next steps

- [Sortable List](/recipes/ui-patterns/lists/sortable) — keyed rows that the user reorders.
