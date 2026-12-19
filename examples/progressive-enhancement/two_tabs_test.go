package progressiveenhancement

import (
	"testing"

	e2etest "github.com/livetemplate/lvt/testing"
)

// An added todo stays in the tab that added it.
func TestTwoTabs(t *testing.T) {
	first, second := e2etest.AppInTwoTabs(t, "./cmd")

	second.Unchanged(t, func() {
		first.Type(t, `form[name="add"] input`, "Buy milk")
		first.Click(t, `button[name="add"]`)
		first.WaitFor(t, `document.body.innerText.includes('Added: Buy milk')`)
	})
}
