---
title: "When to Reach for lvt-* (Decision Tree)"
description: "A decision tree for choosing plain HTML first and adding lvt-* attributes only when an interaction needs them."
---

# When to Reach for `lvt-*` (Decision Tree)

Walk this tree before you write the next interaction. It tells you whether plain HTML is enough (Tier 1: forms and links, no JavaScript) or the interaction needs an `lvt-*` attribute (Tier 2).

## The decision tree

```mermaid
%%{init: {"theme": "base", "themeVariables": {"primaryColor": "#FBFAF8", "primaryBorderColor": "#DCD8D0", "primaryTextColor": "#1B1A17", "lineColor": "#6B6862", "fontFamily": "IBM Plex Sans, sans-serif", "fontSize": "15px"}}}%%
flowchart TD
    start(["New interaction"]) e1@--> q1{"Does the user submit<br/>a form or follow a link?"}
    q1 e2@-->|Yes| t1a["Tier 1: a form or link.<br/>A controller method runs."]
    q1 e3@-->|"No, it fires on input,<br/>a key press or focus"| q2{"Does it need<br/>debounce or throttle?"}
    q2 e4@-->|Yes| t2a["lvt-on:input and a Change handler"]
    q2 e5@-->|No| q3{"Does the button need to change<br/>before the server answers?"}
    q3 e6@-->|Yes| t2b["lvt-el:setAttr or lvt-fx:*<br/>on the button"]
    q3 e7@-->|No| q4{"Should only one region<br/>update, without a full POST?"}
    q4 e8@-->|Yes| t2c["lvt-target or lvt-region<br/>around the partial"]
    q4 e9@-->|No| q5{"Does the user need to see<br/>a transition, such as a row fading in?"}
    q5 e10@-->|Yes| t2d["lvt-fx:animate or lvt-fx:highlight"]
    q5 e11@-->|No| t1b["Tier 1 anyway.<br/>Add lvt-* later, if a need comes up."]
    e1@{ animate: true }
    e2@{ animate: true }
    e3@{ animate: true }
    e4@{ animate: true }
    e5@{ animate: true }
    e6@{ animate: true }
    e7@{ animate: true }
    e8@{ animate: true }
    e9@{ animate: true }
    e10@{ animate: true }
    e11@{ animate: true }
    classDef you fill:#E3EAF2,stroke:#2F5D8A,stroke-width:2px,color:#1B1A17
    classDef seen fill:#FFFFFF,stroke:#2F5D8A,stroke-width:2px,color:#1B1A17
    class start,q1,q2,q3,q4,q5 you
    class t1a,t1b,t2a,t2b,t2c,t2d seen
```

Start at Tier 1. When a path ends at Tier 2, add the attribute to that element only, not to the whole page.

<details class="more">
<summary>Why each lvt-* attribute has a cost</summary>

Every Tier 2 attribute is a little JavaScript in the user's browser: something that can fail, race or pile up. So the attributes work per element, never as a page-wide mode. A page can be 95% Tier 1 with one `<input lvt-on:input>` for live search, and that is fine.

</details>

## Buttons inside a form

```html
<form method="POST">
    <button name="Save">Save</button>
</form>
```

A button inside a `<form>` needs no `lvt-on:click`. If it has `name="Save"`, submitting the form runs `Save`.

Tier 2 is for what forms and links can't do, not for everything a React app would do in the browser.

<details class="more">
<summary>How the diagram renders</summary>

The tree is a `mermaid` code block. The Mermaid runtime that ships with Tinkerdown draws it as SVG in the browser after `DOMContentLoaded`, with no template binding and no server round trip.

</details>

## Next steps

- [Progressive Complexity](/guides/progressive-complexity) — Tier 1 and Tier 2 in full.
- [Custom Attributes](/recipes/custom-attributes) — write your own `lvt-x:*` attribute.
