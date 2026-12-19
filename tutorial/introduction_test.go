package tutorial

import (
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	e2etest "github.com/livetemplate/lvt/testing"
)

const introduction = "../content/getting-started/introduction.md"

// TestIntroductionTutorial follows the Introduction page as a reader does. It
// writes only the files the page shows, runs the commands the page gives, and
// drives each of the page's three stages in a browser.
func TestIntroductionTutorial(t *testing.T) {
	if testing.Short() {
		t.Skip("builds and runs the tutorial app in a browser")
	}
	blocks, err := pageBlocks(introduction, "..")
	if err != nil {
		t.Fatal(err)
	}
	pick := func(heading, lang string, want int) []string {
		t.Helper()
		var out []string
		for _, b := range blocks {
			if b.Heading == heading && b.Lang == lang {
				out = append(out, b.Text)
			}
		}
		if len(out) != want {
			t.Fatalf("the page has %d %s blocks under %q, want %d", len(out), lang, heading, want)
		}
		return out
	}
	// substitute changes the one part of a block that the test cannot run as
	// the page shows it, and fails when the page no longer has that part.
	substitute := func(text, old, new string) string {
		t.Helper()
		if strings.Count(text, old) != 1 {
			t.Fatalf("the page does not show %q once in:\n%s", old, text)
		}
		return strings.Replace(text, old, new, 1)
	}

	setup := pick("Create the project", "bash", 1)[0]
	if got := pick("Run it", "bash", 1)[0]; got != "go run .\n" {
		t.Fatalf("the run command is %q, want %q", got, "go run .\n")
	}
	code := pick("Write the state and actions", "go", 4)
	header, state, actions, mainGo := code[0], code[1], code[2], code[3]
	tmpl := pick("Write the template", "html", 1)[0]
	clientTags := pick("Turn JavaScript off", "html", 1)[0]
	syncedState := pick("Sync across tabs", "go", 1)[0]

	// The page takes the newest release. The test takes the version this
	// repository builds against, which is the version the page describes. A
	// scheduled job sets TUTORIAL_LIVETEMPLATE_VERSION=latest, to follow the
	// page with the release a reader gets today.
	const goGet = "go get github.com/livetemplate/livetemplate"
	version, localDir := library(t)
	setup = substitute(setup, goGet+"\n", goGet+"@"+version+"\n")
	// The page listens on every interface at a fixed port. The test listens on
	// localhost, at a port that is free.
	port, err := e2etest.GetFreePort()
	if err != nil {
		t.Fatal(err)
	}
	mainGo = substitute(mainGo, `":9090"`, fmt.Sprintf(`"127.0.0.1:%d"`, port))

	parent := t.TempDir()
	app := &app{dir: filepath.Join(parent, "counter"), port: port}
	run(t, parent, "sh", "-ec", setup)
	if localDir != "" {
		run(t, app.dir, "go", "mod", "edit", "-replace=github.com/livetemplate/livetemplate="+localDir)
	}
	app.write(t, "main.go", mainGo)
	app.write(t, "counter.tmpl", tmpl)
	app.write(t, "counter.go", header+"\n"+state+"\n"+actions)
	run(t, app.dir, "go", "build", "-o", "counter-app", ".")

	// Each stage starts a new server, so the count starts at 0.
	browser := e2etest.NewBrowser(t)
	open := func(t *testing.T, server *e2etest.Server) *e2etest.Tab {
		t.Helper()
		tab := e2etest.OpenTab(t, browser, server.URL)
		tab.WaitText(t, "h1", "Counter: 0")
		return tab
	}
	const increment, decrement = `button[name="increment"]`, `button[name="decrement"]`

	t.Run("Run", func(t *testing.T) {
		server := app.start(t)
		tab := open(t, server)
		tab.WaitConnected(t)
		tab.Click(t, increment)
		tab.WaitText(t, "h1", "Counter: 1")
		if _, ok := tab.WS.FindSentMessage(`"increment"`); !ok {
			t.Errorf("the click did not go over the WebSocket")
		}
		tab.NoConsoleErrors(t)
	})

	t.Run("NoJavaScript", func(t *testing.T) {
		withoutTags := tmpl
		for _, tag := range strings.Split(strings.TrimSpace(clientTags), "\n") {
			withoutTags = substitute(withoutTags, tag, "")
		}
		app.write(t, "counter.tmpl", withoutTags)
		defer app.write(t, "counter.tmpl", tmpl)
		server := app.start(t)
		tab := open(t, server)
		if strings.Contains(tab.HTML(), "<script") {
			t.Fatalf("the page still loads a script after the client tags are removed")
		}
		tab.Click(t, increment)
		tab.WaitText(t, "h1", "Counter: 1")
		tab.Click(t, increment)
		tab.WaitText(t, "h1", "Counter: 2")
		if n := tab.WS.Count(); n != 0 {
			t.Errorf("the page used a WebSocket (%d frames) with JavaScript off", n)
		}
	})

	t.Run("SyncAcrossTabs", func(t *testing.T) {
		app.write(t, "counter.go", header+"\n"+syncedState+"\n"+actions)
		run(t, app.dir, "go", "build", "-o", "counter-app", ".")
		server := app.start(t)
		first := open(t, server)
		first.WaitConnected(t)
		second := open(t, server)
		second.WaitConnected(t)
		first.Click(t, increment)
		first.WaitText(t, "h1", "Counter: 1")
		second.WaitText(t, "h1", "Counter: 1")
		second.Click(t, decrement)
		first.WaitText(t, "h1", "Counter: 0")
		first.NoConsoleErrors(t)
		second.NoConsoleErrors(t)
		e2etest.NoServerProblems(t, server.Logs.String())
	})
}

// library is the livetemplate the test builds the app with:
// TUTORIAL_LIVETEMPLATE_VERSION if it is set, and if not, the one this
// repository builds against. localDir is set when that is a folder on this
// machine, from a go.work file or a replace line, as before a release.
func library(t *testing.T) (version, localDir string) {
	t.Helper()
	if v := os.Getenv("TUTORIAL_LIVETEMPLATE_VERSION"); v != "" {
		t.Logf("livetemplate@%s, from TUTORIAL_LIVETEMPLATE_VERSION", v)
		return v, ""
	}
	const module = "github.com/livetemplate/livetemplate"
	out, err := exec.Command("go", "list", "-m", "-f", "{{.Version}}|{{if or .Main .Replace}}{{.Dir}}{{end}}", module).Output()
	if err != nil {
		t.Fatalf("go list -m %s: %v", module, err)
	}
	version, localDir, _ = strings.Cut(strings.TrimSpace(string(out)), "|")
	if version == "" {
		version = "latest"
	}
	if localDir != "" {
		t.Logf("livetemplate from %s", localDir)
	}
	return version, localDir
}

// goEnv keeps the reader's project out of this repository's Go workspace.
func goEnv() []string {
	return append(os.Environ(), "GOWORK=off", "GOFLAGS=-mod=mod")
}

// run runs a command in dir as the reader does, and fails the test if it fails.
func run(t *testing.T, dir, name string, args ...string) {
	t.Helper()
	cmd := exec.Command(name, args...)
	cmd.Dir, cmd.Env = dir, goEnv()
	if out, err := cmd.CombinedOutput(); err != nil {
		t.Fatalf("%s %s: %v\n%s", name, strings.Join(args, " "), err, out)
	}
}

// app is the reader's project folder and the server built from it.
type app struct {
	dir  string
	port int
}

func (a *app) write(t *testing.T, name, text string) {
	t.Helper()
	if err := os.WriteFile(filepath.Join(a.dir, name), []byte(text), 0o644); err != nil {
		t.Fatal(err)
	}
}

// start runs the built project from its own folder until the test ends.
func (a *app) start(t *testing.T) *e2etest.Server {
	t.Helper()
	t.Chdir(a.dir) // the app reads counter.tmpl from the current folder
	return e2etest.StartServer(t, e2etest.ServerOptions{
		BinaryPath: filepath.Join(a.dir, "counter-app"),
		Port:       a.port,
		Env:        []string{"LVT_DEV_MODE="},
	})
}
