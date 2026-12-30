// Command site hosts the docs-site recipe apps on an internal HTTP
// listener. The public-facing docs server is the tinkerdown binary,
// running in the same container; tinkerdown auto-proxies embed-lvt
// blocks here. The block usage on docs pages is:
//
//	embed-lvt path="/apps/<slug>/" upstream="http://localhost:9091"
//
// tinkerdown concatenates upstream + path and fetches
// http://localhost:9091/apps/<slug>/, which this mux serves.
//
// Recipes are imported as Go packages — each exposes `Handler() http.Handler`.
// Adding a recipe is two lines here plus a Go package under
// examples/<slug>/.
package main

import (
	"log"
	"net/http"
	"os"
	"strings"

	"github.com/livetemplate/livetemplate"

	"github.com/livetemplate/docs/examples/counter"
	counterbasic "github.com/livetemplate/docs/examples/counter-basic"
	customattributes "github.com/livetemplate/docs/examples/custom-attributes"
	draftform "github.com/livetemplate/docs/examples/draft-form"
	filetree "github.com/livetemplate/docs/examples/file-tree"
	"github.com/livetemplate/docs/examples/greet"
	greetasync "github.com/livetemplate/docs/examples/greet-async"
	greetloading "github.com/livetemplate/docs/examples/greet-loading"
	greetloadingserver "github.com/livetemplate/docs/examples/greet-loading-server"
	greetnojs "github.com/livetemplate/docs/examples/greet-nojs"
	greetvalidate "github.com/livetemplate/docs/examples/greet-validate"
	greetwall "github.com/livetemplate/docs/examples/greet-wall"
	livedashboard "github.com/livetemplate/docs/examples/live-dashboard"
	loginrecipe "github.com/livetemplate/docs/examples/login"
	"github.com/livetemplate/docs/examples/patterns"
	pe "github.com/livetemplate/docs/examples/progressive-enhancement"
	readinglist "github.com/livetemplate/docs/examples/reading-list"
	remountboard "github.com/livetemplate/docs/examples/remount-board"
	seatpicker "github.com/livetemplate/docs/examples/seat-picker"
	notepad "github.com/livetemplate/docs/examples/shared-notepad"
	slowpage "github.com/livetemplate/docs/examples/slow-page"
	streamticker "github.com/livetemplate/docs/examples/stream-ticker"
	"github.com/livetemplate/docs/examples/todos"
	updatereadout "github.com/livetemplate/docs/examples/update-readout"
	uploadlimits "github.com/livetemplate/docs/examples/upload-limits"
)

func main() {
	// Origin allowlist shared by every recipe — the docs binary serves
	// from one of these hosts in production (Fly prod, Fly staging) or
	// localhost / devbox during dev. Defining it once avoids drift when
	// new origins (e.g. preview deploys) are added.
	allowedOrigins := []string{
		"https://livetemplate.fly.dev",
		"https://livetemplate-docs-staging.fly.dev",
		"http://localhost:8080",
		"http://localhost:8084",
		"http://localhost:8099",
		"http://localhost:9091",
		"http://localhost:9191",
		"http://127.0.0.1:8080",
		"http://127.0.0.1:8084",
		"http://127.0.0.1:8099",
		"http://127.0.0.1:9091",
		"http://127.0.0.1:9191",
		"http://devbox:8084",
		"http://devbox:9091",
		"http://devbox:9191",
		"http://100.123.67.113:8084", // devbox tailscale IP (preview over IP)
		"http://100.123.67.113:9091",
		"http://100.123.67.113:9191",
	}
	// A preview behind another host or port (a review proxy, a tunnel) adds
	// its origins here, comma-separated, instead of editing the list.
	for _, o := range strings.Split(os.Getenv("EXTRA_ALLOWED_ORIGINS"), ",") {
		if o = strings.TrimSpace(o); o != "" {
			allowedOrigins = append(allowedOrigins, o)
		}
	}

	mux := http.NewServeMux()
	// Recipes are mounted under /apps/<slug>/ to match the embed-lvt
	// `path=` attribute on docs pages. Tinkerdown's auto-proxy
	// concatenates upstream + path, so the loopback URL is identity:
	//   page embed-lvt path="/apps/counter/" upstream="http://localhost:9091"
	//   → tinkerdown fetches http://localhost:9091/apps/counter/
	//   → mux routes to counter.Handler()
	mux.Handle("/apps/counter/", http.StripPrefix("/apps/counter", counter.Handler(
		livetemplate.WithAllowedOrigins(allowedOrigins),
	)))

	// seat-picker is the cross-user real-time recipe. Unlike counter (whose
	// state is per-browser), its Controller is a process-wide singleton, so
	// every visitor shares one seat hall — that shared state is the demo:
	// open it in two windows and watch selections appear live across them.
	// Same shared-state shape as the realtime UI patterns.
	mux.Handle("/apps/seat-picker/", http.StripPrefix("/apps/seat-picker", seatpicker.Handler(
		livetemplate.WithAllowedOrigins(allowedOrigins),
	)))

	// counter-basic is the counter of the first half of the Introduction. Its
	// count has no sync word, so each tab keeps its own. /apps/counter/ is the
	// same app with that word, which the Introduction ends with.
	mux.Handle("/apps/counter-basic/", http.StripPrefix("/apps/counter-basic", counterbasic.Handler(
		livetemplate.WithAllowedOrigins(allowedOrigins),
	)))

	// file-tree is the recursive-template recipe: a directory tree whose
	// template invokes itself for each child. This is the shape {{template}}
	// inlining cannot express — livetemplate leaves the self-referential call
	// un-inlined and evaluates it at build time (v0.19.0+). Starring a file
	// several levels down scopes the update to that leaf rather than re-sending
	// the branch, which is what makes deep trees practical over the wire.
	mux.Handle("/apps/file-tree/", http.StripPrefix("/apps/file-tree", filetree.Handler(
		livetemplate.WithAllowedOrigins(allowedOrigins),
	)))

	// custom-attributes is the authoring recipe for app-defined lvt-x:*
	// attributes: a star rating that dispatches an action, a copy button, and
	// keyboard shortcuts the server can switch off. The handlers are pushed
	// onto window.lvtAttributes from an inline script in the template.
	mux.Handle("/apps/custom-attributes/", http.StripPrefix("/apps/custom-attributes", customattributes.Handler(
		livetemplate.WithAllowedOrigins(allowedOrigins),
	)))

	// live-dashboard is the out-of-band fan-out recipe: one process-wide
	// background goroutine calls handler.Publish("dashboard", "Refresh", nil)
	// and every connected browser re-renders — no per-tab timer, no Session
	// registry. Anonymous auth + a single shared developer topic (authorized by
	// WithTopicACL), so the inline docs embed works without an auth prompt.
	mux.Handle("/apps/live-dashboard/", http.StripPrefix("/apps/live-dashboard", livedashboard.Handler(
		livetemplate.WithAllowedOrigins(allowedOrigins),
	)))

	// stream-ticker feeds a channel of prices into each page with
	// livetemplate.Stream; one goroutine publishes to the feed.
	mux.Handle("/apps/stream-ticker/", http.StripPrefix("/apps/stream-ticker", streamticker.Handler(
		livetemplate.WithAllowedOrigins(allowedOrigins),
	)))

	// slow-page: Async in Mount loads a report of 3 seconds. Its docs page links to it and does not
	// embed it, because the fetch of an embed is no browser: it waits for the report.
	mux.Handle("/apps/slow-page/", http.StripPrefix("/apps/slow-page", slowpage.Handler(
		livetemplate.WithAllowedOrigins(allowedOrigins),
	)))

	// remount-board: a plain admin form at /apps/remount-board/admin sets a
	// service status and calls Remount on that board's topic. The form only
	// picks from fixed values, so the public demo takes no free text.
	mux.Handle("/apps/remount-board/", http.StripPrefix("/apps/remount-board", remountboard.Handler(
		livetemplate.WithAllowedOrigins(allowedOrigins),
	)))

	// update-readout shows the message and the record of a change of its own
	// list. It makes the record in the action, so no visitor sees another one's.
	mux.Handle("/apps/update-readout/", http.StripPrefix("/apps/update-readout", updatereadout.Handler(
		livetemplate.WithAllowedOrigins(allowedOrigins),
	)))

	// upload-limits: WithUploadResolver reads the limit an admin sets (10 or
	// 100 KB) on each upload. Received files are deleted at once.
	mux.Handle("/apps/upload-limits/", http.StripPrefix("/apps/upload-limits", uploadlimits.Handler(
		livetemplate.WithAllowedOrigins(allowedOrigins),
	)))

	// reading-list is the one app on the landing page: a plain form adds a
	// title and a debounced search box filters the list.
	mux.Handle("/apps/reading-list/", http.StripPrefix("/apps/reading-list", readinglist.Handler(
		livetemplate.WithAllowedOrigins(allowedOrigins),
	)))

	// greet is the tiny "hello, name" app shown live in the homepage hero
	// (Step 1 of the progressive-narrative spine), beside its own app.tmpl /
	// app.go source. WebSocket-enabled: the hero's "under the hood" animation
	// reveals the real WS round-trip, so the app runs WS to match.
	mux.Handle("/apps/greet/", http.StripPrefix("/apps/greet", greet.Handler(
		livetemplate.WithAllowedOrigins(allowedOrigins),
	)))

	// The progressive-narrative spine's middle steps (2-4) each run a live
	// app, but with WebSocket DISABLED — request/response is exactly what they
	// teach. The client falls back to HTTP fetch (Step 4's "works without JS"
	// degrades further to a plain form POST when JS itself is off).
	//
	//   Step 2 — greet-validate: server-side field validation (NewFieldError),
	//            WS-disabled (a single submit; HTTP fetch is reliable here).
	//   Step 4 — greet-nojs:     the SAME greet handler, remounted WS-disabled,
	//                            proving transport is a config flag, not a rewrite.
	mux.Handle("/apps/greet-validate/", http.StripPrefix("/apps/greet-validate", greetvalidate.Handler(
		livetemplate.WithAllowedOrigins(allowedOrigins),
		livetemplate.WithWebSocketDisabled(),
	)))
	// greet-nojs is Step 4 ("works without JavaScript"): mounted WS-disabled and
	// shown live in a script-disabled iframe so the reader can watch the plain
	// HTTP form-POST round-trip. mountStripped also rewrites the POST-Redirect-
	// GET Location (the handler emits "/") back under this prefix, so the no-JS
	// submit lands on the greet page instead of bouncing to the site root.
	mux.Handle("/apps/greet-nojs/", mountStripped("/apps/greet-nojs", greetnojs.Handler(
		livetemplate.WithAllowedOrigins(allowedOrigins),
		livetemplate.WithWebSocketDisabled(),
	)))

	// draft-form demonstrates server-side formnovalidate: "Publish" validates
	// the required title; "Save draft" carries formnovalidate so the SAME
	// ctx.ValidateForm() call is skipped. The default mount keeps WebSocket on;
	// the /no-js/ mount is WS-disabled (mountStripped rewrites the PRG Location
	// back under the prefix) so the reader can watch the skip hold over a plain
	// HTTP form POST — the tier where the kebab-case save-draft button name also
	// routes to SaveDraft verbatim.
	mux.Handle("/apps/draft-form/", http.StripPrefix("/apps/draft-form", draftform.Handler(
		livetemplate.WithAllowedOrigins(allowedOrigins),
	)))
	mux.Handle("/apps/draft-form/no-js/", mountStripped("/apps/draft-form/no-js", draftform.Handler(
		livetemplate.WithAllowedOrigins(allowedOrigins),
		livetemplate.WithWebSocketDisabled(),
	)))

	// Step 3 — greet-loading: the HTML-declared loading spinner (a class the
	// client toggles on pending/done). WS-disabled like the other middle
	// steps; the loading lifecycle resolves over either transport.
	mux.Handle("/apps/greet-loading/", http.StripPrefix("/apps/greet-loading", greetloading.Handler(
		livetemplate.WithAllowedOrigins(allowedOrigins),
		livetemplate.WithWebSocketDisabled(),
	)))
	// The manual two-action variant: Loading lives in server state and is
	// cleared by a follow-up server push. Since the Async swap it is no longer
	// on the landing page — it is referenced from the loading-states recipe as
	// the shape you still need when the spinner must survive a reconnect, which
	// {{.lvt.Pending}} cannot express. Keeps WebSocket enabled.
	mux.Handle("/apps/greet-loading-server/", http.StripPrefix("/apps/greet-loading-server", greetloadingserver.Handler(
		livetemplate.WithAllowedOrigins(allowedOrigins),
	)))
	// Step 4's server-owned loading panel: same behavior as
	// greet-loading-server but collapsed to one method via livetemplate.Async
	// and {{.lvt.Pending}}, with no Loading field in state. WebSocket-enabled
	// (Async dispatches the completion via DispatchChan on the event loop).
	mux.Handle("/apps/greet-async/", http.StripPrefix("/apps/greet-async", greetasync.Handler(
		livetemplate.WithAllowedOrigins(allowedOrigins),
	)))

	// greet-wall is the spine's climax (Steps 5-7) and the one shared,
	// WebSocket-enabled real-time app on the landing: per-user tab sync
	// (SelfTopic), a cross-user shared wall, and server-initiated push. Like
	// seat-picker its controller is a process-wide singleton, so every visitor
	// shares one wall — open it in two windows to watch greetings appear live.
	mux.Handle("/apps/greet-wall/", http.StripPrefix("/apps/greet-wall", greetwall.Handler(
		livetemplate.WithAllowedOrigins(allowedOrigins),
	)))

	// UI pattern live apps are mounted under /apps/ (like every other embedded
	// recipe app), so the docs URL space /recipes/ui-patterns/<cat>/<slug> is
	// free for the per-pattern markdown pages. The existing /apps/ proxy route
	// forwards here; no per-category proxy routes are needed. The per-pattern
	// docs pages embed these via embed-lvt path="/apps/ui-patterns/<cat>/<slug>".
	//
	// Production options: AnonymousAuthenticator (default — per-browser
	// session group), explicit origin allowlist for the docs deploy
	// targets. The handler package's Handler signature accepts opts so
	// the e2e test-server can run in dev mode (WithDevMode(true)), which
	// relaxes the origin check for random-port test setups.
	mux.Handle("/apps/ui-patterns/", http.StripPrefix("/apps/ui-patterns", patterns.Handler("/apps/ui-patterns",
		livetemplate.WithAuthenticator(&livetemplate.AnonymousAuthenticator{}),
		livetemplate.WithAllowedOrigins(allowedOrigins),
	)))

	// todos is mounted at /apps/todos/ — recipe-only (no public catalog
	// like patterns). Auth is intrinsic to the recipe (BasicAuth with
	// alice/bob inside todos.Handler), so cmd/site only supplies the
	// origin allowlist for the docs deploy targets.
	mux.Handle("/apps/todos/", http.StripPrefix("/apps/todos", todos.Handler(
		livetemplate.WithAllowedOrigins(allowedOrigins),
	)))

	// progressive-enhancement is mounted twice from one handler package
	// — the only difference is WithWebSocketDisabled on the /no-ws/
	// mount. Tier A (default) demonstrates JS+WS; Tier B (no-ws) shows
	// the client falling back to HTTP fetch when the server rejects WS
	// upgrades; Tier C (no-JS) is the same Tier A URL viewed with
	// JavaScript disabled in the browser — the recipe page describes
	// how to try it.
	mux.Handle("/apps/progressive-enhancement/", http.StripPrefix("/apps/progressive-enhancement", pe.Handler(
		livetemplate.WithAllowedOrigins(allowedOrigins),
	)))
	mux.Handle("/apps/progressive-enhancement/no-ws/", http.StripPrefix("/apps/progressive-enhancement/no-ws", pe.Handler(
		livetemplate.WithAllowedOrigins(allowedOrigins),
		livetemplate.WithWebSocketDisabled(),
	)))

	// login — form-based session auth (lvt-form:no-intercept POST + 303
	// + Set-Cookie + OnConnect server-push). The recipe page links to
	// this URL ("Launch demo →") rather than embedding it inline,
	// because lvt-form:no-intercept posts to the current URL — which on
	// the docs page is the markdown route, not the recipe handler. Auth
	// is intrinsic (password "secret"). The first argument is the mount
	// path the recipe redirects to after Login/Logout — http.StripPrefix
	// strips it before the handler sees the request URL, so the handler
	// can't reconstruct it.
	mux.Handle("/apps/login/", http.StripPrefix("/apps/login", loginrecipe.Handler(
		livetemplate.WithAllowedOrigins(allowedOrigins),
	)))

	// shared-notepad — per-user state map + explicit peer refresh via
	// ctx.Publish(ctx.SelfTopic(), "Refresh", nil). The recipe TEACHES BasicAuth
	// (the e2e suite + examples/shared-notepad use notepad.NewDemoBasicAuth);
	// the embed here uses AnonymousAuthenticator because tinkerdown's
	// embed-lvt server-side prefetch can't forward Authorization headers.
	// Same-browser tabs share the cookie, so the Publish-to-SelfTopic
	// multi-tab refresh story still works in the embed. With nobody signed
	// in, the controller keys notes by session group, so each browser gets
	// its own.
	mux.Handle("/apps/shared-notepad/", http.StripPrefix("/apps/shared-notepad", notepad.Handler(
		livetemplate.WithAllowedOrigins(allowedOrigins),
		livetemplate.WithAuthenticator(&livetemplate.AnonymousAuthenticator{}),
	)))

	addr := ":" + getenv("RECIPES_PORT", "9091")
	log.Printf("docs-site recipes listening on %s", addr)
	log.Fatal(http.ListenAndServe(addr, mux))
}

func getenv(key, fallback string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return fallback
}

// mountStripped is http.StripPrefix plus redirect-Location rewriting. A recipe
// mounted under a prefix sees its root as "/", so the POST-Redirect-GET path
// (the no-JS form-submit transport) emits a root-absolute Location like "/" —
// which, unstripped, points at the site root rather than back under the mount.
// This re-adds the prefix to such Locations so a no-JS submit returns to the
// recipe. Locations already under the prefix, or absolute URLs, pass through.
func mountStripped(prefix string, h http.Handler) http.Handler {
	stripped := http.StripPrefix(prefix, h)
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		stripped.ServeHTTP(&locationPrefixer{ResponseWriter: w, prefix: prefix}, r)
	})
}

// locationPrefixer rewrites a root-absolute redirect Location to sit under
// prefix, just before the status line is written.
type locationPrefixer struct {
	http.ResponseWriter
	prefix  string
	written bool
}

func (lp *locationPrefixer) WriteHeader(code int) {
	if !lp.written {
		lp.written = true
		if loc := lp.Header().Get("Location"); strings.HasPrefix(loc, "/") &&
			!strings.HasPrefix(loc, "//") && // protocol-relative URL, leave it
			!strings.HasPrefix(loc, lp.prefix+"/") && loc != lp.prefix {
			lp.Header().Set("Location", lp.prefix+loc)
		}
	}
	lp.ResponseWriter.WriteHeader(code)
}
