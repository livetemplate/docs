package uploadlimits

import (
	"fmt"
	"log"
	"net/http"
	"os"
	"strings"
	"testing"
	"time"

	"github.com/chromedp/chromedp"
	"github.com/livetemplate/livetemplate"
	e2etest "github.com/livetemplate/lvt/testing"
)

func TestMain(m *testing.M) {
	e2etest.CleanupChromeContainers()
	code := m.Run()
	e2etest.CleanupChromeContainers()
	os.Exit(code)
}

// chooseFile puts a generated file of size bytes in the #doc input. Chrome
// runs in Docker and cannot read host paths, so the file is built in the page.
func chooseFile(name string, size int) chromedp.Action {
	return chromedp.Evaluate(fmt.Sprintf(`(() => {
		const file = new File([new Uint8Array(%d).fill(97)], %q, {type: 'text/plain'});
		const dt = new DataTransfer();
		dt.items.add(file);
		document.querySelector('#doc').files = dt.files;
	})()`, size, name), nil)
}

func upload(name string, size int) chromedp.Action {
	return chromedp.Tasks{
		chooseFile(name, size),
		chromedp.Click(`form[name="save"] button[type="submit"]`, chromedp.ByQuery),
	}
}

// TestUploadLimits_E2E uploads a 20 KB file under the 100 KB limit, then the
// admin lowers the limit to 10 KB. After a reload the same file is refused
// and a 5 KB file is accepted, with no server restart.
func TestUploadLimits_E2E(t *testing.T) {
	if testing.Short() {
		t.Skip("Skipping E2E test in short mode")
	}
	serverLogs := e2etest.NewSafeBuffer()
	log.SetOutput(serverLogs)
	defer log.SetOutput(os.Stderr)

	port, err := e2etest.GetFreePort()
	if err != nil {
		t.Fatal(err)
	}
	server := &http.Server{Addr: fmt.Sprintf(":%d", port), Handler: Handler(livetemplate.WithDevMode(true))}
	go func() { _ = server.ListenAndServe() }()
	defer server.Close()
	e2etest.WaitForServer(t, fmt.Sprintf("http://localhost:%d", port), 10*time.Second)

	chromeCtx, cleanup := e2etest.SetupDockerChrome(t, 60*time.Second)
	defer cleanup()
	ctx := chromeCtx.Context
	console := e2etest.NewConsoleLogger()
	console.Start(ctx)
	ws := e2etest.RecordWSFrames(ctx)
	t.Cleanup(func() {
		if !t.Failed() {
			return
		}
		for _, l := range console.GetLogs() {
			t.Logf("console [%s]: %s", l.Type, l.Message)
		}
		for _, m := range ws.GetMessages() {
			t.Logf("ws %s: %s", m.Direction, m.Data)
		}
		var html string
		if err := chromedp.Run(ctx, chromedp.OuterHTML(`body`, &html, chromedp.ByQuery)); err == nil {
			t.Logf("rendered HTML:\n%s", html)
		}
		t.Logf("server log:\n%s", serverLogs.String())
	})

	url := e2etest.GetChromeTestURL(port)
	if err := chromedp.Run(ctx,
		chromedp.Navigate(url),
		e2etest.WaitForWebSocketReady(15*time.Second),
		upload("big.txt", 20<<10),
		e2etest.WaitForText(`#received`, "big.txt", 10*time.Second),
	); err != nil {
		t.Fatalf("20 KB upload under the 100 KB limit: %v", err)
	}

	if err := chromedp.Run(ctx,
		chromedp.SetValue(`#kb`, "10", chromedp.ByQuery),
		chromedp.Click(`form[name="setLimit"] button[type="submit"]`, chromedp.ByQuery),
		e2etest.WaitForText(`#limit`, "10 KB", 10*time.Second),
	); err != nil {
		t.Fatalf("set the limit: %v", err)
	}

	if err := chromedp.Run(ctx,
		chromedp.Reload(),
		e2etest.WaitForWebSocketReady(15*time.Second),
		upload("big-again.txt", 20<<10),
		chromedp.WaitVisible(`#upload-error`, chromedp.ByQuery),
	); err != nil {
		t.Fatalf("20 KB upload over the new 10 KB limit was not refused: %v", err)
	}
	var html string
	if err := chromedp.Run(ctx, chromedp.OuterHTML(`main`, &html, chromedp.ByQuery)); err != nil {
		t.Fatal(err)
	}
	if strings.Contains(html, "big-again.txt") {
		t.Errorf("the refused file was received:\n%s", html)
	}

	if err := chromedp.Run(ctx,
		upload("small.txt", 5<<10),
		e2etest.WaitForText(`#received`, "small.txt", 10*time.Second),
	); err != nil {
		t.Fatalf("5 KB upload under the 10 KB limit: %v", err)
	}

	logs := serverLogs.String()
	if logs == "" {
		t.Fatal("captured no server logs")
	}
	if strings.Contains(logs, "upload resolver panicked") {
		t.Errorf("the resolver panicked:\n%s", logs)
	}
	for _, l := range console.GetErrors() {
		t.Errorf("console error: %s", l.Message)
	}
}
