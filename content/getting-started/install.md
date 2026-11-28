---
title: "Install"
description: "Add LiveTemplate to a Go project with one go get, and load the browser client."
---

# Install

Add LiveTemplate to a Go module with one command. The browser client loads from a CDN, so there's no npm step.

## Add the library

```bash
go get github.com/livetemplate/livetemplate
```

## Load the browser client

Add these two tags to your template. Every template gets the functions `lvtClientScriptURL` and `lvtClientStyleURL`:

```html
<link rel="stylesheet" href="{{lvtClientStyleURL}}">
<script defer src="{{lvtClientScriptURL}}"></script>
```

They return a pinned CDN URL: the client version that matches your server version, not `@latest`. Because the server and client don't check each other's version at runtime, an unpinned client could send messages an older server doesn't understand. The pinned version changes only when you upgrade the library with `go get -u github.com/livetemplate/livetemplate`. Every example in these docs loads the client this way.

The URLs are also exported as constants, `livetemplate.ClientVersion`, `livetemplate.ClientScriptURL` and `livetemplate.ClientStyleURL`, if you need them outside a template.

### Host the client yourself

If your servers can't reach a public CDN, or your Content-Security-Policy blocks scripts from other origins, install the client at the matching version and serve it from your own origin:

```bash
npm install @livetemplate/client@<version>   # match livetemplate.ClientVersion
```

Then point the template functions at your copies with `Funcs`. Your functions replace the built-in ones by name, so you don't need to edit any template:

```go
tmpl.Funcs(template.FuncMap{
    "lvtClientScriptURL": func() string { return "/assets/livetemplate-client.browser.js" },
    "lvtClientStyleURL":  func() string { return "/assets/livetemplate.css" },
})
```

## Install the lvt CLI (optional)

The `lvt` CLI generates new LiveTemplate apps with a database, authentication and routing already set up. You don't need it to use the library.

```bash
go install github.com/livetemplate/lvt/cmd/lvt@latest
lvt new myapp
cd myapp && lvt serve
```

The [CLI guide](/cli) lists every command.

## Next steps

- **[Your First App](/getting-started/your-first-app)** — build a counter in about ten minutes, from a plain HTML form to sync across tabs.
- [Progressive Complexity](/guides/progressive-complexity) — when plain HTML is enough and when to add an `lvt-*` attribute.
- [How a LiveTemplate Update Flows](/recipes/architecture-flow) — what happens between a click and a DOM patch.
- [Server API reference](/reference/api) — `New`, `Handle`, `Context` and action dispatch.
