package loginrecipe_test

import (
	"context"
	"fmt"
	"log"
	"net"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/chromedp/cdproto/network"
	"github.com/chromedp/cdproto/security"
	"github.com/chromedp/chromedp"
	"github.com/livetemplate/livetemplate"
	e2etest "github.com/livetemplate/lvt/testing"

	loginrecipe "github.com/livetemplate/docs/examples/login"
)

// testLog writes a server's error log to the test log.
type testLog struct{ t *testing.T }

func (w testLog) Write(p []byte) (int, error) {
	w.t.Logf("server: %s", strings.TrimSpace(string(p)))
	return len(p), nil
}

// serveOnAllInterfaces starts h on a free port that the Chrome container can
// reach, over TLS or plain HTTP, and returns the port.
func serveOnAllInterfaces(t *testing.T, h http.Handler, tls bool) int {
	t.Helper()
	l, err := net.Listen("tcp", "0.0.0.0:0")
	if err != nil {
		t.Fatal(err)
	}
	srv := &httptest.Server{
		Listener: l,
		Config:   &http.Server{Handler: h, ErrorLog: log.New(testLog{t}, "", 0)},
	}
	if tls {
		srv.StartTLS()
	} else {
		srv.Start()
	}
	t.Cleanup(srv.Close)
	return l.Addr().(*net.TCPAddr).Port
}

// TestLogin_SecureCookie signs in over HTTPS in Chrome. Page scripts cannot
// read the sign-in cookie, and Chrome does not send it to a plain HTTP server
// on the same host.
func TestLogin_SecureCookie(t *testing.T) {
	if testing.Short() {
		t.Skip("Skipping E2E test in short mode")
	}
	// The probe cookie has no Secure, so it shows that Chrome sends this
	// host's other cookies to the plain HTTP port.
	app := loginrecipe.Handler(livetemplate.WithDevMode(true))
	appPort := serveOnAllInterfaces(t, http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		http.SetCookie(w, &http.Cookie{Name: "probe", Value: "1", Path: "/"})
		app.ServeHTTP(w, r)
	}), true)

	var (
		mu           sync.Mutex
		plainCookies []string
	)
	plainPort := serveOnAllInterfaces(t, http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		mu.Lock()
		plainCookies = append(plainCookies, r.Header.Get("Cookie"))
		mu.Unlock()
		fmt.Fprint(w, `<h1 id="plain">plain HTTP</h1>`)
	}), false)

	debugPort, err := e2etest.GetFreePort()
	if err != nil {
		t.Fatal(err)
	}
	if err := e2etest.StartDockerChrome(t, debugPort); err != nil {
		t.Fatalf("start Chrome: %v", err)
	}
	defer e2etest.StopDockerChrome(t, debugPort)
	alloc, cancel := chromedp.NewRemoteAllocator(context.Background(), fmt.Sprintf("http://localhost:%d", debugPort))
	defer cancel()

	b := newLoginBrowser(t, alloc, "https")
	defer func() {
		if t.Failed() {
			b.dump(t)
		}
	}()

	httpsURL := strings.Replace(e2etest.GetChromeTestURL(appPort), "http://", "https://", 1)
	if err := chromedp.Run(b.ctx, security.SetIgnoreCertificateErrors(true)); err != nil {
		t.Fatal(err)
	}
	// The client is ready before the test types, so its first update cannot
	// replace the form under the keys.
	if err := chromedp.Run(b.ctx,
		chromedp.Navigate(httpsURL),
		e2etest.WaitForWebSocketReady(15*time.Second),
		chromedp.SendKeys(`#username`, "alice", chromedp.ByQuery),
		chromedp.SendKeys(`#password`, "secret", chromedp.ByQuery),
		chromedp.Click(`button[name="login"]`, chromedp.ByQuery),
		chromedp.WaitVisible(`button[name="signOutEverywhere"]`, chromedp.ByQuery),
	); err != nil {
		t.Fatalf("sign in over HTTPS: %v", err)
	}

	var (
		scriptCookies string
		jar           []*network.Cookie
	)
	if err := chromedp.Run(b.ctx,
		chromedp.Evaluate(`document.cookie`, &scriptCookies),
		chromedp.ActionFunc(func(ctx context.Context) error {
			var err error
			jar, err = network.GetCookies().WithURLs([]string{httpsURL}).Do(ctx)
			return err
		}),
	); err != nil {
		t.Fatal(err)
	}
	if strings.Contains(scriptCookies, "session_token") || !strings.Contains(scriptCookies, "probe=1") {
		t.Errorf("document.cookie = %q, want the probe cookie and no session_token", scriptCookies)
	}
	var session *network.Cookie
	for _, c := range jar {
		if c.Name == "session_token" {
			session = c
			break
		}
	}
	if session == nil {
		t.Fatalf("no session_token in Chrome's cookie jar: %+v", jar)
	}
	if !session.HTTPOnly || !session.Secure {
		t.Errorf("session_token: HttpOnly = %v, Secure = %v, want both true", session.HTTPOnly, session.Secure)
	}

	if err := chromedp.Run(b.ctx,
		chromedp.Navigate(e2etest.GetChromeTestURL(plainPort)),
		chromedp.WaitVisible(`#plain`, chromedp.ByQuery),
	); err != nil {
		t.Fatalf("open the plain HTTP server: %v", err)
	}
	mu.Lock()
	defer mu.Unlock()
	sent := strings.Join(plainCookies, "; ")
	if strings.Contains(sent, "session_token") {
		t.Errorf("plain HTTP request carried the sign-in cookie: %q", sent)
	}
	if !strings.Contains(sent, "probe=1") {
		t.Errorf("plain HTTP request carried %q, want the probe cookie", sent)
	}
}
