// Package tutorial reads a docs page the way a reader does: as the code
// blocks it shows, in order, with each include= block replaced by the text it
// includes. The tests in this package build an app from those blocks, so a
// page that shows code that does not work fails here.
package tutorial

import (
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
	"testing"
)

// pageBlock is one fenced code block of a page.
type pageBlock struct {
	Heading string // the "## " heading the block is under, "" before the first
	Lang    string // the fence language: go, html, bash
	Text    string // what the page shows, ending in one newline
}

var (
	fenceRE = regexp.MustCompile("^```([A-Za-z0-9-]+)(.*)$")
	attrRE  = regexp.MustCompile(`([a-z]+)="([^"]*)"`)
)

// pageBlocks returns the code blocks of the page at pagePath. root is the folder
// that site-rooted include paths, such as "/examples/counter/counter.go",
// start from.
func pageBlocks(pagePath, root string) ([]pageBlock, error) {
	data, err := os.ReadFile(pagePath)
	if err != nil {
		return nil, err
	}
	var (
		blocks  []pageBlock
		heading string
		open    *pageBlock
		body    []string
	)
	for i, line := range strings.Split(string(data), "\n") {
		if open == nil {
			if h, ok := strings.CutPrefix(line, "## "); ok {
				heading = strings.TrimSpace(h)
				continue
			}
			m := fenceRE.FindStringSubmatch(line)
			if m == nil {
				continue
			}
			open = &pageBlock{Heading: heading, Lang: m[1]}
			body = nil
			attrs := map[string]string{}
			for _, a := range attrRE.FindAllStringSubmatch(m[2], -1) {
				attrs[a[1]] = a[2]
			}
			if path, ok := attrs["include"]; ok {
				// The site also includes a range of lines. No tutorial needs
				// that, so it is refused and not read as the whole file.
				if attrs["lines"] != "" {
					return nil, fmt.Errorf("%s:%d: lines= is not supported here, use region=", pagePath, i+1)
				}
				open.Text, err = included(filepath.Join(root, filepath.FromSlash(path)), attrs["region"])
				if err != nil {
					return nil, fmt.Errorf("%s:%d: %w", pagePath, i+1, err)
				}
			}
			continue
		}
		if line != "```" {
			body = append(body, line)
			continue
		}
		if open.Text == "" {
			open.Text = strings.Join(body, "\n") + "\n"
		}
		blocks = append(blocks, *open)
		open = nil
	}
	if open != nil {
		return nil, fmt.Errorf("%s: a code block is not closed", pagePath)
	}
	return blocks, nil
}

// included returns the part of a file that an include= block shows: the lines
// between the region's markers, or the whole file.
func included(path, region string) (string, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return "", err
	}
	lines := strings.Split(strings.TrimRight(string(data), "\n"), "\n")
	if region != "" {
		start := slices.IndexFunc(lines, func(l string) bool { return strings.Contains(l, ">>> region:"+region) })
		end := slices.IndexFunc(lines, func(l string) bool { return strings.Contains(l, "<<< region:"+region) })
		if start == -1 || end <= start {
			return "", fmt.Errorf("region %q is not in %s", region, path)
		}
		lines = lines[start+1 : end]
	}
	return strings.TrimRight(strings.Join(lines, "\n"), "\n") + "\n", nil
}

func TestBlocks(t *testing.T) {
	got, err := pageBlocks("testdata/page.md", "testdata")
	if err != nil {
		t.Fatal(err)
	}
	want := []pageBlock{
		{"", "bash", "echo before any heading\n"},
		{"First", "go", "var A = 1\n"},
		{"First", "mermaid", "flowchart TD\n"},
		{"Second", "go", "package x\n\n// >>> region:one\nvar A = 1\n\n// <<< region:one\n\nvar B = 2\nvar C = 3\n"},
		{"Second", "html", "<p>{{.A}}</p>\n"},
	}
	if !slices.Equal(got, want) {
		t.Errorf("Blocks = %#v\nwant %#v", got, want)
	}
}

// A region that is not there is an error, and so is a range of lines.
func TestBlocksRefuses(t *testing.T) {
	for name, fence := range map[string]string{
		"a region that is not in the file": "```go include=\"/x.go\" region=\"absent\"\n```\n",
		"a range of lines":                 "```go include=\"/x.go\" lines=\"1-2\"\n```\n",
		"a block that is not closed":       "```go\n",
	} {
		page := filepath.Join(t.TempDir(), "page.md")
		if err := os.WriteFile(page, []byte(fence), 0o644); err != nil {
			t.Fatal(err)
		}
		if _, err := pageBlocks(page, "testdata/src"); err == nil {
			t.Errorf("%s returned no error", name)
		}
	}
}
