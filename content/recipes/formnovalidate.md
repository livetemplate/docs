---
title: "Skip validation with formnovalidate"
description: "Let one button on a form bypass server-side validation — a 'Save draft' next to 'Publish' — using the standard HTML formnovalidate attribute, honored by the browser and by the server."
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

The server check runs even when a client skips the browser's, and with [JavaScript off](/recipes/progressive-enhancement/#with-no-javascript) too.

## The form

```html include="/examples/draft-form/draft.tmpl" lines="14-19"
```

`required` on the input sets the rule for the browser and for the server. `formnovalidate` on `save-draft` turns both checks off for that button.

## The handlers

```go include="/examples/draft-form/draft.go" lines="21-48"
```

Both handlers call [`ctx.ValidateForm()`](/reference/error-handling#rules-from-html-attributes). It returns `nil` straight away when the clicked button carries `formnovalidate` in your template.

It skips the form rules and nothing else. So put checks that must always hold, such as ownership, quotas and sanitizing input, in the handler outside `ValidateForm()`.

## Next steps

- [Inline Validation](/recipes/ui-patterns/forms/inline-validation) — the rules checked as the user types.
- [Login](/recipes/login/) — field errors and a flash on a sign-in form.
