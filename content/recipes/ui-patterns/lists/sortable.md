---
title: "Sortable List"
description: "Drag-and-drop reordering with native HTML5 drag events."
---

# Sortable List

The server keeps the order, so it survives a reload.

```embed-lvt path="/apps/ui-patterns/lists/sortable" upstream="http://localhost:9091" height="360px"
```

## Template

```html include="/examples/patterns/templates/lists/sortable.tmpl"
```

## Handler & state

```go include="/examples/patterns/handlers_lists.go" region="sortable"
```

```go include="/examples/patterns/state_lists.go" region="sortable-state"
```

The order lives on the [controller](/reference/controller-pattern#controller-and-state-types), where every session shares it, and a session's copy can be stale.

<details class="more">
<summary>What this demo leaves out</summary>

It is mouse only, with no keyboard path and no drop-zone highlight. Other open tabs see the new order on their next reload, not live. That needs a publish, as in [pubsub](/recipes/pubsub).

</details>

## When to use

- Lists where the order is the data: priorities, playlists, kanban columns.
- Native drag and drop without a drag library.

## Next steps

- [Delete Row](/recipes/ui-patterns/lists/delete-row): removing rows instead of moving them.
- [Keyboard Shortcuts](/recipes/ui-patterns/navigation/keyboard-shortcuts): `lvt-on:` for a key press.
