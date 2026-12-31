---
title: "SPA Navigation"
description: "A link with a new query updates the page over the WebSocket. The browser loads a link to a different path."
---

# SPA Navigation

A link that changes only the query updates the page without a reload. The browser loads every other link. There is no router to write.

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
    path e4@-->|No| load["The browser loads the page"]
    e1@{ animate: true }
    e2@{ animate: true }
    e3@{ animate: true }
    e4@{ animate: true }
    classDef browser fill:#DDF4FB,stroke:#00ADD8,stroke-width:2px,color:#0F1A2B
    classDef server fill:#FFF4B8,stroke:#C79A00,stroke-width:2px,color:#0F1A2B
    class press,path,nav,load browser
    class mount server
```

Both ways add the new address to the history.

<details class="more">
<summary>Edge cases</summary>

Without an open WebSocket, the browser also loads a link that changes only the query.

A click with Ctrl or Cmd opens a new tab. If the browser must load a link with a new query, add `lvt-nav:no-intercept`.

Chrome and Edge fetch the page of a link when the mouse button goes down. So [a link must not change data](/reference/navigate#a-link-to-a-different-path).

</details>

## Handler & state

```go include="/examples/patterns/handlers_navigation.go" region="spa-navigation"
```

```go include="/examples/patterns/state_navigation.go" region="spa-navigation-state"
```

## When to use

- Page-to-page navigation in a server-rendered app, with no client-side router.
- A mix of query-string links and links to other handlers.

## Next steps

- [Tabs](/recipes/ui-patterns/navigation/tabs): one group of query-string links.
- [Navigate](/reference/navigate): the message a same-path link sends.
