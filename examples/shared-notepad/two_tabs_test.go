package notepad

import (
	e2etest "github.com/livetemplate/lvt/testing"
	"net/http"
	"strings"
	"testing"
)

// A save reaches the user's other tab. Typing does not: the other tab keeps
// its own draft and the count that belongs to it.
func TestTwoTabs(t *testing.T) {
	if testing.Short() {
		t.Skip("drives a browser")
	}
	server := e2etest.StartServer(t, e2etest.ServerOptions{Package: "./cmd", ReadyStatus: http.StatusUnauthorized})
	url := strings.Replace(server.URL, "http://", "http://alice:demo@", 1)
	first, second := e2etest.TwoTabs(t, url)

	const (
		text  = `document.querySelector('textarea').value`
		count = `document.querySelector('#charcount').textContent.split(' ')[0]`
	)
	first.Type(t, "textarea", "saved")
	first.WaitValue(t, count, "5")
	first.Click(t, `button[name="save"]`)
	second.WaitValue(t, text, "saved")
	second.WaitValue(t, count, "5")

	second.Type(t, "textarea", " and a draft")
	second.WaitValue(t, count, "17")
	before := second.WS.CountByDirection("received")
	first.Type(t, "textarea", ", more")
	first.WaitValue(t, count, "11")
	// The reply to its own next key is the only message the second tab gets.
	second.Type(t, "textarea", "!")
	second.WaitValue(t, count, "18")
	second.WaitValue(t, text, "saved and a draft!")
	if n := second.WS.CountByDirection("received") - before; n != 1 {
		t.Errorf("the second tab got %d messages, want 1: the first tab's typing reached it", n)
	}
}
