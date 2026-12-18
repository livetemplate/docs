package main

import (
	"testing"

	e2etest "github.com/livetemplate/lvt/testing"
)

// What a visitor types in one tab does not greet them in the other.
func TestTwoTabs(t *testing.T) {
	first, second := e2etest.AppInTwoTabs(t, "main.go")

	second.Unchanged(t, func() {
		first.Type(t, "#name-input", "Al")
		first.WaitText(t, "#preview", "Hello, Al!")
		first.Click(t, `button[name="submit"]`)
		first.WaitText(t, "#preview", "Saved: Al")
	})
}
