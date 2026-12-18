package main

import (
	"testing"

	e2etest "github.com/livetemplate/lvt/testing"
)

// A save in one tab leaves the form that is open in the other alone.
func TestTwoTabs(t *testing.T) {
	first, second := e2etest.AppInTwoTabs(t, "main.go")

	second.Unchanged(t, func() {
		first.Type(t, "#name", " Junior")
		first.Click(t, `button[type="submit"]`)
		first.WaitFor(t, `document.body.innerText.includes('Profile updated')`)
	})
	second.WaitValue(t, `document.querySelector('#name').value`, "John Doe")
}
