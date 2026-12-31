---
title: "Clickable Row"
description: "A row that opens on a click, with a Delete button inside that only deletes."
---

# Clickable Row

A click anywhere on a row opens it. A click on its Delete button only deletes it.

```embed-lvt path="/apps/ui-patterns/lists/clickable-row" upstream="http://localhost:9091" height="420px"
```

## Template

```html include="/examples/patterns/templates/lists/clickable-row.tmpl"
```

The element nearest to the click wins, so the row does nothing when the click is on a button. No code has to stop the event.

The name is a button too, because the keyboard cannot reach a `<tr>`.

Give each row with an action or a form a [`data-key`](/getting-started/mental-model#lists-and-keys). If the list changes while an action waits, the action then still belongs to the row that the user clicked.

## Handler & state

```go include="/examples/patterns/handlers_lists.go" region="clickable-row"
```

```go include="/examples/patterns/state_lists.go" region="clickable-row-state"
```

A `Contact` is a struct with the texts `ID`, `Name` and `Email`. `ctx.GetString("value")` reads the `data-value` of the row and the `value` of a button in the same way.

## When to use

- Tables and lists where a row has one main action and a few small ones.
- If a click opens a different page, use a link on the name in place of `lvt-on:click`.

## Next steps

- [Delete Row](/recipes/ui-patterns/lists/delete-row): ask before the row goes.
- [One click runs one action](/reference/client-attributes#one-click-runs-one-action): the rule for links, labels and checkboxes.
