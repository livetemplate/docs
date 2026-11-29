---
title: "lvt components"
description: "Use the lvt component library: register the templates, keep a component in your state, render it, restyle it, or copy its source into your app."
---

# lvt components

`github.com/livetemplate/lvt/components` is a Go library of dropdowns, modals, tabs, tables and other UI parts. Each one is a Go struct you keep in your state and a named template you render. This page shows how to use one, lists them all, and covers the ways to change how one looks.

## Use a component

```bash
go get github.com/livetemplate/lvt/components
```

Register the component's templates when you create your template:

```go
import (
    "github.com/livetemplate/livetemplate"
    "github.com/livetemplate/lvt/components/dropdown"
)

tmpl := livetemplate.Must(livetemplate.New("profile",
    livetemplate.WithComponentTemplates(dropdown.Templates()),
))
```

Keep the component in your state:

```go
type State struct {
    Country *dropdown.Dropdown
}

countries := []dropdown.Item{
    {Value: "us", Label: "United States"},
    {Value: "ca", Label: "Canada"},
}

state := &State{
    Country: dropdown.New("country", countries,
        dropdown.WithPlaceholder("Select country"),
        dropdown.WithSelected("us"),
    ),
}
```

Render it:

```html
<label>Country</label>
{{template "lvt:dropdown:default:v1" .Country}}
```

Handle its action in your controller:

```go
func (c *Controller) SelectCountry(state State, ctx *livetemplate.Context) (State, error) {
    state.Country.Select(ctx.GetString("value"))
    return state, nil
}
```

The dropdown opens and closes in the browser. Picking an option sends the action `select_country`, built from the ID you passed to `dropdown.New`, and that reaches `SelectCountry`. The component templates use `lvt-el:` and `lvt-on:` attributes for this, which [Client attributes](/reference/client-attributes) lists.

To register every component at once, pass `components.All()...` from `github.com/livetemplate/lvt/components` to `WithComponentTemplates`.

The library is its own Go module. Importing it doesn't pull in the `lvt` CLI, and you don't need the CLI installed to use it.

## Template names

Every template name follows `lvt:<component>:<variant>:v<version>`:

```html
{{template "lvt:dropdown:searchable:v1" .CountrySearch}}
{{template "lvt:tabs:horizontal:v1" .Tabs}}
{{template "lvt:modal:confirm:v1" .ConfirmDelete}}
```

## Available components

| Component | Package | Variants |
|---|---|---|
| Dropdown | `dropdown` | `default`, `searchable`, `multi` |
| Autocomplete | `autocomplete` | `default`, `multi` |
| Date picker | `datepicker` | `single`, `range`, `inline` |
| Time picker | `timepicker` | `default`, `duration` |
| Tags input | `tagsinput` | `default` |
| Toggle | `toggle` | `default`, `checkbox` |
| Rating | `rating` | `default`, `readonly` |
| Tabs | `tabs` | `horizontal`, `vertical`, `pills` |
| Accordion | `accordion` | `default`, `single` |
| Modal | `modal` | `default`, `confirm`, `sheet` |
| Drawer | `drawer` | `default` |
| Toast | `toast` | `container` |
| Tooltip | `tooltip` | `default` |
| Popover | `popover` | `default` |
| Progress | `progress` | `default`, `circular`, `spinner` |
| Skeleton | `skeleton` | `default`, `avatar`, `card` |
| Data table | `datatable` | `default` |
| Timeline | `timeline` | `default` |
| Breadcrumbs | `breadcrumbs` | `default` |
| Menu | `menu` | `default`, `context`, `nav` |

`lvt component list` prints the same list from the CLI.

## Change how a component looks

Four ways, from the smallest change to the largest.

**Pass options.** Each constructor takes options for the common settings. A searchable dropdown takes its search settings through `WithSearchOptions`:

```go
dropdown.NewSearchable("country", countries,
    dropdown.WithPlaceholder("Search countries"),
).WithSearchOptions(
    dropdown.WithMinChars(2),
)
```

**Drop the Tailwind classes.** Components render with Tailwind CSS classes by default. `WithStyled(false)` renders plain semantic HTML for your own CSS:

```go
dropdown.New("country", countries, dropdown.WithStyled(false))
```

**Replace one template.** Define a template with the same name in your app, and yours wins. `eject-template` copies the library's version to `internal/templates/dropdown-searchable.tmpl` as a starting point:

```bash
lvt component eject-template dropdown searchable
```

The Go code stays in the library, so you still get its updates.

**Copy the whole component.** `eject` copies the Go source and the templates into `internal/components/dropdown/`:

```bash
lvt component eject dropdown
lvt component eject dropdown --dest internal/ui/dropdown
```

Change your imports from `github.com/livetemplate/lvt/components/dropdown` to the new path. From then on the code is yours, and library updates don't reach it.

## Next steps

- [lvt CLI](/cli/) — the generators, which use `modal` and `toast` in the pages they write.
- [When HTML isn't enough](/guides/progressive-complexity) — which pages need `lvt-*` attributes.
- [Client attributes](/reference/client-attributes) — every attribute the component templates use.
