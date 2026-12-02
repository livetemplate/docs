---
title: "Install"
description: "Add LiveTemplate to a Go project with one go get, and load the browser client."
---

# Install

Add LiveTemplate to a Go module:

```bash
go get github.com/livetemplate/livetemplate
```

Then load the browser client in your template:

```html
<link rel="stylesheet" href="{{lvtClientStyleURL}}">
<script defer src="{{lvtClientScriptURL}}"></script>
```

The client loads from a CDN, so there's no npm step.

<details class="more">
<summary>Why the client URL names a version</summary>

`lvtClientScriptURL` and `lvtClientStyleURL` return the CDN URL of the client version that matches your server version, not `@latest`. Because the server and client don't check each other's version at runtime, an unpinned client could send messages an older server doesn't understand. The pinned version changes only when you upgrade the library with `go get -u`.

The library also exports the same URLs as constants, `livetemplate.ClientVersion`, `livetemplate.ClientScriptURL` and `livetemplate.ClientStyleURL`, for use outside a template. To serve the client from your own origin, see [Host the client yourself](#host-the-client-yourself).

</details>

## Install the lvt CLI (optional)

```bash
go install github.com/livetemplate/lvt/cmd/lvt@latest
lvt new myapp
cd myapp && lvt serve
```

`lvt` generates new apps with a database, login and routing already set up. The [CLI guide](/cli) lists every command.

## Next steps

- [Forms and actions](/guides/standard-html-reactivity) — buttons, forms and their data.
- [When HTML isn't enough](/guides/progressive-complexity) — when plain HTML is enough and when to add an `lvt-*` attribute.

## Reference

- [Server API (Go)](/reference/api) — `New`, `Handle`, `Context` and action dispatch.
- [Configuration](/reference/configuration) — environment variables and options.

## Appendix

### Host the client yourself

If your servers can't reach a public CDN, or your Content-Security-Policy blocks scripts from other origins, install the client at the matching version:

```bash
npm install @livetemplate/client@<version>   # match livetemplate.ClientVersion
```

Serve the files from your own origin, and point the template functions at them. Your functions replace the built-in ones by name, so no template changes:

```go
tmpl.Funcs(template.FuncMap{
    "lvtClientScriptURL": func() string { return "/assets/livetemplate-client.browser.js" },
    "lvtClientStyleURL":  func() string { return "/assets/livetemplate.css" },
})
```
