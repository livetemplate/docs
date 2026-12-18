package patterns

import (
	e2etest "github.com/livetemplate/lvt/testing"
	"testing"
)

func TestTwoTabs(t *testing.T) {
	if testing.Short() {
		t.Skip("drives a browser")
	}
	server := e2etest.StartServer(t, e2etest.ServerOptions{Package: "./cmd"})

	t.Run("Reconnection", func(t *testing.T) {
		first, second := e2etest.TwoTabs(t, server.URL+"/realtime/reconnection")
		second.Unchanged(t, func() {
			first.Click(t, `button[name="increment"]`)
			first.WaitText(t, "article p strong", "1")
		})
	})

	t.Run("Live_Preview", func(t *testing.T) {
		first, second := e2etest.TwoTabs(t, server.URL+"/realtime/live-preview")
		second.Unchanged(t, func() {
			first.Type(t, "#live-input", "Al")
			first.WaitFor(t, `document.querySelector('#preview').textContent.includes('Al')`)
			first.Click(t, `button[name="submit"]`)
			first.WaitFor(t, `document.querySelector('#live-input').getAttribute('value') === 'Al'`)
		})
	})

	// The job pushes each step to every tab of the session.
	t.Run("Progress_Bar", func(t *testing.T) {
		first, second := e2etest.TwoTabs(t, server.URL+"/loading/progress-bar")
		first.Click(t, `button[name="start"]`)
		for _, tab := range []*e2etest.Tab{first, second} {
			tab.WaitFor(t, `document.querySelector('progress')?.value === 100`)
		}
	})
}
