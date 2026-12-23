package updatereadout

import (
	"bytes"
	"io"
	"slices"

	"github.com/livetemplate/livetemplate"
	"github.com/livetemplate/livetemplate/inspect"
)

// Row is one row of the list. ID is its key.
type Row struct{ ID, Name string }

func firstRows() []Row {
	return []Row{{"a", "Apples"}, {"b", "Bread"}, {"c", "Cheese"}, {"d", "Dates"}}
}

// State is the list, and the last update of it.
type State struct {
	Rows            []Row
	Message, Record string
}

// Controller has the actions of the buttons.
type Controller struct{}

// >>> region:readout
// readout makes one update of list.tmpl, from the old rows to the new ones, and
// gives its message and its record. The recorder lives only in this call, so
// no visitor sees the record of another one.
func readout(from, to []Row) (message, record string, err error) {
	rec := inspect.NewRecorder(inspect.Info{}, nil)
	tmpl, err := livetemplate.New("list",
		livetemplate.WithParseFS(templateFS, "list.tmpl"),
		livetemplate.WithInspect(rec))
	if err != nil {
		return "", "", err
	}
	page := tmpl.NewPage()
	if err := page.Update(io.Discard, from); err != nil {
		return "", "", err
	}
	var msg, text bytes.Buffer
	if err := page.Update(&msg, to); err != nil {
		return "", "", err
	}
	records := rec.Records()
	err = inspect.WriteText(&text, inspect.Stages(), records[len(records)-1], false)
	return msg.String(), text.String(), err
}

// <<< region:readout

func change(s State, to []Row) (State, error) {
	message, record, err := readout(s.Rows, to)
	return State{Rows: to, Message: message, Record: record}, err
}

// Rename gives the second row another name.
func (*Controller) Rename(s State, _ *livetemplate.Context) (State, error) {
	rows := slices.Clone(s.Rows)
	if len(rows) > 1 {
		rows[1].Name += "!"
	}
	return change(s, rows)
}

// Move puts the last row first.
func (*Controller) Move(s State, _ *livetemplate.Context) (State, error) {
	if len(s.Rows) < 2 {
		return change(s, s.Rows)
	}
	last := len(s.Rows) - 1
	return change(s, append([]Row{s.Rows[last]}, s.Rows[:last]...))
}

// Remove takes the first row out.
func (*Controller) Remove(s State, _ *livetemplate.Context) (State, error) {
	if len(s.Rows) == 0 {
		return change(s, s.Rows)
	}
	return change(s, slices.Clone(s.Rows[1:]))
}

// Nothing makes an update without a change.
func (*Controller) Nothing(s State, _ *livetemplate.Context) (State, error) {
	return change(s, s.Rows)
}

// Reset goes back to the first list.
func (*Controller) Reset(State, *livetemplate.Context) (State, error) {
	return State{Rows: firstRows()}, nil
}
