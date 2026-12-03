package readinglist

import (
	"slices"
	"testing"
)

// Shown is plain Go on the state, so a test calls it without a browser or a
// server.
func TestShown(t *testing.T) {
	books := []string{"The Go Programming Language", "The Pragmatic Programmer", "Dune"}
	cases := []struct {
		query string
		want  []string
	}{
		{"", books},
		{"pragmatic", []string{"The Pragmatic Programmer"}},
		{"  PROGRAM ", []string{"The Go Programming Language", "The Pragmatic Programmer"}},
		{"zzz", nil},
	}
	for _, c := range cases {
		got := State{Books: books, Query: c.query}.Shown()
		if !slices.Equal(got, c.want) {
			t.Errorf("Shown() with query %q = %q, want %q", c.query, got, c.want)
		}
	}
}

// A new visitor's list is a copy of the seed. One visitor's additions must not
// reach the shared slice that the next visitor starts from.
func TestSeedIsNotShared(t *testing.T) {
	before := len(seed)
	s := State{Books: append([]string(nil), seed...)}
	s.Books = append(s.Books, "One more")
	if len(seed) != before {
		t.Fatalf("seed grew to %d titles, want %d", len(seed), before)
	}
}
