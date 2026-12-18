package redactedform

import (
	"testing"

	e2etest "github.com/livetemplate/lvt/testing"
)

// A saved note stays in the tab that saved it.
func TestTwoTabs(t *testing.T) {
	first, second := e2etest.AppInTwoTabs(t, "./cmd")

	second.Unchanged(t, func() {
		first.Type(t, "#note", "window seat")
		first.Click(t, `button[name="save"]`)
		first.WaitText(t, "#server-note code", "window seat")
	})
}
