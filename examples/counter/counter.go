package counter

import "github.com/livetemplate/livetemplate"

// >>> region:state
// CounterState is the data each session keeps.
type CounterState struct {
	Counter int
}

// CounterController holds shared dependencies; this one has none.
type CounterController struct{}

// <<< region:state

// >>> region:actions
// Mount subscribes this connection to the user's other tabs.
func (c *CounterController) Mount(s CounterState, ctx *livetemplate.Context) (CounterState, error) {
	if err := ctx.Subscribe(ctx.SelfTopic()); err != nil {
		return s, err
	}
	return s, nil
}

// Increment adds one, and Publish runs it in the user's other tabs.
func (c *CounterController) Increment(s CounterState, ctx *livetemplate.Context) (CounterState, error) {
	s.Counter++
	if err := ctx.Publish(ctx.SelfTopic(), "Increment", nil); err != nil {
		return s, err
	}
	return s, nil
}

// Decrement subtracts one, and Publish runs it in the user's other tabs.
func (c *CounterController) Decrement(s CounterState, ctx *livetemplate.Context) (CounterState, error) {
	s.Counter--
	if err := ctx.Publish(ctx.SelfTopic(), "Decrement", nil); err != nil {
		return s, err
	}
	return s, nil
}

// <<< region:actions
