---
title: "Skip validation with formnovalidate"
description: "Let one button on a form bypass server-side validation — a 'Save draft' next to 'Publish' — using the standard HTML formnovalidate attribute, honored with or without JavaScript and with no client code."
source_repo: https://github.com/livetemplate/docs
source_path: content/recipes/formnovalidate.md
---

# Skip validation with `formnovalidate`

Build a form with two buttons: **Publish** checks every rule, and **Save draft** saves whatever you have typed. The HTML attribute `formnovalidate` on the second button does it, in the browser and on the server.

## Try it

```embed-lvt path="/apps/draft-form/" upstream="http://localhost:9091" height="320px"
```

Leave the title empty and press **Publish**: the browser stops it as "required". Press **Save draft** with the same empty title, and it saves.

```mermaid
%%{init: {"theme": "base", "themeVariables": {"primaryColor": "#FBFAF8", "primaryBorderColor": "#DCD8D0", "primaryTextColor": "#1B1A17", "lineColor": "#6B6862", "fontFamily": "IBM Plex Sans, sans-serif", "fontSize": "15px"}}}%%
flowchart TD
    publish["Publish button"] e1@--> browser["Browser checks required fields"]
    browser e2@--> check["ctx.ValidateForm() checks them again"]
    check e3@--> result["Published, or a field error"]
    draft["Save draft (formnovalidate)"] e4@--> skip["ctx.ValidateForm() skips the rules"]
    skip e5@--> saved["Saved as a draft"]
    e1@{ animate: true }
    e2@{ animate: true }
    e3@{ animate: true }
    e4@{ animate: true }
    e5@{ animate: true }
    classDef you fill:#E3EAF2,stroke:#2F5D8A,stroke-width:2px,color:#1B1A17
    classDef seen fill:#FFFFFF,stroke:#2F5D8A,stroke-width:2px,color:#1B1A17
    class publish,draft you
    class result,saved seen
```

The server check runs even when a client skips the browser's.

## The form

```html include="/examples/draft-form/draft.tmpl" lines="14-19"
```

`required` on the input sets the rule for the browser and for the server. `formnovalidate` on `save-draft` turns both checks off for that button.

## The handlers

```go include="/examples/draft-form/draft.go" lines="21-48"
```

Both handlers call `ctx.ValidateForm()`. It returns `nil` straight away when the clicked button carries `formnovalidate` in your template.

It skips the form rules and nothing else. So put checks that must always hold, such as ownership, quotas and sanitizing input, in the handler outside `ValidateForm()`.

<details class="more">
<summary>How the server knows which button submitted the form</summary>

When it parses the template, the framework records every submit button that carries `formnovalidate` in the form schema (`FormSchema.NoValidateSubmitters`, keyed by the button's `name`). On each request it compares the button that submitted the form against that list.

The check uses the button, not the action, so it still works with `lvt-on:submit` routing, where the action and the button differ.

</details>

## Without JavaScript

```embed-lvt path="/apps/draft-form/no-js/" upstream="http://localhost:9091" height="320px"
```

This copy of the app runs with `WithWebSocketDisabled()`. With JavaScript off, the browser posts the form itself, and the server still skips validation for **Save draft**.

<details class="more">
<summary>How save-draft finds the SaveDraft method</summary>

Without JavaScript, the button's `name` is the action as it stands. Action names match in kebab-case, camelCase, snake_case and PascalCase, so `name="save-draft"` runs the Go method `SaveDraft` with no hidden `lvt-action` field.

</details>

## Next steps

- [Transports & Progressive Enhancement](/recipes/progressive-enhancement/) — how these form posts work without JavaScript, and their CSRF protection.
- [Recipes](/recipes/) — more apps built from plain HTML.
