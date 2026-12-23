---
title: "Read an update"
description: "See the message of each update, the rule that made each part of it, and if the page in the browser is correct."
---

# Read an update

LiveTemplate can write a record of each update of your app. A record says if the page in the browser is correct, how many bytes each change has, and why the server sent it.

## Try it

```embed-lvt path="/apps/update-readout/" upstream="http://localhost:9091" height="640px"
```

Click a button. The message has only the change, and not the full list. The record names the rule for each change.

- A **slot** is a location in the template for a value. In this template, the list is in slot 0.
- A **rule** is one "if this, do that" in the code of LiveTemplate. `l2` is the name of the rule that updates a row.

"Change nothing" sends an empty message.

## Turn it on for your app

Put `LVT_INSPECT=log` before the command that starts your app. You do not change the code:

```bash
LVT_INSPECT=log go run .
```

Then use the app in a browser. The records go to stderr:

```text
update 2 of counter: increment, 86 bytes
  The page is correct.
  slot 0, the text in <p>: 3 bytes
    c8 sent: the new value
       because the value changed
  reply and number: 83 bytes
```

The browser sends its page back after each update. The server compares it with the page that Go's `html/template` makes from the same data.

**CAUTION:** Do not use `LVT_INSPECT` in an app with real users. Each browser then sends its full page back, and the updates are slower.

The log has the keys of your rows. It has no other value of your app.

## What the second line means

| The log says | What to do |
|---|---|
| `The page is correct.` | If you see wrong data, look at the action, the state and the template. LiveTemplate showed what they say. If all slots are `not sent: equal`, the action did not change the state. |
| `THE PAGE IS WRONG.` | Read the places below it. If a rule says `NOT sent`, it is a bug in LiveTemplate: [report it](https://github.com/livetemplate/livetemplate/issues). If no rule says this, a script of your app probably changed the page. Put [`lvt-ignore`](/reference/client-attributes) on an element that the script owns. |
| `TOO LARGE.` | More than half of the message did not change. The page is correct. Rule `j1` is the usual cause: when one value of a row changes, the server sends all values of the row. If a rule sends the full list, look for two rows with the same key. |
| Something else | The next line says why the server has no page to compare. |

## Use the records in a test

`WithInspect` gives the records to your code:

```go include="/examples/update-readout/controller.go" region="readout"
```

In a browser test, start your app with `WithInspect(rec)`, click, and read `rec.Records()`. A record has the verdict `correct`, `wrong` or `too-large`.

## See the update on a page

The recorder is also a web page. It shows each step of an update, with the page before, the page after and the correct page. Serve it only on your own computer:

```go
rec := inspect.NewRecorder(inspect.Info{}, nil)
tmpl := livetemplate.Must(livetemplate.New("app", livetemplate.WithInspect(rec)))
go func() { log.Fatal(http.ListenAndServe("127.0.0.1:8091", rec)) }()
```

To look at an app that has this page already, run the example of LiveTemplate:

```bash
git clone https://github.com/livetemplate/livetemplate
cd livetemplate
go run ./cmd/inspect-example
```

Open the two addresses that it prints.
