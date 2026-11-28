---
title: "How a LiveTemplate Update Flows"
description: "A step-by-step view of a LiveTemplate action: browser event, controller method, server render, tree diff, and DOM patch."
source_repo: https://github.com/livetemplate/docs
source_path: content/recipes/architecture-flow.md
---

# How a LiveTemplate Update Flows

Follow one click from the browser to the controller and back as a patch to the page.

## The flow

```mermaid
%%{init: {"theme": "base", "themeVariables": {"primaryColor": "#FBFAF8", "primaryBorderColor": "#DCD8D0", "primaryTextColor": "#1B1A17", "lineColor": "#6B6862", "fontFamily": "IBM Plex Sans, sans-serif", "fontSize": "15px"}}}%%
flowchart TD
    s1["1. Click Save"]
    s2["2. Send it over the WebSocket"]
    s3["3. Route to Save()"]
    s4["4. Save() updates state"]
    s5["5. Render the template"]
    s6["6. Diff with the last render"]
    s7["7. Receive the patches"]
    s8["8. Patch the page"]
    s1 e1@--> s2
    s2 e2@--> s3
    s3 e3@--> s4
    s4 e4@--> s5
    s5 e5@--> s6
    s6 e6@--> s7
    s7 e7@--> s8
    e1@{ animate: true }
    e2@{ animate: true }
    e3@{ animate: true }
    e4@{ animate: true }
    e5@{ animate: true }
    e6@{ animate: true }
    e7@{ animate: true }
    classDef you fill:#E3EAF2,stroke:#2F5D8A,stroke-width:2px,color:#1B1A17
    classDef seen fill:#FFFFFF,stroke:#2F5D8A,stroke-width:2px,color:#1B1A17
    class s1 you
    class s8 seen
```

Steps 1 and 2 happen in the browser, 3 to 6 on the server, and 7 and 8 on the way back.

<details class="more">
<summary>Presenting this page as slides</summary>

The presentation-mode button at the top right hides the sidebar and shows one H2 section at a time; the arrow keys move between them.

</details>

## Clicking a button

```html
<form name="save-form">
    <input name="title" required>
    <button type="submit" name="Save">Save</button>
</form>
```

No `onclick`. The `@livetemplate/client` script catches the submit and sends the form data over the open WebSocket.

## Running the action

```go
func (c *NotesController) Save(state NotesState, ctx *livetemplate.Context) (NotesState, error) {
    state.Items = append(state.Items, Item{Title: ctx.GetString("title")})
    return state, nil
}
```

The button's name picks the method, so there is no route table. `Save` returns the new state, with no diffing or DOM code.

## Rendering and patching

```embed-lvt path="/apps/counter/" upstream="http://localhost:9091" height="220px"
```

Click `+1` with DevTools open at Network, then WS. The action frame goes up and a patch for one text node comes back.

<details class="more">
<summary>What a patch contains</summary>

The server renders the template against the new state and diffs it with the last render. The result is a short list of operations: replace an attribute, insert a child, remove a node. The client applies them to the live DOM in place, so focus, scroll position and running CSS animations survive.

</details>

## Next steps

- [Mental Model](/getting-started/mental-model) — the same cycle for every kind of update.
- [Your First App](/getting-started/your-first-app) — build this counter.
- [Todos](/recipes/todos/) — open it in two tabs to see an action reach the other tab.
- [Pubsub](/recipes/pubsub) — how `Subscribe` and `Publish` sync across tabs.
