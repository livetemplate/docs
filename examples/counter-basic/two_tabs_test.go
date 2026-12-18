package counterbasic

import (
	"testing"

	e2etest "github.com/livetemplate/lvt/testing"
)

// The count has no sync word, so each tab keeps its own.
func TestTwoTabs(t *testing.T) {
	first, second := e2etest.AppInTwoTabs(t, "./cmd")

	second.Unchanged(t, func() {
		first.Click(t, `button[name="increment"]`)
		first.WaitText(t, "h1", "Counter: 1")
	})
	second.Click(t, `button[name="decrement"]`)
	second.WaitText(t, "h1", "Counter: -1")
	first.WaitText(t, "h1", "Counter: 1")
}
