---
title: "lvt testing helpers"
description: "Test an app in a real browser with lvttest: start the server and Chrome, assert on the page, read console logs and WebSocket messages, or start only the server."
---

# lvt testing helpers

`github.com/livetemplate/lvt/testing` starts your app and a headless Chrome, and gives you assertions on the rendered page, the browser console and the WebSocket messages. This page shows a browser test first, then `StartServer` for tests that only need the server.

## Write a browser test

```bash
go get github.com/livetemplate/lvt/testing
```

```go
package main

import (
    "testing"

    lvttest "github.com/livetemplate/lvt/testing"
)

func TestHome(t *testing.T) {
    if testing.Short() {
        t.Skip("browser test")
    }

    test := lvttest.Setup(t, &lvttest.SetupOptions{AppPath: "./main.go"})
    defer test.Cleanup()

    if err := test.Navigate("/"); err != nil {
        t.Fatal(err)
    }

    assert := lvttest.NewAssert(test)
    if err := assert.PageContains("Welcome"); err != nil {
        t.Error(err)
    }
    if err := assert.NoConsoleErrors(); err != nil {
        test.Console.PrintErrors()
        test.WebSocket.PrintLast(10)
        t.Error(err)
    }
}
```

`Setup` builds the app, runs it on a free port and starts Chrome. `Navigate` loads the path and waits for the WebSocket to connect. `Cleanup` stops Chrome, and the server stops when the test ends.

Every assertion returns an `error` and never fails the test itself. The catch is to check each one. An assertion you don't check passes silently.

`Setup` runs Chrome in Docker (`chromedp/headless-shell`) unless you ask for a local one:

```go
test := lvttest.Setup(t, &lvttest.SetupOptions{
    AppPath:    "./main.go",
    ChromeMode: lvttest.ChromeLocal,
    ChromePath: "/Applications/Google Chrome.app/Contents/MacOS/Google Chrome",
})
```

| `SetupOptions` field | Default | What it sets |
|---|---|---|
| `AppPath` | | What `go build` compiles, such as `./main.go`. |
| `BinaryPath` | | A server binary you built already. Skips the build. |
| `Port` | a free port | The server's port. |
| `Timeout` | 60s | The time limit for the whole test. |
| `ChromeMode` | `ChromeDocker` | `ChromeDocker` or `ChromeLocal`. |
| `ChromePath` | found by `chromedp` | The Chrome binary for `ChromeLocal`. |

## Assertions

```go
assert := lvttest.NewAssert(test)

// Page text
assert.PageContains("text")
assert.PageNotContains("text")

// Elements
assert.ElementExists("selector")
assert.ElementNotExists("selector")
assert.ElementVisible("selector")
assert.ElementHidden("selector")
assert.ElementCount("selector", 5)
assert.TableRowCount(10) // counts "tbody tr"

// Text, attributes, classes, form fields
assert.TextContent("selector", "exact text")
assert.TextContains("selector", "substring")
assert.AttributeValue("selector", "data-id", "123")
assert.HasClass("selector", "active")
assert.NotHasClass("selector", "disabled")
assert.FormFieldValue("input[name='email']", "test@example.com")

// Health
assert.WebSocketConnected()
assert.NoTemplateErrors()
assert.NoConsoleErrors()
```

## Console logs and WebSocket messages

`Setup` records both from the moment the browser starts:

```go
test.Console.GetLogs()
test.Console.GetErrors()
test.Console.PrintErrors()

test.WebSocket.GetMessages()
test.WebSocket.GetSent()
test.WebSocket.GetReceived()
test.WebSocket.FindMessage("pattern")
test.WebSocket.WaitForMessage("pattern", 2*time.Second)
test.WebSocket.Print()
```

For anything else, `test.Context` is a `chromedp` context. Run your own actions on it with `chromedp.Run`.

## Fill and submit a form

```go
crud := lvttest.NewCRUDTester(test, "/products")

err := crud.Create(
    lvttest.TextField("name", "Widget"),
    lvttest.TextAreaField("description", "A small widget"),
    lvttest.FloatField("price", 29.99),
    lvttest.IntField("quantity", 100),
    lvttest.BoolField("enabled", true),
    lvttest.SelectField("category", "Electronics"),
)

err = crud.VerifyExists("Widget")
err = crud.VerifyNotExists("Gadget")
rows, err := crud.GetTableRows()
```

`Create` fills each input by its `name`, then clicks the page's first `button[type="submit"]`. `VerifyExists` looks for the text anywhere on the page.

### Edit and delete a record

```go
err = crud.Edit("42", lvttest.TextField("name", "Widget v2"))
err = crud.Delete("42")
```

Both take the record's id and find its button by action and `data-id`: `button[name="edit"][data-id="42"]`, or an element with `lvt-on:click="edit"` and the same `data-id`.

`Edit` waits for the update form to show that record, fills the fields inside `form[name="update"]`, submits, and returns when the form is gone. A form that stays open, after a validation error for example, is an error.

`Delete` opens the record's edit form first when the delete button lives there, as it does in a generated resource. It accepts the `confirm()` prompt and returns when the record's buttons are gone.

`Edit` needs the row's edit button, so it works with the default modal edit mode and not with `--edit-mode page`.

## Test a modal

```go
modal := lvttest.NewModalTester(test).
    WithModalSelector("#edit-modal").
    WithOpenSelector("button[name='edit']").
    WithCloseSelector("#edit-modal button[aria-label='Close']")

err := modal.Open()
err = modal.WaitForOpen(2 * time.Second)
err = modal.VerifyVisible()
err = modal.FillForm(lvttest.TextField("name", "New name"))
err = modal.ClickButton("Save")
err = modal.WaitForClose(2 * time.Second)
```

`OpenByAction` and `CloseByAction` click by action name in place of a selector. Each clicks the first `button[name="<action>"]` or element with `lvt-on:click="<action>"`:

```go
modal := lvttest.NewModalTester(test).WithModalSelector("#edit-modal")

err := modal.OpenByAction("edit")
err = modal.CloseByAction("cancel_edit")
```

A generated resource's Add button opens its dialog with the browser's own `command="show-modal"`, not an action. Use `WithOpenSelector` and `Open` for that one.

## Wait for the page

Use a wait in place of a sleep. Each one is a `chromedp` action:

```go
err := chromedp.Run(test.Context,
    lvttest.WaitForText("#status", "Saved", 2*time.Second),
    lvttest.WaitForCount("tbody tr", 3, 2*time.Second),
    lvttest.WaitFor("document.querySelector('#modal').hidden", 2*time.Second),
    lvttest.WaitForWebSocketReady(5*time.Second),
)
```

`WaitFor` takes any JavaScript expression and waits until it is true.

## Start only the server

`StartServer` builds your server, runs it on a free port, waits until it answers, and stops it when the test ends. Use it when you drive the browser or an HTTP client yourself.

```go
srv := lvttest.StartServer(t, lvttest.ServerOptions{
    Package:     "./cmd",                      // what `go build` compiles
    Env:         []string{"MOUNT_PATH=/app/"}, // added after PORT and LVT_DEV_MODE=true
    ReadyPath:   "/app/",                      // polled until it answers
    ReadyStatus: http.StatusOK,                // 0 accepts any status
})
resp, err := http.Get(srv.URL + "/app/")
```

| `ServerOptions` field | Default | What it sets |
|---|---|---|
| `Package` | | What `go build` compiles, such as `./cmd` or `main.go`, relative to the test's directory. |
| `BinaryPath` | | A binary you built already. Skips the build, and `StartServer` ignores `Package`. |
| `Port` | a free port | The port, passed to the server as `PORT`. |
| `Env` | | Extra environment variables. |
| `ReadyPath` | `/` | The path to poll. |
| `ReadyStatus` | any | The status that counts as ready. |
| `ReadyTimeout` | 10s | How long to wait for it. |

| `Server` field | What it holds |
|---|---|
| `Port`, `URL` | Where the server listens. `URL` is `http://localhost:<Port>`. |
| `Cmd` | The server process. |
| `Logs` | The server's stdout and stderr. A failed test prints them. |
| `Stop()` | Stops the server before the test ends. |

Because `go run` starts the compiled server as a child process, killing `go run` leaves the server running. `StartServer` runs the built binary itself, named `lvt-test-server`, so `pgrep -f lvt-test-server` after a test run should find nothing.

## Tests the generators write

`lvt gen resource` and `lvt gen view` write a `_test.go` next to each handler. It starts the app, connects a WebSocket and sends the page's actions, with no browser. `lvt gen auth` writes a browser test that needs Docker.

```bash
go test ./...                               # everything
go test -short ./...                        # skip the tests that start a server
go test ./app/auth -run TestAuthE2E -v      # the auth browser test
```

## Troubleshooting

- **Docker isn't running.** `Setup` fails with "Failed to start Docker Chrome". Start Docker, or use `ChromeLocal`.
- **`Navigate` times out.** It waits five seconds for the WebSocket. Print `test.Console.PrintErrors()` to see what the page logged.
- **A test passes or fails at random.** Replace the sleeps with the waits above, then print `test.WebSocket.Print()` to see which update arrived late.

## Next steps

- [lvt CLI](/cli/) — the generators that write these tests.
- [Forms and actions](/guides/standard-html-reactivity) — what a form submit sends, which the WebSocket log shows.
- [Observability](/guides/observability) — logs and metrics from the running server.
