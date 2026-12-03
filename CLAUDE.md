# Working in this repo

## Write content with the Simple English skill

Before you write or edit a page under `content/`, load the `simple-english`
skill (https://github.com/AminBlg/SimpleEnglish) and apply its rules. Use short sentences, active voice and simple
tenses. Do not use contractions, semicolons or em-dashes. Use one word for one
meaning.

The landing page leads with one selling point: you write a reactive app in
plain HTML, and you add an `lvt-*` attribute only for behavior that HTML cannot
express. It shows one example, and it shows the patch that the server sends.

`scripts/voice-check.sh` counts the faults that a script can find. It cannot
tell you if a page is clear.

## Never hand-edit a changelog page

`content/changelog/{livetemplate,client,cli}.md` are copied from each repo's
`CHANGELOG.md` by `cmd/sync` on every release (`content/_meta/source-of-truth.yaml`),
and the copy overwrites the file. Fix a changelog in its source repo.

Every other page is written here. The guides, reference, CLI, client and
contributing pages were mirrored until 2026-11-29; they were copied one last
time and are now ordinary docs pages (`docs/plans/2026-11-29-content-design.md`).
Pages listed in `scripts/voice-pending.txt` are waiting for their rewrite, and
`voice-check.sh` skips them until then.

## Builds and tests

```bash
GOWORK=off make test          # everything
make test-e2e                 # chromedp, needs the site serving
make sweep SWEEP_URL=...      # sitemap crawl for overflow
```

Verify UI in a real browser, never `curl`. `/recipes/ui-patterns/lists/large-table`
is a 4.9 MB page that times out the sweep on production too — that flag is
pre-existing.

## Editing `content/index.md`

Never put a blank line inside a `<pre>` block. Goldmark ends the HTML block
there and re-parses the rest as markdown: indentation is stripped and `<p>` tags
appear inside the `<code>`. The file carries a note saying so.
