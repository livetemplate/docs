// Package patterns is the docs-native fold of examples/patterns —
// 37 reactive UI pattern handlers exposed as a single Go package
// consumable by docs/cmd/site. There is no main() here: production
// runs via the docs single-binary container, mounted by cmd/site at
// /apps/ui-patterns/ with StripPrefix.
//
// Architecture notes:
//
//   - The templates ship as an embed.FS, and livetemplate reads them from it.
//     {{basePath}} in a template is a function of newLayoutTmplWithOpts.
//
//   - Inner mux registrations DROP the public recipe prefix. cmd/site
//     StripPrefix strips "/apps/ui-patterns" so a request
//     "/apps/ui-patterns/realtime/pubsub" reaches this mux as
//     "/realtime/pubsub".
package patterns

import (
	"embed"
	"html/template"
	"net/http"
	"slices"
	"strings"
	"sync"

	"github.com/livetemplate/livetemplate"
)

// stripPatternsPrefix turns "/patterns/forms/click-to-edit" into
// "/forms/click-to-edit". Used by PatternLink.RelPath() so the catalog
// index can navigate within the docs container at any mount prefix
// without the data.go entries hardcoding any specific prefix.
func stripPatternsPrefix(p string) string {
	return strings.TrimPrefix(p, "/patterns")
}

//go:embed templates
var templateFS embed.FS

var (
	pkgBasePath string
	pkgBaseOpts []livetemplate.Option
	handlerOnce sync.Once
	rootHandler http.Handler
)

// Handler returns an http.Handler that serves all 37 pattern routes
// plus /api/index.json. Mount it with
// http.StripPrefix; the basePath argument is the prefix the docs
// container exposes externally (e.g. "/apps/ui-patterns").
//
// basePath has no trailing slash. A template reads it as {{basePath}}.
//
// Calling Handler more than once returns the same first-call handler
// (handlerOnce); the package-level state is one-shot per process.
// Pass extra livetemplate.Options as opts — these are appended to
// every internal template construction. Production callers (cmd/site)
// supply WithAuthenticator + WithAllowedOrigins; test-server callers
// run in dev mode (WithDevMode(true)), which relaxes the origin check so
// random per-test ports work over the WS upgrade.
//
// Why options aren't hardcoded here: production wants strict origin
// allowlisting, but the e2e test framework spins up servers on random
// ports the allowlist can't anticipate. Letting callers pick the
// origin policy keeps both cases first-class.
func Handler(basePath string, opts ...livetemplate.Option) http.Handler {
	handlerOnce.Do(func() {
		pkgBasePath = basePath
		pkgBaseOpts = opts
		rootHandler = buildMux()
	})
	return rootHandler
}

// newLayoutTmpl is the canonical template constructor used by every
// handler factory. files are paths in templateFS.
func newLayoutTmpl(files ...string) *livetemplate.Template {
	return newLayoutTmplWithOpts(files)
}

// newLayoutTmplWithOpts is the variant for handlers that need extra
// options — file-upload + preserve-inputs use
// it to add WithUpload configs.
func newLayoutTmplWithOpts(files []string, extra ...livetemplate.Option) *livetemplate.Template {
	opts := []livetemplate.Option{
		livetemplate.WithParseFS(templateFS, files...),
		livetemplate.WithFuncs(template.FuncMap{"basePath": func() string { return pkgBasePath }}),
	}
	return livetemplate.Must(livetemplate.New("layout", slices.Concat(opts, pkgBaseOpts, extra)...))
}

// allowTopic admits one named topic past the library's deny-all topic
// ACL. The realtime patterns use it so a change in one browser reaches
// every other browser, not only the sender's own tabs.
func allowTopic(name string) livetemplate.Option {
	return livetemplate.WithTopicACL(func(topic, _ string, _ *http.Request) (bool, error) {
		return topic == name, nil
	})
}

// buildMux registers every pattern route, the API index, and the
// dev-mode static asset routes. Routes are registered without the
// public recipe prefix — cmd/site's StripPrefix layer handles the
// external mount path.
func buildMux() http.Handler {
	mux := http.NewServeMux()

	// Index — catalog landing page (renders all 37 patterns).
	mux.Handle("/", indexHandler())

	// Forms & Editing
	mux.Handle("/forms/click-to-edit", clickToEditHandler())
	mux.Handle("/forms/edit-row", editRowHandler())
	mux.Handle("/forms/inline-validation", inlineValidationHandler())
	mux.Handle("/forms/bulk-update", bulkUpdateHandler())
	mux.Handle("/forms/reset-input", resetInputHandler())
	mux.Handle("/forms/file-upload", fileUploadHandler())
	mux.Handle("/forms/preserve-inputs", preserveInputsHandler())
	mux.Handle("/forms/pay-once", payOnceHandler())
	mux.Handle("/forms/autosave", autosaveHandler())
	mux.Handle("/forms/custom-editor", customEditorHandler())

	// Lists & Data
	mux.Handle("/lists/delete-row", deleteRowHandler())
	mux.Handle("/lists/click-to-load", clickToLoadHandler())
	mux.Handle("/lists/infinite-scroll", infiniteScrollHandler())
	mux.Handle("/lists/value-select", valueSelectHandler())
	mux.Handle("/lists/sortable", sortableHandler())
	mux.Handle("/lists/large-table", largeTableHandler())
	mux.Handle("/lists/clickable-row", clickableRowHandler())

	// Search & Filtering
	mux.Handle("/search/active-search", activeSearchHandler())
	mux.Handle("/search/url-filters", urlFiltersHandler())

	// Loading & Progress
	mux.Handle("/loading/lazy-loading", lazyLoadingHandler())
	mux.Handle("/loading/progress-bar", progressBarHandler())
	mux.Handle("/loading/async-operations", asyncOperationsHandler())

	// Dialogs, Tabs & Navigation
	mux.Handle("/navigation/modal-dialog", modalDialogHandler())
	mux.Handle("/navigation/confirm-dialog", confirmDialogHandler())
	mux.Handle("/navigation/tabs", tabsHandler())
	mux.Handle("/navigation/spa-navigation", spaNavigationHandler())
	mux.Handle("/navigation/keyboard-shortcuts", keyboardShortcutsHandler())

	// Visual Feedback
	mux.Handle("/feedback/animations", animationsHandler())
	mux.Handle("/feedback/loading-states", loadingStatesHandler())
	mux.Handle("/feedback/highlight", highlightHandler())
	mux.Handle("/feedback/flash-messages", flashMessagesHandler())

	// Real-Time & Multi-User
	mux.Handle("/realtime/multi-user-sync", multiUserSyncHandler())
	mux.Handle("/realtime/pubsub", pubsubHandler())
	mux.Handle("/realtime/presence", presenceHandler())
	mux.Handle("/realtime/reconnection", reconnectionHandler())
	mux.Handle("/realtime/live-preview", livePreviewHandler())
	mux.Handle("/realtime/server-push", serverPushHandler())

	// JSON catalog index — same shape as upstream examples/patterns
	// served (kept for forward-compat consumers; unused in B1).
	mux.Handle("/api/index.json", apiIndexHandler())

	return mux
}

// indexHandler renders the catalog landing page that lists all 37
// patterns grouped by category. Templates use {{$.BasePath}}-style
// access to the categories slice via state.
func indexHandler() http.Handler {
	tmpl := newLayoutTmpl("templates/layout.tmpl", "templates/index.tmpl")
	return tmpl.Handle(&IndexController{}, livetemplate.AsState(&IndexState{
		Categories: allPatterns(),
	}))
}

// IndexController serves the pattern catalog index page.
type IndexController struct{}

// IndexState holds the categorized pattern list for the index page.
type IndexState struct {
	Title      string
	Category   string
	Categories []PatternCategory
}
