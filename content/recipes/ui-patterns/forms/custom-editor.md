---
title: "Custom Editor"
description: "An editor that a script owns, inside a form that the server owns."
---

# Custom Editor

Type in the editor and save. An update from the server does not touch the text that you type.

```embed-lvt path="/apps/ui-patterns/forms/custom-editor" upstream="http://localhost:9091" height="360px"
```

## Template

```html include="/examples/patterns/templates/forms/custom-editor.tmpl"
```

`lvt-ignore` tells the client to leave the editor alone after the first page. Without it, the answer to Save puts the old text over the words that you typed in the meantime.

A `contenteditable` element is not a form field. The browser fires `formdata` each time it reads a form, and the script adds the text there. Use such a listener only to add a value: the browser also reads forms at times when the user does not submit.

The script listens on `document`, so it works also if an update adds the form later.

## Handler & state

```go include="/examples/patterns/handlers_forms.go" region="custom-editor"
```

```go include="/examples/patterns/state_forms.go" region="custom-editor-state"
```

`lvt:"persist"` keeps the note, so a reload shows it in the editor again. Because the template escapes `{{.Note}}`, HTML in the note shows as text.

## When to use

- A rich text editor, a map or a chart that a JavaScript library draws.
- For plain text, use a `<textarea>`. It is a form field and needs no script.

## Next steps

- [`lvt-ignore`](/reference/client-attributes#skipping-updates-with-lvt-ignore): which parts the client leaves alone.
- [Custom attributes](/guides/custom-attributes): start a library from an attribute in the template.
