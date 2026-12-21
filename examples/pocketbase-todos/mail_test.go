package main_test

import (
	"bufio"
	"html"
	"io"
	"mime/quotedprintable"
	"net"
	"net/http"
	"regexp"
	"strconv"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/chromedp/chromedp"
)

// mailbox is a fake mail server: it accepts plain SMTP on a local port and
// keeps each message's body, so a test can read the emails PocketBase sends.
type mailbox struct {
	addr string
	mu   sync.Mutex
	got  []string
}

func startMailbox(t *testing.T) *mailbox {
	t.Helper()
	l, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { l.Close() })
	m := &mailbox{addr: l.Addr().String()}
	go func() {
		for {
			c, err := l.Accept()
			if err != nil {
				return
			}
			go m.serve(c)
		}
	}()
	return m
}

func (m *mailbox) serve(c net.Conn) {
	defer c.Close()
	r := bufio.NewReader(c)
	say := func(line string) { _, _ = io.WriteString(c, line+"\r\n") }
	say("220 mailbox")
	for {
		line, err := r.ReadString('\n')
		if err != nil {
			return
		}
		switch cmd := strings.ToUpper(strings.TrimSpace(line)); {
		case strings.HasPrefix(cmd, "EHLO"), strings.HasPrefix(cmd, "HELO"):
			say("250 mailbox")
		case cmd == "DATA":
			say("354 end with a dot")
			var body strings.Builder
			for {
				l, err := r.ReadString('\n')
				if err != nil {
					return
				}
				if l == ".\r\n" {
					break
				}
				body.WriteString(l)
			}
			m.mu.Lock()
			m.got = append(m.got, body.String())
			m.mu.Unlock()
			say("250 kept")
		case cmd == "QUIT":
			say("221 bye")
			return
		default:
			say("250 ok")
		}
	}
}

var signInLink = regexp.MustCompile(`https?://[^"\s<>]+/signin/code\?[^"\s<>)]+`)

// link waits for an email that holds a sign-in link and returns the link.
func (m *mailbox) link(t *testing.T) string {
	t.Helper()
	for deadline := time.Now().Add(15 * time.Second); time.Now().Before(deadline); time.Sleep(100 * time.Millisecond) {
		m.mu.Lock()
		got := append([]string(nil), m.got...)
		m.mu.Unlock()
		for _, raw := range got {
			body, _ := io.ReadAll(quotedprintable.NewReader(strings.NewReader(raw)))
			if found := signInLink.FindString(string(body)); found != "" {
				return html.UnescapeString(found)
			}
		}
	}
	t.Fatal("no email with a sign-in link")
	return ""
}

// TestTasks_SignInWithEmailLink: with OTP on for users and a mail server
// set, the code email holds a link. The link's page names the account and
// signs in with one button; a second use of the link is refused.
func TestTasks_SignInWithEmailLink(t *testing.T) {
	s := startServer(t)
	mail := startMailbox(t)
	host, portText, _ := net.SplitHostPort(mail.addr)
	port, _ := strconv.Atoi(portText)
	tok, _ := s.token(t, "_superusers", admin, adminPw)
	for _, c := range []struct {
		path string
		body map[string]any
	}{
		{"/api/settings", map[string]any{
			"meta": map[string]any{"appURL": chromeURL(s, "")},
			"smtp": map[string]any{"enabled": true, "host": host, "port": port},
		}},
		{"/api/collections/users", map[string]any{"otp": map[string]any{"enabled": true}}},
	} {
		if code, res := s.api(t, http.MethodPatch, c.path, tok, c.body); code != http.StatusOK {
			t.Fatalf("PATCH %s: %d %v", c.path, code, res)
		}
	}
	if code, res := s.api(t, http.MethodPost, "/api/collections/users/records", "",
		map[string]any{"email": "cleo@example.com", "password": "password-123", "passwordConfirm": "password-123"}); code != http.StatusOK {
		t.Fatalf("create user: %d %v", code, res)
	}

	alloc := startChrome(t)
	b := newBrowser(t, alloc)
	if err := chromedp.Run(b.ctx,
		chromedp.Navigate(chromeURL(s, "/signin")), waitReady(),
		chromedp.SendKeys(`form:has(button[name="email-code"]) input[name="email"]`, "cleo@example.com", chromedp.ByQuery),
		chromedp.Click(`button[name="email-code"]`, chromedp.ByQuery),
		chromedp.WaitVisible(`input[name="code"]`, chromedp.ByQuery),
	); err != nil {
		t.Fatalf("ask for a code: %v\n%s", err, bodyHTML(t, b.ctx))
	}
	link := mail.link(t)

	phone := newBrowser(t, alloc)
	var page string
	if err := chromedp.Run(phone.ctx,
		chromedp.Navigate(link),
		chromedp.WaitVisible(`button[name="sign-in-code"]`, chromedp.ByQuery),
		chromedp.Text("main", &page, chromedp.ByQuery),
	); err != nil {
		t.Fatalf("open the link: %v\n%s", err, bodyHTML(t, phone.ctx))
	}
	if !strings.Contains(page, "cleo@example.com") {
		t.Errorf("the link's page does not name the account: %q", page)
	}
	if err := chromedp.Run(phone.ctx,
		chromedp.Click(`button[name="sign-in-code"]`, chromedp.ByQuery),
		chromedp.WaitVisible(`[data-testid="auth-email"]`, chromedp.ByQuery),
	); err != nil {
		t.Fatalf("sign in with the link: %v\n%s", err, bodyHTML(t, phone.ctx))
	}

	again := newBrowser(t, alloc)
	if err := chromedp.Run(again.ctx, chromedp.Navigate(link), chromedp.WaitVisible(`input[name="code"]`, chromedp.ByQuery)); err != nil {
		t.Fatalf("a used link was not refused: %v\n%s", err, bodyHTML(t, again.ctx))
	}
}
