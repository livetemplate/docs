---
title: "SPA Navigation"
description: "Auto-intercept every link inside the LiveTemplate wrapper — same-pathname over WebSocket, cross-pathname via fetch + reconnect."
---

# SPA Navigation

Links inside the LiveTemplate wrapper change the page without a full reload. There's no router to write.

```embed-lvt path="/apps/ui-patterns/navigation/spa-navigation" upstream="http://localhost:9091" height="360px"
```

## Template

```html include="/examples/patterns/templates/navigation/spa-navigation.tmpl" region="spa-navigation"
```

```mermaid
%%{init: {"theme": "base", "themeVariables": {"primaryColor": "#FFFFFF", "primaryBorderColor": "#CED6DF", "primaryTextColor": "#0F1A2B", "lineColor": "#5A6472", "fontFamily": "Go, sans-serif", "fontSize": "15px"}}}%%
flowchart TD
    press["Click a link"] e1@--> path{"Same path?"}
    path e2@-->|Yes| nav["Navigate message over WebSocket"]
    nav e3@--> mount["Mount re-renders the page"]
    path e4@-->|No| fetch["Fetch the new page"]
    fetch e5@--> swap["Page swaps in"]
    e1@{ animate: true }
    e2@{ animate: true }
    e3@{ animate: true }
    e4@{ animate: true }
    e5@{ animate: true }
    classDef browser fill:#DDF4FB,stroke:#00ADD8,stroke-width:2px,color:#0F1A2B
    classDef server fill:#FFF4B8,stroke:#C79A00,stroke-width:2px,color:#0F1A2B
    classDef result fill:#D5F3F0,stroke:#00A29C,stroke-width:2px,color:#0F1A2B
    class press,path,nav,fetch browser
    class mount server
    class swap result
```

Both branches push the new URL onto the history.

<details class="more">
<summary>Edge cases</summary>

If the fetch fails, the browser loads the URL itself. Same-path links also fetch when the WebSocket isn't open, and Back and Forward always fetch.

The client skips links to another origin. For a same-origin link the browser should load itself, add `lvt-nav:no-intercept`.

</details>

## Handler & state

```go include="/examples/patterns/handlers_navigation.go" region="spa-navigation"
```

```go include="/examples/patterns/state_navigation.go" region="spa-navigation-state"
```

`Mount` reads `step` on each navigation. A value outside 1 to 3 keeps the current step, which is step 1 on a first load.

## When to use

- Page-to-page navigation in a server-rendered app, with no client-side router.
- A mix of query-string links and links to other handlers.

## Next steps

- [Tabs](/recipes/ui-patterns/navigation/tabs): one group of query-string links.
- [Navigate](/reference/navigate): the message a same-path link sends.
