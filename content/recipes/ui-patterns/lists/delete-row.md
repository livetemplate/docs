---
title: "Delete Row"
description: "Animated row removal."
---

# Delete Row

Deleting a row removes it from a table every visitor shares.

```embed-lvt path="/apps/ui-patterns/lists/delete-row" upstream="http://localhost:9091" height="380px"
```

## Template

```html include="/examples/patterns/templates/lists/delete-row.tmpl"
```

Each `<tr>` has a [`data-key`](/getting-started/mental-model#lists-and-keys).

## Handler & state

```go include="/examples/patterns/handlers_lists.go" region="delete-row"
```

```go include="/examples/patterns/state_lists.go" region="delete-row-state"
```

The rows live on the [controller](/reference/controller-pattern#controller-and-state-types). `Mount` copies the rows into the session's state on every connect, so deletions survive a reload.

Other visitors see a deletion on their next load. Showing it live takes a publish ([pubsub](/recipes/pubsub)).

## When to use

- Lists where rows go one at a time and the rest should stay put.

## Next steps

- [Large Table](/recipes/ui-patterns/lists/large-table): delete alongside filter, sort and append on 10,000 rows.
- [Sortable List](/recipes/ui-patterns/lists/sortable): move rows instead of removing them.
- [Animations](/recipes/ui-patterns/feedback/animations): the other entry animations.
