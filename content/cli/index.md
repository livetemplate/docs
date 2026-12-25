---
title: "lvt CLI"
description: "Install lvt, create an app, generate pages, sign-in and migrations, run the dev server, and look up every command."
---

# lvt CLI

`lvt` creates a LiveTemplate app and generates the code you add to it: pages with a database table, pages without one, and sign-in. The [full command list](#all-commands) is at the end.

## Install

```bash
go install github.com/livetemplate/lvt@latest
lvt version
```

## Create an app

```bash
lvt new myapp
cd myapp
lvt gen resource posts title content published:bool
lvt migration up
go run cmd/myapp/main.go
```

Open `http://localhost:8080/posts`. The app keeps posts in a SQLite file, `app.db`.

`lvt new` writes this layout, and the generators add to it:

```
myapp/
├── cmd/myapp/main.go     # server, routes, middleware
├── app/
│   ├── home/             # home.go, home.tmpl
│   └── posts/            # posts.go, posts.tmpl, posts_test.go
├── database/
│   ├── db.go
│   ├── migrations/       # one file per schema change
│   ├── schema.sql
│   ├── queries.sql       # input to sqlc
│   ├── sqlc.yaml
│   └── models/           # Go code that sqlc generates
├── .lvtrc                # the kit and styles the generators use
└── .env.example
```

| Flag | Default | What it sets |
|---|---|---|
| `--module <name>` | the app name | The Go module path. |
| `--kit <kit>` | `multi` | `multi`: pages with a full HTML layout, Tailwind CSS. `single`: one page built from components, Tailwind CSS. `simple`: one `main.go` and one template, Pico CSS, no database. |
| `--styles <adapter>` | `tailwind` | `tailwind` or `unstyled`. |

`lvt new` warns when you create the app inside another Go module. Run it with `GOWORK=off go run cmd/myapp/main.go` there, or create the app outside the module.

## Generate a page with a table

```bash
lvt gen resource posts title content:text published:bool
lvt migration up
```

Every table gets an `id` and a `created_at` column, so do not pass either one.

| Type | Go type | SQL type | Form input |
|---|---|---|---|
| `string` | `string` | `TEXT` | text |
| `text` | `string` | `TEXT` | textarea |
| `int` | `int64` | `INTEGER` | number |
| `float` | `float64` | `REAL` | number |
| `bool` | `bool` | `BOOLEAN` | checkbox |
| `time` | `time.Time` | `DATETIME` | datetime-local |
| `email`, `url`, `phone`, `password` | `string` | `TEXT` | email, url, tel, password |
| `file`, `image` | `string` | `TEXT` | file, see [Uploads](/reference/uploads) |

A field with no type gets one from its name: `price` is a `float`, `published` is a `bool`, `content` is `text`, `published_at` is a `time`. Anything `lvt` does not recognize is a `string`.

Link a field to another table with `references`:

```bash
lvt gen resource comments post_id:references:posts author body
lvt gen resource audit_logs user_id:references:users:set_null action
```

Deleting a post deletes its comments. Add `:set_null`, `:restrict` or `:no_action` to change that.

| Flag | Default | What it does |
|---|---|---|
| `--pagination <mode>` | `infinite` | `infinite`, `load-more`, `prev-next` or `numbers`. |
| `--page-size <n>` | `20` | Rows per page. |
| `--edit-mode <mode>` | `modal` | Edit in a `modal` or on its own `page`. |
| `--parent <name>` | | Show this resource inside the parent's detail page. |
| `--searchable` | | Full-text search (SQLite FTS5) on the string fields. |
| `--with-authz` | | Record who owns each row and check permissions. Run `lvt gen auth` and `lvt gen authz` first. It works only with the table `users`. |
| `--skip-validation` | | Skip the checks `lvt` runs on the generated code. |

<details class="more">
<summary>How a name picks a type</summary>

`lvt` checks the exact name first, then the prefix or suffix.

| Type | Exact names | Prefix or suffix |
|---|---|---|
| `text` | `description`, `content`, `body` | |
| `int` | `age`, `count`, `quantity`, `views`, `likes`, `shares`, `year`, `rating` | `*_count`, `*_number`, `*id` |
| `float` | `price`, `amount`, `total`, `latitude`, `longitude` | `*_amount`, `*_total`, `*price` |
| `bool` | `enabled`, `active`, `visible`, `published`, `deleted`, `featured` | `is_*`, `has_*`, `can_*`, `should_*` |
| `time` | `created_at`, `updated_at`, `deleted_at`, `published_at`, `expires_at` | `*_at`, `*_time`, `*date` |
| `image` | `avatar`, `photo`, `picture`, `logo`, `thumbnail`, `icon`, `cover`, `banner`, `headshot` | |
| `file` | `document`, `attachment`, `resume`, `file`, `upload`, `certificate` | |

A bare `post_id` becomes an `int`. Write `post_id:references:posts` for a foreign key.

`lvt` also accepts these spellings: `str`, `textarea`, `longtext`, `integer`, `boolean`, `float64`, `decimal`, `datetime`, `timestamp` and `tel`.

</details>

## Generate a page without a table

```bash
lvt gen view dashboard
```

Use it for a page that keeps its state in memory or reads from somewhere other than the app's database.

## Generate authentication

```bash
lvt gen auth
lvt migration up
```

Open `http://localhost:8080/auth`. `lvt gen auth` adds sign-up, password sign-in, magic-link sign-in, email confirmation and password reset. It asks which of your resources need a signed-in user and wraps their routes in `RequireAuth`.

| It writes | What it holds |
|---|---|
| `app/auth/auth.go` | The controller and the handlers for `/auth`, `/auth/login`, `/auth/logout`, `/auth/magic`, `/auth/reset` and `/auth/confirm`. |
| `app/auth/auth.tmpl` | The sign-in page, styled with Tailwind CSS. |
| `app/auth/middleware.go` | `RequireAuth`, `RequireConfirmed`, `OptionalAuth` and `CurrentUser(r)`. |
| `app/auth/auth_e2e_test.go` | A browser test of every flow. It needs Docker. |
| `database/migrations/*_create_auth_tables.sql` | The `users` and `users_tokens` tables. |
| `main.go` (edited) | The routes above. |

Pass a struct name, and a table name if you want one, to change `User` and `users`:

```bash
lvt gen auth Account               # Account struct, accounts table
lvt gen auth Admin admin_users     # AdminController, admin_users table
```

Turn a feature off with a flag: `--no-password`, `--no-magic-link`, `--no-email-confirm`, `--no-password-reset`, `--no-sessions-ui` or `--no-csrf`. Keep at least one of password and magic link. `--no-password` also turns off the password reset.

The generated code prints every email to the server log. To send real email, replace `email.NewConsoleEmailSender()` in `newController` (`app/auth/auth.go`) with `email.NewSMTPEmailSenderFromEnv()`, and set `SMTP_HOST` and `EMAIL_FROM`. Set `BASE_URL` so the links in those emails point at your host.

While you develop, confirm an account without opening the email:

```bash
lvt auth confirm you@example.com
lvt auth list
```

[Authentication](/reference/authentication) covers how a signed-in user maps to a session.

### Limit sign-in attempts

The generated app limits sign-ins, sign-ups, magic links and password resets. The limit is the same over HTTP and over the WebSocket, and a page load does not count.

| Counted for | At once | Then |
|---|---|---|
| One IP address, all four actions together | 50 | one each second |
| One email at one IP address, sign-ins and sign-ups | 5 | one in 10 seconds |
| One email from all IP addresses, sign-ins and sign-ups | 50 | one each second |
| One email from all IP addresses, for each kind of mail | 5 | one in 10 seconds |

An IPv6 address counts as its `/64` network. Over the limit, the sign-in page shows "Too many requests". A link from an email still works.

Two environment variables change the first row. The other rows have no setting.

```bash
RATE_LIMIT_AUTH_RPS=1      # each second
RATE_LIMIT_AUTH_BURST=50   # at once
```

Each instance keeps its counts in memory, so a restart empties them.

Behind a proxy, the app reads the visitor's address from the first entry in `X-Forwarded-For`. The proxy must replace this header. If it only adds to it, a visitor can choose the address that the app counts. In nginx, this line replaces it:

```nginx
proxy_set_header X-Forwarded-For $remote_addr;
```

<details class="more">
<summary>On Fly.io</summary>

Fly.io puts the visitor's address in [`Fly-Client-IP`](https://docs.fly.io/networking/request-headers). Add this middleware to `main.go`, and make it the first one in `chainMiddleware`:

```go
func clientAddress(next http.Handler) http.Handler {
    return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
        if ip := r.Header.Get("Fly-Client-IP"); ip != "" {
            r.RemoteAddr = net.JoinHostPort(ip, "0")
        }
        next.ServeHTTP(w, r)
    })
}
```

</details>

### Restyle the sign-in page

Edit `app/auth/auth.tmpl`. It is an ordinary template in your app, and `lvt` does not write to it again.

To change what `lvt gen auth` generates in the first place, copy the kit into your project and edit its auth template:

```bash
lvt kits customize multi
$EDITOR .lvt/kits/multi/templates/auth/template.tmpl.tmpl
rm -rf app/auth
lvt gen auth
```

Keep each form's `name` and each button's `name` when you change the markup. The names pick the controller method, as [Forms and actions](/guides/standard-html-reactivity) explains.

## Change the database schema

```bash
lvt migration create add_posts_subtitle   # new file in database/migrations/
lvt migration up                          # apply what is pending
lvt migration status
lvt migration down                        # roll back the last one
```

`up` and `down` run `sqlc generate` afterwards, so the Go code in `database/models/` matches the schema. After you add a column by hand, add it to `queries.sql`, the handler and the template too.

## Run the dev server

```bash
lvt serve
```

`lvt serve` runs your app, opens it in the browser at `http://localhost:3000`, and restarts the app when a `.go`, `.tmpl` or `.sql` file changes.

| Flag | Default | What it does |
|---|---|---|
| `--port`, `-p` | `3000` | The port to serve on. |
| `--host`, `-h` | `localhost` | The host to bind. |
| `--dir`, `-d` | `.` | The directory to serve. |
| `--mode`, `-m` | detected | `app`, `kit` or `component`. |
| `--no-browser` | | Do not open the browser. |
| `--no-reload` | | Do not reload the page on a change. |

Because `-h` is the host flag, `lvt serve -h` does not print help.

## Change what the generators write

A kit holds the templates that `lvt new` and `lvt gen` render. To change them for one project, copy the kit and edit the copy:

```bash
lvt kits customize multi
ls .lvt/kits/multi/templates    # app, auth, resource, view and more
lvt gen resource products name price
```

`lvt` looks for a kit in `.lvt/kits/<name>/` in the project, then in `~/.config/lvt/kits/<name>/`, then in its own binary. `lvt kits customize multi --global` copies to the second place, so the copy applies to every project.

## Install an AI agent

```bash
lvt install-agent --llm claude
```

`lvt install-agent` copies instructions for a coding assistant into the project. Without `--llm` it asks which one.

| `--llm` | Writes to |
|---|---|
| `claude` | `.claude/` |
| `copilot` | `.github/` |
| `cursor` | `.cursor/` |
| `aider` | `.aider/` |
| `generic` | `lvt-agent/` |

`--list` prints the choices, `--upgrade` refreshes an existing install, and `--force` overwrites one.

## All commands

| Command | What it does |
|---|---|
| `lvt new <name>` | Create an app. |
| `lvt new component <name>` | Scaffold a UI component. |
| `lvt gen resource <name> <field:type>...` | A page with a database table. |
| `lvt gen view <name>` | A page without a table. |
| `lvt gen schema <table> <field:type>...` | A table and its queries, with no page. |
| `lvt gen auth [Struct] [table]` | Sign-up, sign-in and the routes for them. |
| `lvt gen authz [table]` | Role-based permissions. |
| `lvt gen api <resource> <field:type>...` | JSON endpoints for a resource. |
| `lvt gen stack <provider>` | Deployment files, such as a `fly.toml`. |
| `lvt gen queue` | Background jobs, on River. |
| `lvt gen job <name>` | A background job handler. |
| `lvt gen task <name> [--schedule <interval>]` | A scheduled task. |
| `lvt migration up`, `down`, `status`, `create <name>` | Apply, roll back, list or create migrations. |
| `lvt resource list`, `describe <name>` | Show the tables and their columns. |
| `lvt seed <resource> [--count N] [--cleanup]` | Insert test rows (10 by default), or remove them first. |
| `lvt console` | Open `sqlite3` on the app's database. |
| `lvt auth confirm <email>`, `list` | Confirm a user's email, or list users. `--db <path>` picks the database. |
| `lvt serve` | The dev server. |
| `lvt parse <file.tmpl>` | Check a template file. |
| `lvt env generate`, `list`, `set <key> <value>`, `unset <key>` | Write `.env.example`, or read and change `.env`. |
| `lvt kits list`, `info <kit>`, `customize <kit>`, `create <name>`, `validate <path>` | Work with kits. |
| `lvt component list`, `eject <name>`, `eject-template <name> <template>` | See [Components](/cli/components). |
| `lvt styles list`, `info <name>`, `scaffold` | Show the style adapters, or write an unstyled CSS scaffold. |
| `lvt install-agent` | Instructions for a coding assistant. |
| `lvt version` | Print the version. |

Most commands print their flags with `--help`. `lvt --config <path> <command>` reads a config file other than the default.

## Next steps

- [Components](/cli/components): dropdowns, modals and tables to drop into a generated page.
- [Testing](/cli/testing): the helpers the generated tests use.
- [Introduction](/getting-started/introduction): the same model, written by hand.
- [Configuration](/reference/configuration): the settings a deployed app needs.
