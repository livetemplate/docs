package streamticker

import (
	"context"
	"sync"
)

type Price struct {
	Symbol string
	Value  float64
}

// >>> region:feed
// Feed sends each price to every open page. Code outside livetemplate calls
// Publish: here a ticker, in a real app a webhook or a database change feed.
type Feed struct {
	mu   sync.Mutex
	subs map[chan Price]struct{}
}

func NewFeed() *Feed { return &Feed{subs: map[chan Price]struct{}{}} }

// Subscribe gives one page its own channel and removes it when the page
// closes, which ends ctx.
func (f *Feed) Subscribe(ctx context.Context) (<-chan Price, error) {
	ch := make(chan Price, 16)
	f.mu.Lock()
	f.subs[ch] = struct{}{}
	f.mu.Unlock()
	context.AfterFunc(ctx, func() {
		f.mu.Lock()
		delete(f.subs, ch)
		f.mu.Unlock()
	})
	return ch, nil
}

// Publish sends p to every page. A page whose channel is full misses p
// instead of slowing the others down.
func (f *Feed) Publish(p Price) {
	f.mu.Lock()
	defer f.mu.Unlock()
	for ch := range f.subs {
		select {
		case ch <- p:
		default:
		}
	}
}

// <<< region:feed

// subscribers is the number of open pages, for the e2e test.
func (f *Feed) subscribers() int {
	f.mu.Lock()
	defer f.mu.Unlock()
	return len(f.subs)
}
