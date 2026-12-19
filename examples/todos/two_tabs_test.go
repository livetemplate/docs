package todos

import (
	"fmt"
	"net/http"
	"strings"
	"testing"

	"github.com/chromedp/chromedp"
	e2etest "github.com/livetemplate/lvt/testing"
)

// Two tabs of one user show the same list, and each keeps its own search and
// its own open delete dialog.
func TestTwoTabs(t *testing.T) {
	if testing.Short() {
		t.Skip("drives a browser")
	}
	server := e2etest.StartServer(t, e2etest.ServerOptions{Package: "./cmd", ReadyStatus: http.StatusUnauthorized})
	url := strings.Replace(server.URL, "http://", "http://alice:password@", 1)
	first, second := e2etest.TwoTabs(t, url)

	has := func(tab *e2etest.Tab, text string, want bool) {
		t.Helper()
		tab.WaitFor(t, fmt.Sprintf(`[...document.querySelectorAll('tbody tr')].some(r => r.innerText.includes('%s')) === %t`, text, want))
	}
	for _, text := range []string{"one", "two", "three"} {
		first.Type(t, `form[name="add"] input[name="text"]`, text)
		first.Click(t, `button[name="add"]`)
		has(first, text, true)
		has(second, text, true)
	}

	openDialog := func(tab *e2etest.Tab, text string) {
		t.Helper()
		tab.Run(t, "open the delete dialog", chromedp.Evaluate(`
			[...document.querySelectorAll('tbody tr')].find(r => r.innerText.includes('`+text+`'))
				.querySelector('button[name="confirmDelete"]').click()`, nil))
		tab.WaitFor(t, `document.querySelector('[data-modal]') !== null`)
	}
	openDialog(first, "one")
	openDialog(second, "two")
	first.Click(t, `[data-modal] button[name^="confirm"]`)
	has(first, "one", false)
	has(second, "one", false)
	has(first, "two", true)
	second.Click(t, `[data-modal] button[name^="confirm"]`)
	has(second, "two", false)
	has(first, "two", false)

	first.Type(t, `input[name="query"]`, "nothing has this text")
	has(first, "three", false)
	// An add runs after the search, so a search that followed to the second tab
	// would be there when the new row is.
	second.Type(t, `form[name="add"] input[name="text"]`, "four")
	second.Click(t, `button[name="add"]`)
	has(second, "four", true)
	has(second, "three", true)
	second.WaitValue(t, `document.querySelector('input[name="query"]').value`, "")
}
