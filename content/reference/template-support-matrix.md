---
title: "Template Support"
---

# Template Support

Which `html/template` constructs produce fine-grained updates, and the few that do not. Every construct on this page renders correct HTML. The difference is in the [update](/getting-started/mental-model): most constructs send only the values that changed.

| Mark | Meaning |
|------|---------|
| ✅ | Renders, and updates send only what changed |
| ⚠️ | Works with the caveat in the Notes column |
| ❌ | Returns an error |

## Output and comments

| Construct | Status | Example | Notes |
|-----------|--------|---------|-------|
| Field | ✅ | `{{.Name}}` | |
| Nested field | ✅ | `{{.User.Name}}` | |
| Template comment | ✅ | `{{/* comment */}}` | A template holding only a comment is valid |
| HTML comment | ✅ | `<!-- comment -->` | Removed from the output, as `html/template` does |
| Empty template | ✅ | `""` | |

<details class="more">
<summary>Where an HTML comment survives</summary>

The parser removes HTML comments. A comment that wraps an action, such as `<!-- {{.X}} -->`, goes in full, action included.

Three places keep the text:

- Inside an action. `{{"<!--"}}` is a string, so it stays.
- Inside an attribute value. `title="<!-- x -->"` is content, so it stays.
- Inside `<script>`, `<style>` and `<textarea>`. The text stays verbatim.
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
| `{{break}}`, `{{continue}}` | ⚠️ | `{{range .Items}}{{if .Done}}{{break}}{{end}} ... {{end}}` | [Falls back](#constructs-that-fall-back) |
| Integer, channel or iterator | ⚠️ | `{{range 3}}` | [Falls back](#constructs-that-fall-back) |

## Variables

| Construct | Status | Example | Notes |
|-----------|--------|---------|-------|
| Declaration | ✅ | `{{$x := .Value}}{{$x}}` | |
| Alias for the dot | ✅ | `{{$c := .}}{{$c.Field}}` | |
| Reassignment | ✅ | `{{$x := ""}}{{$x = "new"}}{{$x}}` | Also inside `if` and `else` |
| Several variables | ✅ | `{{$a := .A}}{{$b := .B}}{{$a}}{{$b}}` | |
| Shadowing | ✅ | `{{$v := .Name}}{{range .Items}}{{$v := .}}{{end}}` | The inner `$v` ends with the range |
| Root data inside a range | ✅ | `{{range .Items}}{{$.Title}}{{end}}` | `$` is the data passed to the template |

## Pipelines and functions

| Construct | Status | Example | Notes |
|-----------|--------|---------|-------|
| Pipeline | ✅ | `{{.Name \| printf "User: %s"}}` | |
| Comparison | ✅ | `{{if eq .A .B}} ... {{end}}` | `eq`, `ne`, `lt`, `le`, `gt`, `ge` |
| Boolean | ✅ | `{{if and .A (not .B)}} ... {{end}}` | `and`, `or`, `not` |
| `len`, `index` | ✅ | `{{len .Items}}`, `{{index .Items 0}}` | |
| Nested calls | ✅ | `{{if and (gt .Count 0) (lt .Count 10)}} ... {{end}}` | |
| Other built-in functions | ✅ | `{{printf "%d" .Count}}` | Every function `html/template` defines |
| Your own function | ⚠️ | `{{money .Total}}` | Register it with `tmpl.Funcs(template.FuncMap{...})` before parsing |
| Method with no arguments | ✅ | `{{.Count}}` | An exported method on the state |
| Method with arguments | ⚠️ | `{{.Views.Class .ID}}` | Only on a struct field of the state. `{{.Class .ID}}` on the state itself does not work. See [view helpers](/reference/controller-pattern#methods-that-take-arguments-view-helpers) |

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

## Template composition

| Construct | Status | Notes |
|-----------|--------|-------|
| `{{define}}` and `{{template "name" .}}` | ✅ | |
| `{{block}}` | ✅ | The same as `{{define}}` followed by `{{template}}` |
| A template that calls itself | ✅ | Direct recursion, two templates that call each other, and longer cycles. See [Recursion depth](#recursion-depth) |
| `{{template (printf ...) .}}` | ⚠️ | A computed name [falls back](#constructs-that-fall-back) |
| A name with no `{{define}}` | ❌ | `html/template` returns the error |

### Recursion depth

A recursive template stops at 128 nested calls by default. The limit turns runaway recursion into an error. Raise it with `WithMaxTemplateDepth(n)` or [`LVT_MAX_TEMPLATE_DEPTH`](/reference/configuration), and only when the data is that deep.

What happens at the limit depends on when the data reaches it:

| When | Result |
|------|--------|
| An update goes past the limit | The update returns a `ParseError` that names the template and the limit |
| The first render has finite data deeper than the limit | No error. The page renders with keys, so a limit set too low can go unnoticed until the first update fails |
| The first render has data that contains itself | The template [falls back](#constructs-that-fall-back) and stays there |

## Constructs that fall back

Seven constructs render correctly but give up the fine-grained update. Updates then carry larger pieces of HTML, and a list loses its per-row insert, remove and reorder operations.

| Construct | Example | Use this to keep fine-grained updates |
|-----------|---------|-----------|
| `{{break}}` | `{{range .Items}}{{if .Done}}{{break}}{{end}} ... {{end}}` | Cut the slice in Go before rendering |
| `{{continue}}` | `{{range .Items}}{{if .Hidden}}{{continue}}{{end}} ... {{end}}` | Filter the slice in Go, or wrap the row in `{{if}}` |
| Range over an integer | `{{range 3}}` | Range over a slice |
| Range over a channel | `{{range .Stream}}` | Collect the channel into a slice |
| Range over an iterator (`iter.Seq`) | `{{range seq}}` | Collect the iterator into a slice |
| Computed template name | `{{template (printf "%s" .Name) .}}` | A fixed name inside `{{if}}` branches |
| `{{block}}` whose body has a computed name | `{{block "region" .}}{{template (printf "%s" .Name) .}}{{end}}` | A fixed name |

The fallback covers the whole template and lasts as long as the template does. Each time it happens the server logs a warning:

```
Template parsing failed, falling back to HTML structure-based tree
```

A list that renders but resends itself whole on every change is the symptom. That line in the server log confirms it.

## Next steps

- [The update cycle](/getting-started/mental-model) explains what a fine-grained update sends.
- [Limitations](/reference/limitations) lists what the library cannot do outside templates.
- [Controller and state](/reference/controller-pattern) covers the methods a template can call.
