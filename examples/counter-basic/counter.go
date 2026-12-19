package counterbasic

import "github.com/livetemplate/livetemplate"

// >>> region:state
// CounterState is the data each session keeps.
type CounterState struct {
	Counter int `lvt:"persist"`
}

// <<< region:state

// >>> region:actions
// CounterController holds shared dependencies; this one has none.
type CounterController struct{}

// Increment runs when the "+1" button is pressed.
func (c *CounterController) Increment(s CounterState, ctx *livetemplate.Context) (CounterState, error) {
	s.Counter++
	return s, nil
}

// Decrement runs when the "-1" button is pressed.
func (c *CounterController) Decrement(s CounterState, ctx *livetemplate.Context) (CounterState, error) {
	s.Counter--
	return s, nil
}

// <<< region:actions
