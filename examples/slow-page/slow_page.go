package slowpage

import (
	"context"
	"errors"
	"sync/atomic"
	"time"

	"github.com/livetemplate/livetemplate"
)

// State is what one page shows.
type State struct {
	Month  string
	Report Report
	Failed bool
}

// Report has the numbers of one month.
type Report struct {
	Visitors, Orders int
}

type loader func(ctx context.Context, month string) (Report, error)

// Controller has the slow call.
type Controller struct{ Load loader }

// >>> region:mount
// Mount asks for the report of the month in the address. The page shows before the report is
// there.
func (c *Controller) Mount(s State, ctx *livetemplate.Context) (State, error) {
	s.Month = ctx.GetString("month")
	if _, ok := reports[s.Month]; !ok {
		s.Month = "October"
	}
	month := s.Month
	livetemplate.Async(ctx,
		func(ctx context.Context) (Report, error) { return c.Load(ctx, month) },
		func(s State, report Report, err error) (State, error) {
			s.Report, s.Failed = report, err != nil
			return s, nil
		},
	)
	return s, nil
}

// <<< region:mount

// Months are the months that the page can show.
func (s State) Months() []string { return []string{"October", "November", "December"} }

var reports = map[string]Report{
	"October":  {Visitors: 1204, Orders: 87},
	"November": {Visitors: 1531, Orders: 112},
	"December": {Visitors: 1978, Orders: 164},
}

// >>> region:load
var november atomic.Uint32

// load takes 3 seconds, as a large query can. For November, every second load works.
func load(ctx context.Context, month string) (Report, error) {
	select {
	case <-time.After(3 * time.Second):
	case <-ctx.Done():
		return Report{}, ctx.Err()
	}
	if month == "November" && november.Add(1)%2 == 1 {
		return Report{}, errors.New("the database did not answer")
	}
	return reports[month], nil
}

// <<< region:load
