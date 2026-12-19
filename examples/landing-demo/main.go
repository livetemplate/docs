// Minimal LiveTemplate counter, sized for a landing-page demo. The whole
// app fits in this file; the template is a single counter.tmpl. Per-session
// state means each visitor has their own counter, and the sync word in the tag
// on Count keeps that visitor's open tabs in step.
package main

import (
	"log"
	"net/http"
	"os"

	"github.com/livetemplate/livetemplate"
)

type CounterController struct{}

type CounterState struct {
	Count int `json:"count" lvt:"persist,sync"`
}

func (c *CounterController) Increment(s CounterState, ctx *livetemplate.Context) (CounterState, error) {
	s.Count++
	return s, nil
}

func (c *CounterController) Decrement(s CounterState, ctx *livetemplate.Context) (CounterState, error) {
	// Clamp at zero — a public landing-page demo showing "Count: -7"
	// reads as broken even though the math is fine.
	if s.Count > 0 {
		s.Count--
	}
	return s, nil
}

func (c *CounterController) Reset(s CounterState, ctx *livetemplate.Context) (CounterState, error) {
	s.Count = 0
	return s, nil
}

func main() {
	tmpl := livetemplate.Must(livetemplate.New("counter",
		livetemplate.WithParseFiles("counter.tmpl"),
	))
	handler := tmpl.Handle(&CounterController{}, livetemplate.AsState(&CounterState{}))

	mux := http.NewServeMux()
	mux.Handle("/", handler)

	port := os.Getenv("PORT")
	if port == "" {
		port = "8080"
	}
	log.Printf("landing-demo listening on :%s", port)
	log.Fatal(http.ListenAndServe(":"+port, mux))
}
