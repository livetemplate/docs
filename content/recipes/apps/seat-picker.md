---
title: "Seat Picker"
description: "A seat-booking hall shared by everyone viewing it: each person sees the others' selections live over a shared pubsub topic, with no JavaScript of your own."
source_repo: "https://github.com/livetemplate/docs"
source_path: "content/recipes/apps/seat-picker.md"
---

# Seat Picker

Build a seat map that several people book at once, where each person sees the others' picks as they happen.

## Try it

```embed-lvt path="/apps/seat-picker/" upstream="http://localhost:9091" height="560px"
```

Everyone viewing this page shares the hall. Open it in a second browser, join under another name, and pick a seat in one: it turns grey in the other.

## Two users, one seat map

```mermaid
%%{init: {"theme": "base", "themeVariables": {"primaryColor": "#FBFAF8", "primaryBorderColor": "#DCD8D0", "primaryTextColor": "#1B1A17", "lineColor": "#6B6862", "fontFamily": "IBM Plex Sans, sans-serif", "fontSize": "15px"}}}%%
flowchart TD
    a["Alice clicks A5"] e1@--> b["SelectSeat holds A5 for Alice"]
    b e2@--> c["Alice sees A5 as hers"]
    b e3@--> d["Publish Refresh to event/main"]
    d e4@--> e["Refresh runs on Bob's connection"]
    e e5@--> f["Bob sees A5 greyed out"]
    e1@{ animate: true }
    e2@{ animate: true }
    e3@{ animate: true }
    e4@{ animate: true }
    e5@{ animate: true }
    classDef you fill:#E3EAF2,stroke:#2F5D8A,stroke-width:2px,color:#1B1A17
    classDef seen fill:#FFFFFF,stroke:#2F5D8A,stroke-width:2px,color:#1B1A17
    class a you
    class c,f seen
```

`SelectSeat` updates Alice's own view, and the [publish](/recipes/pubsub) runs `Refresh` for everyone else.

## The seat buttons

```html
<!-- pick a seat -->
<button class="seat available" name="selectSeat" value="A5">A5</button>

<!-- a seat someone else is holding: disabled, greyed, no action -->
<button class="seat held" type="button" value="B3" disabled>B3</button>

<!-- confirm your held seats -->
<button name="confirm">Book 2 seats</button>
```

Each seat is a button whose `value` carries the seat id, which `SelectSeat` reads with `ctx.GetString("value")`. The markup has no `lvt-*` attributes.

## A topic every user shares

```go include="/examples/seat-picker/seatpicker.go" lines="387-389"
```

```go include="/examples/seat-picker/seatpicker.go" lines="159-167"
```

```go include="/examples/seat-picker/seatpicker.go" lines="197-217"
```

Every connection subscribes to `event/main` in `Mount`, and every change publishes `Refresh` to it. `SelfTopic()` would reach only the clicker's own tabs. A named topic reaches every session, once the [topic ACL](/recipes/pubsub#allowing-a-named-topic) admits it.

## Who owns a seat

A seat belongs to the visitor's [session group](/guides/sessions), `ctx.GroupID()`. The name they type is only a label.

<details class="more">
<summary>Why not key on the name</summary>

Anyone can type "Alice". If the name owned the seat, anyone could release Alice's seats. The group ID is hard to guess, and the server reads it from the request on every action, so it never sits in the state the client sends back. In an app with sign-in, key on the user id the same way. Two browsers are two sessions, and so two owners.

</details>

## Conflicts and holds

`tryHold` refuses a seat that anyone else holds or has booked. When two people click the same seat, the server settles it: one gets the hold, the other sees "Seat A5 was just taken by someone else." A hold lasts 45 seconds, and the next action from anyone clears the expired ones.

## Next steps

- [Presence and Sync](/recipes/ui-patterns/realtime/presence) — who else is on the page, on the same kind of topic.
- [Chat](/recipes/apps/chat) — a message list on the controller.
- [Scaling](/guides/scaling) — a publish that has to reach more than one server.

## Appendix

### Run it

```bash
cd examples/seat-picker
GOWORK=off go run ./cmd
```

Open it in two different browsers, join under two names, and pick seats. The full source is in [`examples/seat-picker/`](https://github.com/livetemplate/docs/tree/main/examples/seat-picker).
