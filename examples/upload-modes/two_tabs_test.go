package main

import (
	"path/filepath"
	"testing"

	"github.com/chromedp/chromedp"

	e2etest "github.com/livetemplate/lvt/testing"
)

// The result of an upload stays in the tab that uploaded the file.
func TestTwoTabs(t *testing.T) {
	if testing.Short() {
		t.Skip("drives a browser")
	}
	server, _ := newUploadModesApp(t)
	image, err := filepath.Abs("testdata.png")
	if err != nil {
		t.Fatal(err)
	}
	first, second := e2etest.TwoTabs(t, server.URL)

	second.Unchanged(t, func() {
		first.Run(t, "choose a file",
			chromedp.SetUploadFiles(`input[lvt-upload="volume"]`, []string{image}, chromedp.ByQuery))
		first.WaitFor(t, `document.querySelector('#volume-result') !== null`)
	})
}
