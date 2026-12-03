---
title: "Contributing"
description: "Which LiveTemplate repo holds what, how to set each one up and run its tests, and how to add an example or a page to this site."
---

# Contributing

Find the repo your change belongs in, set it up, and run its tests. The last two sections cover this site: adding an example and adding a page.

## Which repo holds what

| Repo | Holds | Guide |
|---|---|---|
| [`livetemplate/livetemplate`](https://github.com/livetemplate/livetemplate) | the Go library | [CONTRIBUTING.md](https://github.com/livetemplate/livetemplate/blob/main/CONTRIBUTING.md) |
| [`livetemplate/client`](https://github.com/livetemplate/client) | the browser client, in TypeScript | [CONTRIBUTING.md](https://github.com/livetemplate/client/blob/main/CONTRIBUTING.md) |
| [`livetemplate/lvt`](https://github.com/livetemplate/lvt) | the `lvt` CLI, its generators and kits | [CONTRIBUTING.md](https://github.com/livetemplate/lvt/blob/main/CONTRIBUTING.md) |
| [`livetemplate/docs`](https://github.com/livetemplate/docs) | this site, and every example under `examples/` | [CONTRIBUTING.md](https://github.com/livetemplate/docs/blob/main/CONTRIBUTING.md) |

`livetemplate/examples` is a read-only archive. Examples live in the docs repo now.

Each guide has that repo's code style, commit format and release steps.

## The Go library

```bash
git clone https://github.com/livetemplate/livetemplate.git
cd livetemplate
./scripts/install-hooks.sh
go test -short ./...
go test ./...
```

You need Go 1.26, `golangci-lint` for the pre-commit hook, and Chrome for the browser tests. `-short` skips those.

Many tests compare output with files in `testdata/e2e/`. After a change you meant to make, rewrite them:

```bash
UPDATE_GOLDEN=1 go test -run TestTemplate_E2E -v
```

## The browser client

```bash
git clone https://github.com/livetemplate/client.git
cd client
npm install
./scripts/install-hooks.sh
npm test
npm run build
```

You need Node.js 18 or later. `npm test -- focus-manager` runs one test file. `npm run build` writes the browser bundle to `dist/livetemplate-client.browser.js`.

## The lvt CLI

```bash
git clone https://github.com/livetemplate/lvt.git
cd lvt
./scripts/install-hooks.sh
make test-fast
make test-commit
go build -o lvt .
```

You need Go 1.26. `make test-fast` runs the unit tests. `make test-commit` adds the HTTP tests and starts no browser. `make test-all` runs everything, and needs Docker.

To try `lvt` against a library change you haven't released, clone both repos side by side and add a workspace:

```bash
go work init ./livetemplate ./lvt
cd lvt && go test ./internal/...
```

The `make` targets set `GOWORK=off`, so they ignore the workspace and test against the released library.

## Add an example to this site

```bash
git clone https://github.com/livetemplate/docs.git
cd docs
cp -r examples/counter examples/foo
```

`examples/counter` is the smallest app. Rename its package and files, then check these four things:

1. **`handler.go`** exports `Handler(opts ...livetemplate.Option) http.Handler`.
2. **`cmd/main.go`** runs the app by itself: `go run ./examples/foo/cmd --dev`.
3. **`foo_test.go`** drives the app in Chrome with chromedp. `examples/greet-wall/wall_test.go` is one to copy.
4. **`cmd/site/main.go`** imports the package and mounts it:

```go
mux.Handle("/apps/foo/", http.StripPrefix("/apps/foo", foo.Handler(
    livetemplate.WithAllowedOrigins(allowedOrigins),
)))
```

Then run the tests. The docs repo needs `GOWORK=off` when it sits inside a Go workspace.

```bash
GOWORK=off go build ./...
GOWORK=off go test ./examples/foo
```

## Add a page to this site

````markdown
---
title: "Foo"
---

# Foo

```embed-lvt path="/apps/foo/" upstream="http://localhost:9091" height="200px"
```

```go include="/examples/foo/foo.go" lines="5-15"
```
````

Save it as `content/recipes/foo.md`, and add the path to `nav` in `content/tinkerdown.yaml`. The H1 has to match `title`.

- **Include code.** `include=` reads the lines from the example. A pasted snippet goes stale when the app changes, and no test notices.
- **Write plain English.** Apply the rules of the [Simple English skill](https://github.com/AminBlg/SimpleEnglish): short sentences, active voice, and one word for one meaning.
- **Leave the changelog pages alone.** A release overwrites them. Every other page belongs to this repo.

Preview it with two terminals, then validate and run the browser tests:

```bash
make site                                 # the example apps, on :9091
tinkerdown serve content/ --port 8084     # the site
make validate
make test-e2e-local
```

`make test-e2e-local` expects the site on port 8084.

## Next steps

- [How this site works](/recipes/how-this-site-works) — how a page embeds a running app.
- [Changelog](/changelog) — what each release changed.
