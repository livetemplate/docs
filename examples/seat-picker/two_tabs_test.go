package seatpicker

import (
	"testing"

	e2etest "github.com/livetemplate/lvt/testing"
)

// Two tabs join under two names, and both see a seat that one of them takes.
func TestTwoTabs(t *testing.T) {
	first, second := e2etest.AppInTwoTabs(t, "./cmd")

	const viewer = "header p strong"
	second.Unchanged(t, func() {
		first.Type(t, `form[name="join"] input`, "Ann")
		first.Click(t, `form[name="join"] button`)
		first.WaitText(t, viewer, "Ann")
	})
	second.Type(t, `form[name="join"] input`, "Bob")
	second.Click(t, `form[name="join"] button`)
	second.WaitText(t, viewer, "Bob")

	first.Click(t, `button[name="selectSeat"]`)
	for _, tab := range []*e2etest.Tab{first, second} {
		tab.WaitFor(t, `document.querySelectorAll('.seat.mine').length === 1`)
	}
	first.WaitText(t, viewer, "Ann")
	second.WaitText(t, viewer, "Bob")
}
