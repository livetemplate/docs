---
title: "Introduction"
description: "What LiveTemplate is and when to use it: interactive web apps written in Go's html/template, with the state kept on the server."
source_repo: https://github.com/livetemplate/docs
source_path: content/getting-started/introduction.md
---

# Introduction

You write an `html/template` and a small Go controller. A button in the template:

```html
<button name="increment">+1</button>
```

calls the controller method with the same name:

```go
func (c *CounterController) Increment(state CounterState, ctx *livetemplate.Context) (CounterState, error) {
    state.Count++
    return state, nil
}
```

The page shows the new state, which stays on the server.

## When to use it

Use it for Go apps with live forms, dashboards and views shared between users. Canvas editors and offline-first apps keep their logic in the browser, so a client framework suits them better ([comparison](/#compare)).

## Next steps

- **[Install](/getting-started/install)** — add it to a Go module.
- **[Your First App](/getting-started/your-first-app)** — build a counter.
- **[How a page updates](/getting-started/mental-model)** — from a click to a patch.
