// Package streamticker is the docs recipe for livetemplate.Stream: each open
// page reads a channel of prices, and livetemplate runs the read loop and
// re-renders the page on every price.
//
// There is no main() here. Production runs via the docs single-binary
// container, mounted by cmd/site at /apps/stream-ticker/. cmd/main.go wraps
// Handler in a standalone listener for local runs.
package streamticker

import (
	"embed"
	"math/rand/v2"
	"net/http"
	"time"

	"github.com/livetemplate/livetemplate"
)

//go:embed ticker.tmpl
var templateFS embed.FS

// Handler returns the stream-ticker app, and starts one goroutine that
// publishes a price for each symbol every second.
func Handler(opts ...livetemplate.Option) http.Handler {
	feed := NewFeed()
	go publishPrices(feed)
	return newHandler(feed, opts...)
}

func newHandler(feed *Feed, opts ...livetemplate.Option) http.Handler {
	base := []livetemplate.Option{livetemplate.WithParseFS(templateFS, "ticker.tmpl")}
	tmpl := livetemplate.Must(livetemplate.New("stream-ticker", append(base, opts...)...))
	mux := http.NewServeMux()
	mux.Handle("/", tmpl.Handle(&Controller{feed: feed}, livetemplate.AsState(&State{Prices: map[string]float64{}})))
	return mux
}

// publishPrices moves each price by up to 1% every second.
func publishPrices(feed *Feed) {
	prices := map[string]float64{"ACME": 120, "GLOBEX": 48, "INITECH": 9}
	for range time.Tick(time.Second) {
		for s, v := range prices {
			prices[s] = v * (1 + (rand.Float64()-0.5)/50)
			feed.Publish(Price{Symbol: s, Value: prices[s]})
		}
	}
}

// Controller holds the feed. It is shared by every session.
type Controller struct {
	feed *Feed
}

// State is one page's latest price for each symbol.
type State struct {
	Prices map[string]float64
}

// >>> region:mount
// Mount starts the page's stream. livetemplate calls Subscribe when the
// WebSocket connects, runs apply for each price, and stops when the page
// closes. On a plain HTTP request Stream does nothing.
func (c *Controller) Mount(s State, ctx *livetemplate.Context) (State, error) {
	livetemplate.Stream(ctx, "prices", c.feed.Subscribe, func(s State, p Price) (State, error) {
		s.Prices[p.Symbol] = p.Value
		return s, nil
	})
	return s, nil
}

// <<< region:mount
