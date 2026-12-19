package main

import (
	"testing"

	e2etest "github.com/livetemplate/lvt/testing"
)

// Two tabs of one browser join under two names, and each sees the messages of
// the other.
func TestTwoTabs(t *testing.T) {
	alice, bob := e2etest.AppInTwoTabs(t, "main.go")

	join := func(tab *e2etest.Tab, name string) {
		t.Helper()
		tab.Type(t, `form[name="join"] input`, name)
		tab.Click(t, `form[name="join"] button`)
		tab.WaitText(t, `hgroup p strong`, name)
	}
	join(alice, "Alice")
	join(bob, "Bob")

	bob.Type(t, `form[name="send"] input`, "hello from Bob")
	bob.Click(t, `form[name="send"] button`)
	alice.WaitText(t, `.message p`, "hello from Bob")
	alice.WaitText(t, `.message strong`, "Bob")
	alice.WaitText(t, `hgroup p strong`, "Alice")
}
