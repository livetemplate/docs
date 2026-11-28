---
title: "Progressive Enhancement"
description: "A runnable app showing the same LiveTemplate controller working with JavaScript disabled, HTTP fallback, and WebSocket mode."
source_repo: "https://github.com/livetemplate/docs"
source_path: "content/recipes/apps/progressive-enhancement.md"
---

# Progressive Enhancement

Run a todo app whose forms work with JavaScript and without it, from one controller and one template.

```embed-lvt path="/apps/progressive-enhancement/" upstream="http://localhost:9091" height="420px"
```

Add a todo. Then turn JavaScript off, reload, and add another. The first updates in place over the WebSocket. The second posts the form and reloads the page.

## The form

```html include="/examples/progressive-enhancement/progressive-enhancement.tmpl" region="add-form"
```

`name="add"` on the form and its button sends the submit to `Add` on the controller. With JavaScript, the client intercepts it. Without, the browser sends an ordinary POST.

## A POST without JavaScript

The server runs `Add`, then answers `303 See Other` to the same URL. The browser follows with a GET, so a refresh doesn't submit the form twice.

On a validation error there is no redirect. The server renders the page again with the errors inline.

<details class="more">
<summary>Flash messages across the redirect</summary>

`ctx.SetFlash("success", ...)` in `Add` puts the message in an `lvt-flash` cookie that lasts ten seconds. The GET after the redirect reads it, and the template shows it with `.lvt.Flash "success"`.

</details>

<details class="more">
<summary>Turning it off</summary>

It's on by default. Turn it off in code:

```go
tmpl, err := livetemplate.New("app", livetemplate.WithProgressiveEnhancement(false))
```

`LVT_PROGRESSIVE_ENHANCEMENT=false` does the same, but only in an app that passes `LoadEnvConfig()` through `ToOptions()`. This one doesn't.

With it off, a plain form POST gets the JSON update instead of a page.

</details>

## Next steps

- [Transports & Progressive Enhancement](/recipes/progressive-enhancement/) — the same app over HTTP too, and what each mode can't do.
- [HTTP Only](/recipes/apps/ws-disabled) — the client without a WebSocket.
- [Flash Messages](/recipes/apps/flash-messages) — more ways to show one-time notices.

## Appendix

### Running it

From the repository root:

```bash
go run ./examples/progressive-enhancement/cmd --dev
```

Open http://localhost:8080. `--dev` (or `LVT_DEV_MODE=true`) accepts any origin, so another localhost port works too.

### Files

- `examples/progressive-enhancement/controller.go` — state and actions
- `examples/progressive-enhancement/handler.go` — builds the handler
- `examples/progressive-enhancement/cmd/main.go` — the standalone server
- `examples/progressive-enhancement/progressive-enhancement.tmpl` — the template, with the same forms for both modes
- `examples/progressive-enhancement/progressive_enhancement_test.go` — e2e tests for all three modes
