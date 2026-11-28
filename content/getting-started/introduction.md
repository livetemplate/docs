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

```mermaid
%%{init: {"theme": "base", "themeVariables": {"primaryColor": "#FBFAF8", "primaryBorderColor": "#DCD8D0", "primaryTextColor": "#1B1A17", "lineColor": "#6B6862", "fontFamily": "IBM Plex Sans, sans-serif", "fontSize": "15px"}}}%%
flowchart TD
    press["Click #lt;button name=increment#gt;"] e1@--> method["Increment() returns the new state"]
    method e2@--> render["Server renders the template again"]
    render e3@--> patch["Browser patches only what changed"]
    e1@{ animate: true }
    e2@{ animate: true }
    e3@{ animate: true }
    classDef you fill:#E3EAF2,stroke:#2F5D8A,stroke-width:2px,color:#1B1A17
    classDef seen fill:#FFFFFF,stroke:#2F5D8A,stroke-width:2px,color:#1B1A17
    class press you
    class patch seen
```

You add an `lvt-*` attribute only for behavior HTML can't express, such as a debounce or a keyboard shortcut.

## When to use it

Use it for apps in Go with live behavior: forms with inline validation, sync across tabs, live dashboards and views shared between users. The same app keeps [working with JavaScript turned off](/recipes/progressive-enhancement/).

It suits canvas editors, offline-first apps and animation-heavy UIs less well, because their logic belongs in the browser.

<details class="more">
<summary>Why keep the state on the server</summary>

A client framework such as React can do the same job, and for a canvas editor it's the better choice. For a settings page, though, it means keeping two copies of the same data in sync: one in the browser and one on the server. LiveTemplate keeps one copy, on the server.

</details>

## How it compares

It renders HTML on the server and sends updates over a WebSocket, like Phoenix LiveView, with ordinary form markup, like htmx. The [comparison on the home page](/#compare) says where htmx, templ, Alpine.js, LiveView and React are each the better choice.

## Next steps

- **[Install](/getting-started/install)** — add LiveTemplate to a Go module.
- **[Your First App](/getting-started/your-first-app)** — build a counter in about ten minutes.
- **[Mental Model](/getting-started/mental-model)** — how a click becomes a patch to the page.
