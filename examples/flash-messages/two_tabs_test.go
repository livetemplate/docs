package main

import (
	"testing"

	e2etest "github.com/livetemplate/lvt/testing"
)

// An added item and its message stay in the tab that added it.
func TestTwoTabs(t *testing.T) {
	first, second := e2etest.AppInTwoTabs(t, "main.go")

	second.Unchanged(t, func() {
		first.Type(t, `form[name="addItem"] input`, "Mango")
		first.Click(t, `button[name="addItem"]`)
		first.WaitFor(t, `document.body.innerText.includes('Items (4)')`)
	})
}
