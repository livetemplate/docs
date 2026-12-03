package readinglist

import (
	"strings"

	"github.com/livetemplate/livetemplate"
)

// State is one visitor's reading list and the text in their search box.
type State struct {
	Books []string
	Query string
}

// Shown is the part of the list the page displays: every book whose title
// contains the search text, in any casing. The template ranges over it.
func (s State) Shown() []string {
	q := strings.ToLower(strings.TrimSpace(s.Query))
	var out []string
	for _, b := range s.Books {
		if strings.Contains(strings.ToLower(b), q) {
			out = append(out, b)
		}
	}
	return out
}

// Controller has no dependencies. Its methods are the app's actions.
type Controller struct{}

// maxBooks and maxTitle keep one visitor's list small. The list lives in
// session state on a public page, so both are bounded.
const (
	maxBooks = 12
	maxTitle = 60
)

// Add runs when the form's button, <button name="add">, is pressed.
func (c *Controller) Add(s State, ctx *livetemplate.Context) (State, error) {
	if err := ctx.ValidateForm(); err != nil {
		return s, err
	}
	title := strings.TrimSpace(ctx.GetString("title"))
	if r := []rune(title); len(r) > maxTitle {
		title = string(r[:maxTitle])
	}
	if title == "" {
		return s, nil
	}
	s.Books = append(s.Books, title)
	if len(s.Books) > maxBooks {
		s.Books = s.Books[len(s.Books)-maxBooks:]
	}
	return s, nil
}

// Search runs as the visitor types in the search box, through
// lvt-on:input="search".
func (c *Controller) Search(s State, ctx *livetemplate.Context) (State, error) {
	s.Query = ctx.GetString("q")
	return s, nil
}
