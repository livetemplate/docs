---
title: "Sortable List"
description: "Drag-and-drop reordering with native HTML5 drag events."
source_repo: "https://github.com/livetemplate/docs"
source_path: "examples/patterns/templates/lists/sortable.tmpl"
---

# Sortable List

Drag a row onto another to move it there. The server keeps the order, so it survives a reload.

```embed-lvt path="/apps/ui-patterns/lists/sortable" upstream="http://localhost:9091" height="360px"
```

## Template

```html include="/examples/patterns/templates/lists/sortable.tmpl"
```

Each `<li>` is `draggable` with three [`lvt-on:`](/guides/progressive-complexity#events-a-form-doesnt-send) bindings. The empty `dragstart` and `dragover` bindings let the client stash the row's `data-key` and accept the drop. `drop` sends `reorder` with both keys.

## Handler & state

```go include="/examples/patterns/handlers_lists.go" region="sortable"
```

```go include="/examples/patterns/state_lists.go" region="sortable-state"
```

`Reorder` reads `dragSourceKey` and `dragTargetKey` and moves the source item to the target's place under a mutex.

The order lives on the [controller](/reference/controller-pattern#controller-and-state-types), where every session shares it, and a session's copy can be stale. So `Reorder` copies the shared slice back into state every time.

<details class="more">
<summary>What this demo leaves out</summary>

It's mouse only, with no keyboard path and no drop-zone highlight. Other open tabs see the new order on their next reload, not live; that needs a publish, as in [pubsub](/recipes/pubsub). The client sets `dragSourceKey` only for a drag that started in the same app, so a drop from another page arrives with no source key.

</details>

## When to use

- Lists where the order is the data: priorities, playlists, kanban columns.
- Native drag and drop without a drag library.

## Next steps

- [Delete Row](/recipes/ui-patterns/lists/delete-row): removing rows instead of moving them.
- [Keyboard Shortcuts](/recipes/ui-patterns/navigation/keyboard-shortcuts): `lvt-on:` for a key press.
