---
title: "Template Support"
---

# Template Support

A template can use everything that Go's `html/template` accepts, because `html/template` renders the first page and each [update](/getting-started/mental-model). An update sends only the values that changed. The tables below name the few exceptions.

| Mark | Meaning |
|------|---------|
| ✅ | Renders, and updates send only what changed |
| ❌ | `New` returns an error |

## Output and comments

| Construct | Status | Example | Notes |
|-----------|--------|---------|-------|
| Field | ✅ | `{{.Name}}` | |
| Nested field | ✅ | `{{.User.Name}}` | |
| The full state | ✅ | `{{.}}` | Shows each field, also one with `json:"-"` |
| Template comment | ✅ | `{{/* comment */}}` | A template holding only a comment is valid |
| HTML comment | ✅ | `<!-- comment -->` | Removed from the output, as `html/template` does |
| Part of a block in an HTML comment | ❌ | `<!-- {{if .A}} -->` | Put the whole block in the comment, or none of it |
| Empty template | ✅ | `""` | |

<details class="more">
<summary>Where an HTML comment survives</summary>

The parser removes HTML comments. A comment that wraps an action, such as `<!-- {{.X}} -->`, goes in full, action included.

Three places keep it:

- Inside an action. `{{"<!--"}}` is a string, so it stays.
- Inside an attribute value. `title="<!-- x -->"` is content, so it stays.
- Inside `<style>`, `<textarea>`, or a string of a `<script>`.
</details>

## Whitespace trimming

| Construct | Status | Example | Notes |
|-----------|--------|---------|-------|
| Trim before | ✅ | `{{- .Field}}` | |
| Trim after | ✅ | `{{.Field -}}` | |
| Trim both sides | ✅ | `{{- .Field -}}` | |
| Trim inside a range | ✅ | `{{range .Items -}} ... {{end}}` | |
| Negative number | ✅ | `{{-3}}` | A number. `{{- 3}}`, with the space, is a trim |

## Conditionals

| Construct | Status | Example | Notes |
|-----------|--------|---------|-------|
| `if` | ✅ | `{{if .Show}}yes{{end}}` | |
| `if` / `else` | ✅ | `{{if .Show}}yes{{else}}no{{end}}` | |
| `else if` | ✅ | `{{if .A}}a{{else if .B}}b{{else}}c{{end}}` | |
| Nested `if` | ✅ | `{{if .A}}{{if .B}}both{{end}}{{end}}` | Any depth |
| Function call in the condition | ✅ | `{{if gt (len .Items) 0}} ... {{end}}` | |
| `with` | ✅ | `{{with .User}}Hello {{.Name}}{{end}}` | |
| `with` / `else` | ✅ | `{{with .User}}user{{else}}no user{{end}}` | `nil` and `""` take the `else` branch |

## Ranges

Give each row a `data-key`, so that an update changes only the rows that changed. See [Lists and keys](/getting-started/mental-model#lists-and-keys).

| Construct | Status | Example | Notes |
|-----------|--------|---------|-------|
| Slice | ✅ | `{{range .Items}}{{.}}{{end}}` | A nil slice and an empty slice both render nothing |
| `range` / `else` | ✅ | `{{range .Items}}item{{else}}empty{{end}}` | |
| Index and value | ✅ | `{{range $i, $v := .Items}} ... {{end}}` | |
| Value only | ✅ | `{{range $v := .Items}} ... {{end}}` | |
| Map | ✅ | `{{range $k, $v := .Map}} ... {{end}}` | |
| Nested ranges | ✅ | `{{range .Outer}}{{range .Inner}} ... {{end}}{{end}}` | |
| `if` or `with` inside a range | ✅ | `{{range .Items}}{{if .Active}} ... {{end}}{{end}}` | |
| A range next to other values | ✅ | `{{.Title}}{{range .Items}} ... {{end}}{{.Footer}}` | Several ranges in one template stay independent |
| `{{break}}`, `{{continue}}` | ✅ | `{{range .Items}}{{if .Done}}{{break}}{{end}} ... {{end}}` | A `{{continue}}` at the start of a row leaves the row out |
| Integer or iterator | ✅ | `{{range 3}}` | A number has no limit, so do not take it from a user |
| Channel | ✅ | `{{range .Stream}}` | A channel gives each value one time, so the next update no longer shows it. Use a slice for a list that stays |

## Variables

| Construct | Status | Example | Notes |
|-----------|--------|---------|-------|
| Declaration | ✅ | `{{$x := .Value}}{{$x}}` | |
| Alias for the dot | ✅ | `{{$c := .}}{{$c.Field}}` | |
| Reassignment | ✅ | `{{$x := ""}}{{$x = "new"}}{{$x}}` | Also inside `if` and `else` |
| Several variables | ✅ | `{{$a := .A}}{{$b := .B}}{{$a}}{{$b}}` | |
| Shadowing | ✅ | `{{$v := .Name}}{{range .Items}}{{$v := .}}{{end}}` | The inner `$v` ends with the range |
| The state inside a range | ✅ | `{{range .Items}}{{$.Title}}{{end}}` | `$` is the state, also inside a `{{define}}` |

## Pipelines and functions

| Construct | Status | Example | Notes |
|-----------|--------|---------|-------|
| Pipeline | ✅ | `{{.Name \| printf "User: %s"}}` | |
| Comparison | ✅ | `{{if eq .A .B}} ... {{end}}` | `eq`, `ne`, `lt`, `le`, `gt`, `ge` |
| Boolean | ✅ | `{{if and .A (not .B)}} ... {{end}}` | `and`, `or`, `not` |
| `len`, `index` | ✅ | `{{len .Items}}`, `{{index .Items 0}}` | |
| Nested calls | ✅ | `{{if and (gt .Count 0) (lt .Count 10)}} ... {{end}}` | |
| Other built-in functions | ✅ | `{{printf "%d" .Count}}` | Every function `html/template` defines |
| Your own function | ✅ | `{{money .Total}}` | Give it to `New` with [`WithFuncs`](/reference/configuration#template-options) |
| Method | ✅ | `{{.Count}}`, `{{$.Class .ID}}` | An exported method on the state, with or without arguments. See [state methods](/reference/controller-pattern#state-methods-in-templates) |

## Data types

| Type | Status | Example | Notes |
|------|--------|---------|-------|
| String, integer, boolean | ✅ | `"name"`, `42`, `true` | |
| Slice | ✅ | `[]string`, `[]int`, `[]bool` | |
| Map | ✅ | `map[string]string`, `map[string]interface{}` | |
| Struct | ✅ | `User.Profile.Bio` | Nested to any depth |
| Interface | ✅ | `[]interface{}{"str", 42, true}` | Mixed types in one slice |
| Nil | ✅ | `nil`, `([]string)(nil)`, `(*string)(nil)` | A nil pointer renders without a panic |
| Empty collection | ✅ | `[]string{}`, `map[string]string{}` | |

## The page title

| Construct | Status | Example | Notes |
|-----------|--------|---------|-------|
| An action in `<title>` | ✅ | `<title>({{.Unread}}) Inbox</title>` | The tab title changes with each update that changes its text, from an action or a push. The title can come from a `{{block}}` that another file fills |
| A `<title>` with no action | ✅ | `<title>Inbox</title>` | LiveTemplate never sends it again |

## The attributes of `<html>` and `<body>`

An action in one of these tags follows the state, so a click can change the language or the theme of the page:

```html
<html lang="{{.Lang}}">
<body data-theme="{{if .Dark}}dark{{else}}light{{end}}">
  <button name="toggleDark">Change the theme</button>
</body>
</html>
```

| Construct | Status | Example | Notes |
|-----------|--------|---------|-------|
| An action in `<html>` or `<body>` | ✅ | `<html lang="{{.Lang}}">` | An update changes only the attributes that the server changed. In `class`, it changes only the classes that the server changed, so the class of a script stays |
| A tag with no action | ✅ | `<html lang="en">` | It changes only when a link goes to another page of the app |

When a script and the server change the same attribute, the last change wins. `class` is the exception above.

## Template composition

| Construct | Status | Notes |
|-----------|--------|-------|
| `{{define}}` and `{{template "name" .}}` | ✅ | |
| `{{block}}` | ✅ | The same as `{{define}}` followed by `{{template}}` |
| A template that calls itself | ✅ | Direct recursion, two templates that call each other, and longer cycles. See [Recursion depth](#recursion-depth) |
| `{{template (printf ...) .}}` | ❌ | Go has no computed names. Use `{{if}}` around fixed names |
| A name with no `{{define}}` | ❌ | The error names the file and the line |

### Recursion depth

A recursive template stops at 128 nested calls by default. The limit turns runaway recursion into an error. Raise it with `WithMaxTemplateDepth(n)` or [`LVT_MAX_TEMPLATE_DEPTH`](/reference/configuration), and only when the data is that deep.

A page load past the limit fails with status 500. An update past the limit sends nothing, and the browser keeps the last correct page.

## Errors

```text
Handle: template "shop" does not fit its state:
shop.tmpl:4: {{.Totl}}: main.State has no field or method Totl
```

`Handle` compares the names in the template with the type of the state, and panics for a name that is not there. The app does not start with a typing error in a template. A template reads a field by its Go name: `{{.UserName}}`, not the name in its `json` tag.

| Problem | When you see it |
|---------|-----------------|
| Wrong syntax, or an unknown function or template | `New` returns an error with the file and the line |
| A name that the state does not have | `Handle` panics |
| A wrong name inside a map or an `any` | When the page or the update runs |
| A nil pointer, as in `{{.User.Name}}` without a user | When the page or the update runs. Put `{{with .User}}` around it |

## Next steps

- [The update cycle](/getting-started/mental-model) explains what a fine-grained update sends.
- [Limitations](/reference/limitations) lists what the library cannot do outside templates.
- [Controller and state](/reference/controller-pattern) covers the methods a template can call.
