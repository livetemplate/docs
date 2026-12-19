package counter

import (
	"testing"

	e2etest "github.com/livetemplate/lvt/testing"
)

// The count has the sync word, so both tabs show it.
func TestTwoTabs(t *testing.T) {
	first, second := e2etest.AppInTwoTabs(t, "./cmd")

	first.Click(t, `button[name="increment"]`)
	first.WaitText(t, "h1", "Counter: 1")
	second.WaitText(t, "h1", "Counter: 1")
	second.Click(t, `button[name="increment"]`)
	second.WaitText(t, "h1", "Counter: 2")
	first.WaitText(t, "h1", "Counter: 2")
}
