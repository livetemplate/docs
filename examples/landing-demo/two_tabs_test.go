package main

import (
	"testing"

	e2etest "github.com/livetemplate/lvt/testing"
)

// The count has the sync word, so both tabs show it.
func TestTwoTabs(t *testing.T) {
	first, second := e2etest.AppInTwoTabs(t, "main.go")

	first.Click(t, `button[name="increment"]`)
	first.WaitText(t, "output strong", "1")
	second.WaitText(t, "output strong", "1")
	second.Click(t, `button[name="increment"]`)
	second.WaitText(t, "output strong", "2")
	first.WaitText(t, "output strong", "2")
}
