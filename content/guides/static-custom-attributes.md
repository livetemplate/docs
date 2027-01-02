---
title: "Static custom attributes"
description: "Compile lvt-x:* handlers into plain JavaScript for a static page, without the LiveTemplate browser client or a server connection."
---

# Static custom attributes

Static custom attributes are compile-time, client-only handlers. The compiler turns them into a plain JavaScript file for a static page. The compiler adds no LiveTemplate browser client, attribute registry, WebSocket, fetch call, or server channel.

Use [Custom attributes](/guides/custom-attributes) when the browser client receives server renders or sends actions. Use this guide when the HTML and assets are already static and the behavior only needs the browser.

## Build a static attribute

Start with a marker in the template, a handler module, and a manifest. This example copies the attribute value when you click the button.

```html
<!-- templates/index.tmpl -->
<button lvt-x:copy="/docs/getting-started">Copy link</button>
<script defer src="/static/app.js"></script>
```

```js
// client/attributes/copy.js
export default {
  attribute: "lvt-x:copy",
  onElementAdded(element, ctx) {
    element.addEventListener("click", () => {
      void navigator.clipboard.writeText(ctx.value);
    }, { signal: ctx.signal });
  },
};
```

```json
{
  "template": "templates/index.tmpl",
  "output": "static/app.js",
  "attributes": [
    {
      "name": "lvt-x:copy",
      "module": "./attributes/copy.js",
      "kind": "element"
    }
  ]
}
```

Install the client package and esbuild, then run the compiler from the project root:

```bash
npm install --save-dev @livetemplate/client esbuild
npx lvt-compile-attributes --root .
```

The default manifest is `client/attributes.json`. The default template is `templates/index.tmpl`, and the default output is `static/app.js`. Module paths resolve relative to the manifest directory. Template and output paths resolve relative to `--root`.

The compiler reads the template, finds its markers, and bundles the handlers for those markers. The output is a standalone JavaScript IIFE with a top-level `'use strict';` directive. Load it with `defer` or at the end of `<body>`. It initializes when the browser evaluates it. It does not wait for `DOMContentLoaded`.

The compiler adds no `fetch` calls. A handler can still call browser APIs, so keep the handler offline when the page must make no requests after load.

## Use a page handler

An element handler runs once for each matching element. A page handler runs once when its marker is present. Use a page handler for state or listeners shared across the page.

```json
{
  "attributes": [
    {
      "name": "lvt-x:counter",
      "module": "./attributes/counter.js",
      "kind": "page"
    },
    {
      "name": "lvt-x:copy",
      "module": "./attributes/copy.js",
      "kind": "element",
      "after": ["lvt-x:counter"]
    }
  ]
}
```

```js
// client/attributes/counter.js
export default {
  attribute: "lvt-x:counter",
  setup({ root, wrapperRoot, scanRoot, signal }) {
    root.addEventListener("click", (event) => {
      // Handle clicks for the whole static page.
    }, { signal });
  },
};
```

The static bundle passes `document` as `root`, `wrapperRoot`, and `scanRoot`. The `signal` lasts for the page lifetime, including back/forward-cache restores.

Use `after` when one handler must initialize before another. Independent attributes keep their manifest order. The compiler rejects dependency cycles and dependencies that have no manifest entry.

## Know the static lifetime

Static handlers arm by attribute presence when the bundle evaluates. An empty value, such as `lvt-x:copy=""`, still arms the handler. Runtime `onElementAdded` handlers instead require a non-empty value.

`ctx.value` reads the current attribute value each time the handler accesses it. Pass `ctx.signal` to listeners and observers so they share the page lifetime.

The bundle snapshots every marker's elements before it directly requires any handler module. It then uses that same snapshot for every handler. This has four effects:

- A marker with no elements skips that handler's direct `require` and initialization.
- One handler cannot arm another handler by adding a marker later.
- Elements added after evaluation do not receive static handlers.
- Shared imports should not have side effects, because an active handler can initialize them.

Static handlers do not receive server renders, dynamic disarming, later DOM insertions, or `ctx.send`. Use runtime custom attributes when you need any of those behaviors.

## Mix runtime and static handlers

A page can use runtime and static handlers for different attribute names. List runtime-owned names in `exclude` so the static compiler leaves them alone:

```json
{
  "exclude": ["lvt-x:runtime-copy"],
  "attributes": [
    {
      "name": "lvt-x:static-copy",
      "module": "./attributes/static-copy.js",
      "kind": "element"
    }
  ]
}
```

Do not register the same name in both systems. The runtime attribute census only sees runtime registrations. It can report a static-only name as unclaimed when both clients load.

## Check the generated file

Run the check in CI after checking in the generated file:

```bash
npx lvt-compile-attributes --root . --check
```

The check compares bytes and reports a stale file instead of writing it. Equivalent LF and CRLF files pass in both normal compilation and check mode. Compilation writes other differences. `--check` reports them.

Use the same locked esbuild version for generation and checking. esbuild can change its output between releases. The compiler requires esbuild `>=0.25.10`; it is an optional peer dependency, so install it in the app that runs the compiler.

The compiler replaces changed files through a temporary `.lvt-attributes-` directory in the output directory, followed by an atomic rename. A failed write does not truncate the previous bundle.

## Reference

### Manifest fields

| Field | Default | Meaning |
|---|---|---|
| `template` | `templates/index.tmpl` | Full document or fragment to scan, relative to the project root |
| `output` | `static/app.js` | Generated JavaScript file, relative to the project root |
| `notice` | generated-file comment | JavaScript comments placed above the strict directive |
| `exclude` | none | Runtime-owned attribute names to leave out of the static bundle |
| `allowEmpty` | `false` | Allow an empty IIFE when the template has no static markers |
| `attributes` | required | Attribute definitions to register |

Each attribute definition supports:

| Field | Meaning |
|---|---|
| `name` | Marker name, such as `lvt-x:photo-zoom`. Names follow HTML case folding, and the compiler stores them in lowercase. |
| `module` | Module path relative to the manifest, or a package name that esbuild can resolve |
| `kind` | `element` for `onElementAdded(element, ctx)`, or `page` for `setup(ctx)` |
| `after` | Names that must initialize before this attribute |

Handler modules use a default export. Set its `attribute` field to the same name as the manifest entry. The TypeScript contracts require this field, but the compiler wires the handler by the manifest name and does not validate the field. Keep the two names aligned.

A name cannot appear in both `attributes` and `exclude`.

Treat the manifest as trusted build input. Its paths can reference files outside the project root without sandbox limits. Handler dependency graphs must produce only the configured JavaScript file. The compiler rejects additional esbuild outputs, such as CSS, rather than discarding them.

A template with no static markers fails by default instead of replacing an existing bundle. Set `allowEmpty: true` in the manifest, or pass `allowEmpty: true` to the Node API, when an empty IIFE is intentional.

The optional `notice` must contain only JavaScript comments, such as `/* Generated by my build. */` or `// Generated by my build`. The compiler rejects executable text. It always adds the strict-mode directive. The CLI also accepts `--notice TEXT`.

### Command line

```text
lvt-compile-attributes [--root DIR] [--manifest FILE] [--notice TEXT] [--check]
```

- `--root DIR` sets the project root. It defaults to the current directory.
- `--manifest FILE` sets the manifest path, absolute or relative to the root.
- `--notice TEXT` overrides the manifest notice.
- `--check` fails instead of writing when the output differs.
- `-h` and `--help` print the command help.

Unknown or malformed attributes, missing handler dependencies, and dependency cycles stop the build.

### Node API

```ts
import { compileAttributes } from "@livetemplate/client/dist/compiler/compile-attributes.js";

export async function build(): Promise<void> {
  const result = await compileAttributes({
    rootDir: ".",
    manifestPath: "client/attributes.json",
    check: true,
  });
  console.log(result.changed, result.outputPath, result.used);
}
```

DOM-enabled handler modules can import their contracts separately:

```ts
import type { ClientOnlyElementHandler } from "@livetemplate/client/dist/compiler/handler-types.js";
import type { ClientOnlyPageHandler } from "@livetemplate/client/dist/compiler/handler-types.js";
```

The Node API entry does not require DOM type libraries. It works with `lib: ["ES2020"]` and `skipLibCheck: false`.

## Appendix

### Template scanning

The scanner reads actual HTML attributes in full documents and fragment partials. It ignores prose, attribute values, comments, script and style contents, entity-escaped examples, and inert `<template>` contents.

Only literal markers reach the bundle. Markup emitted by Go actions is outside the scanner's contract. The scanner reads conditional source branches as a union. Every possible static marker needs a manifest entry, and the rendered snapshot determines which handlers initialize.

The scanner supports Go actions between tags and in quoted values, including comment trim markers. It ignores ordinary raw-text expressions when they cannot complete a closing-tag fragment. It rejects ambiguous actions in tag or attribute names, every non-comment action in unquoted values and HTML comments, conditional quoted values, and ambiguous positions between attributes.

Attribute names follow HTML case folding. `LVT-X:COPY` and `lvt-x:Copy` both address the manifest name `lvt-x:copy`.

HTML and Go whitespace are different. HTML includes form feed. Go trimming uses only space, tab, carriage return, and line feed. A non-breaking space is not HTML whitespace. Go-action normalization stops after 8 passes and reports an error with a source snippet if it cannot reach a stable result.

### Output contents

The generated bundle contains the used handler modules and their imports. The compiler adds no LiveTemplate browser runtime, attribute registry, `window.lvtAttributes`, WebSocket, fetch, or server channel. The compiler rejects unknown markers unless their names appear in `exclude`.

## Next steps

- [Custom attributes](/guides/custom-attributes): handlers that receive server renders and send actions.
- [TypeScript Client](/client/): the browser client and its API.
- [Client attributes](/reference/client-attributes): the built-in attributes.
