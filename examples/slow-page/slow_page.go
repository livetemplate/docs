package slowpage

import (
	"context"
	"errors"
	"time"

	"github.com/livetemplate/livetemplate"
)

// State is what one page shows.
type State struct {
	Month  string
	Report Report
	Failed bool
	Try    int
}

// Report has the numbers of one month.
type Report struct {
	Visitors, Orders int
}

type loader func(ctx context.Context, month string, try int) (Report, error)

// Controller has the slow call.
type Controller struct{ Load loader }

// >>> region:mount
// Mount asks for the report of the month in the address. The page shows before the report is
// there.
func (c *Controller) Mount(s State, ctx *livetemplate.Context) (State, error) {
	s.Month, s.Try = ctx.GetString("month"), ctx.GetInt("try")
	if _, ok := reports[s.Month]; !ok {
		s.Month = "October"
	}
	month, try := s.Month, s.Try
	livetemplate.Async(ctx,
		func(ctx context.Context) (Report, error) { return c.Load(ctx, month, try) },
		func(s State, report Report, err error) (State, error) {
			s.Report, s.Failed = report, err != nil
			return s, nil
		},
	)
	return s, nil
}

// NextTry goes into the address of "Try again".
func (s State) NextTry() int { return s.Try + 1 }

// <<< region:mount

// Months are the months that the page can show.
func (s State) Months() []string { return []string{"October", "November", "December"} }

var reports = map[string]Report{
	"October":  {Visitors: 1204, Orders: 87},
	"November": {Visitors: 1531, Orders: 112},
	"December": {Visitors: 1978, Orders: 164},
}

// >>> region:load
// load takes 3 seconds, as a large query can. The first try for November fails.
func load(ctx context.Context, month string, try int) (Report, error) {
	select {
	case <-time.After(3 * time.Second):
	case <-ctx.Done():
		return Report{}, ctx.Err()
	}
	if month == "November" && try == 0 {
		return Report{}, errors.New("the database did not answer")
	}
	return reports[month], nil
}

// <<< region:load
