# Docs-native rewrite (M1)

Rewrite the headings and prose of the 66 docs-native pages the way the landing
page was rewritten in #165: plain feature labels, openings that say what
the reader will do, one word per concept. Demos, code, slugs and nav stay. The 29
mirrored pages are M2, planned once M1 lands. Restyling the docs pages
(`mockups/docs-page.html`) is a separate plan; see § Known gaps.

## State

Done: landing rewrite, prev/next nav fix and `VOICE.md` heading rule (#165, merged).
Plan approved in prereview 2026-11-28. Phases 0 and 1 merged (#168). Phases 2-5 done on
`docs-phase-2`, awaiting review. Next: the M1 PR. M2 is now `2026-11-29-content-design.md`.

## Decisions

- Headings are plain labels for what the section shows: sentence case, two to
  six words, no full stop. "One model, every surface" becomes "How a page
  updates"; "A note on trust" becomes "Validation on the server".
  alternative: keep claim headings and only fix the opaque ones
  because: Livewire, Phoenix, htmx and Fiber all title sections this way, and the
  landing rewrite under this rule was accepted (#165, § Research).
- Each page opens by saying what the reader will build or learn. Background and
  history move below the first demo or code sample, or go.
  alternative: none considered
  because: 4 recipe indexes open with "Most frameworks…" background
  (counter/index.md:10, todos/index.md:10, login/index.md:10,
  progressive-enhancement/index.md:10).
- Keep every demo, code sample, embed, slug, URL and nav entry. Prose may move,
  shrink or fold away; pages don't merge.
  alternative: merge the duplicate pages in this milestone
  because: e2e asserts structure and nav titles, and merges move URLs. Duplicates
  are tracked in § Tracker.
- Show, then tell. Each section leads with its demo, code or table; the prose
  after it says in a sentence or two what to notice.
  alternative: none considered
  because: reviewer, 2026-11-28: "the documentation is still quite verbose.
  apply show and tell to all pages and cut down the length."
- A page that explains a flow or a relationship shows it as a Mermaid diagram
  next to the prose it replaces: who calls what, what reaches whom, which
  steps an update goes through. Diagrams use `%%{init: {"theme": "neutral"}}%%`
  (greys that match the calm theme) and run top-down (`flowchart TD`, or a
  `sequenceDiagram`). Nodes take the site palette through the `base` theme's
  `themeVariables` and two `classDef` roles: `you` (what the reader does,
  accent tint) and `seen` (what the reader sees, accent outline). Edges along
  the flow animate with `eN@{ animate: true }`. No CSS: the reviewer asked for
  Mermaid's own styling and animation.
  alternative: left-to-right flowcharts, or exported images
  because: reviewer, 2026-11-28: "i dont see any visual diagrams or images being
  used to leverage show and tell". A four-box `flowchart LR` scaled to 376×16px
  at 390px wide; top-down keeps labels full size. Mermaid source stays
  editable next to the prose, where an image would drift.
- Supporting material goes in a `<details class="more">` accordion: rationale,
  edge cases, alternatives, configuration. The `<summary>` names the content
  plainly ("Why the state is a value, not a pointer"). `docs.css` styles it as
  one bordered line when closed.
  alternative: a separate "deep dive" page per topic
  because: an accordion keeps the material next to the code it explains, and
  costs nothing to a reader who skips it.
- Reference material, and anything another page links to, goes in a
  `## Appendix` after `## Next steps`. A link into a closed accordion lands on
  nothing visible in some browsers, so `TestAnchors` fails on one.
  alternative: keep linked material in an accordion and open it with script
  because: no script, and the anchor test enforces it.
- The read path (words a reader meets without opening anything) drops at least
  40% per page against `docs-native-plan`, measured by `scripts/read-length.sh`.
  Pages already under 150 read-path words are exempt.
  alternative: none considered
- A page's H1, its front-matter `title:` and its nav entry say the same thing.
  The nine pages where they disagree or carry a teaser change as § H1 changes
  lists. Every other H1 stays.
  alternative: sentence-case every H1
  because: VOICE.md treats the H1 as the page name, and `breadcrumb_test.go`
  pins five section-index H1s ("Learn", "App Recipes", "UI Pattern Recipes"…),
  none of which change. VOICE.md's "Title — a sentence-case clause" allowance
  goes, because every clause in use is a teaser.
- The ui-patterns skeleton (`Template` / `Handler & state` / `When to use`) stays.
  Only its five flagged headings change.
  alternative: rename "Handler & state"
  because: VOICE.md: "Fix the prose under it, not the shape."
- One closing section name on every page: `## Next steps`, a list of links with
  one line each. It replaces "What next?", "Where to go next", "Reading list",
  "See also" and "Related".
  alternative: none considered
- One term per concept, the API's word where there is one (§ Terms).
  alternative: none considered
  because: the audit found "pubsub" spelled six ways and "Tier" used for three
  different things.
- Repeated blocks are said once and linked: the pubsub-vs-server-push table
  stays in `pubsub.md` only, and the "Three consequences" block stays in
  `counter/index.md` only.
  alternative: none considered
- `recipes/apps/index.md` loses its leftover README sections (Testing, CI/CD,
  License, the stale "Test all 5 working examples" at :73).
  alternative: none considered
- Each phase is reviewed in prereview with the Live view before the next starts,
  and lands as its own commit on the `docs-native-rewrite` branch.
  alternative: one review at the end
  because: the landing needed three rounds of comments to converge.

```mermaid
flowchart LR
  A[Audit the section] --> B[Rewrite headings + openings + prose]
  B --> C[voice-check, prereview check, validate]
  C --> D[Restart tinkerdown, chromedp 390/1400]
  D --> E[prereview round with Live view]
  E -->|comments| B
  E -->|approved| F[Commit, next phase]
```

## Files

One decision or criterion per group applies to every file in it.

- `content/getting-started/{index,introduction,install,your-first-app,mental-model}.md`
- `content/recipes/{architecture-flow,custom-attributes,formnovalidate,how-this-site-works,live-releases,progressive-complexity-tree,pubsub,server-push,index}.md`
- `content/recipes/{counter,todos,login,progressive-enhancement,shared-notepad}/index.md`
- `content/recipes/apps/*.md` (10 files)
- `content/recipes/ui-patterns/**/*.md` (34 files; 5 heading changes plus prose)
- `content/contributing/examples.md`, `content/guides/index.md`, `content/reference/index.md`
- `VOICE.md`: "Landing headings name the feature" becomes "Headings name the
  feature" and covers every page. "Every heading that ends in a period has to
  earn one" is retired, because no heading ends in a period. The H1 rule drops
  the "Title — clause" form.
- `content/tinkerdown.yaml`: nav titles for the H1 changes in § H1 changes
- `e2e/anchors_test.go`: every `](/path#slug)` and `](#slug)` link in
  `content/` resolves to a visible element id on the rendered page
- `scripts/read-length.sh`: read-path word count per page, with `--base`
- `content/assets/docs.css`: `details.more` styles
- `scripts/voice-check.sh`: lower `MAX_PASSIVE` if the rewrite reduces the count

Out: `content/changelog.md` (release history), every page with an upstream `source_repo`.

## Tracker

Assumptions, open questions and risks, in one place.

| Item | Type | Severity | Status |
|---|---|---|---|
| A heading rename breaks a `#slug` link, including one from a mirrored page this repo can't edit. `tinkerdown validate` doesn't check anchors; `content/` has 116 such links. | risk | high | Phase 0 adds `e2e/anchors_test.go` |
| The five pages with no `source_repo` (install, how-this-site-works, live-releases, progressive-complexity-tree, ui-patterns/index) are outside `cmd/sync`'s manifest. | assumption | high | verified 2026-11-28: none is in `source-of-truth.yaml`, and sync writes only manifest files |
| No e2e test asserts on h2 text or lead copy; only section-index h1s (`breadcrumb_test.go:32-37`), the Introduction h1 (`docs_ia_test.go:71`) and nav section titles. | assumption | medium | verified 2026-11-28 by grep of `e2e/` |
| `tinkerdown serve` serves stale renders after content edits, so restart it before every browser check. | assumption | medium | seen 2026-11-28 |
| Merge the two progressive-enhancement pages (apps/ and recipes/), both in nav at tinkerdown.yaml:51 and :73? | question | high | open, after M1 |
| Merge the two flash-messages pages (apps/ and ui-patterns/feedback/)? | question | medium | open, after M1 |
| Move the five Concepts deep-dives (pubsub, server-push, architecture-flow, progressive-enhancement, progressive-complexity-tree) out of `recipes/` to match the nav? Moves URLs. | question | medium | open, after M1 |
| The counter appears three times (your-first-app, apps/counter, counter/index). Keep all three? | question | low | resolved in M2: Introduction builds it, Sessions embeds it, `/recipes/counter` redirects |
| The animated diagrams need Mermaid 12 (`e1@-->` edge ids). Tinkerdown v0.4.3 bundles 10.9.5 and fails to parse them, so this branch can't merge before the docs pin moves to the release carrying tinkerdown#399. | risk | high | resolved 2026-11-28: tinkerdown#399 shipped in v0.11.2, docs#167 pins it, and this branch is rebased onto it |
| A node id named `click` breaks a diagram: `class click you` is a parse error, because `click` is a Mermaid keyword. | assumption | low | verified 2026-11-28; ids use `press` |
| Copy drifts back to claims in later phases as context fades. | risk | medium | mitigated by each phase's prereview round and the heading grep |
| `lines="N-M"` includes into large example files (chat `main.go` ×6, seat-picker ×3, upload-modes, avatar-upload) drift silently when the source changes; two Phase 3 ranges already had. Move them to `>>> region:` markers, as progressive-enhancement now does. | risk | medium | open, after M1 |
| `examples/chat/README.md` still ships the invented auto-scroll script and the old rooms design; `examples/flash-messages/README.md` lists colours the template doesn't use. | question | low | open, after M1 |
| The avatar-upload template's `<progress>` never animates on its submit path, and the page explains why. Drop it or wire it up. | question | low | open, after M1 |
| Client `dom/directives.ts:434` documents a 300ms animate default; the code uses 500ms. | question | low | open, client repo |
| The client's loading bar (`dom/loading-indicator.ts:33`) sets an inline `style`, so every example's "no inline style" check fails when the bar is up, as `TestLogin_E2E` did under full-suite load. The 13 example checks now skip `.lvt-loading-bar`; the fix is to move its CSS into the stylesheet the client already injects, and lvt's `ValidateUIStandards` has the same check. | risk | medium | open, client and lvt repos |
| Under full local `go test ./...` load (8 packages, each with Docker Chrome), one timing-dependent test fails per run, a different one each time: `TestDraftForm`, `TestSharedNotepad_E2E` (5s waits), `TestCalmThemeAcceptance` (measures fonts before `docs.css` applies), `TestSpineValidation`, `TestLogin_E2E_SubpathMount`, `TestAvatarUploadE2E` (all subtests fail at 0.00s: setup). Each passes 3/3 alone; CI passes. Wait on the condition, not a fixed budget. | risk Fixed 2026-12-02: `TestDraftForm` starts a fresh browser per scenario, and each fetched the client script and stylesheet from the CDN; under load that fetch stalled and the page had no client. The test now serves CDN assets from its own process (`serveCDNFromCache`). Fixed sleeps in `TestDraftForm`, `TestSpineValidation`, `TestCalmThemeAcceptance` and the login subpath test became waits on the real condition (`waitFor`, `waitClientReady`). `TestSharedNotepad_E2E` and `TestAvatarUploadE2E` did not reproduce and are unchanged. | risk | medium | mostly resolved 2026-12-02 |
| `FlashExpiry` is checked only at render, so the progress-bar demo needs `nudgeFlashExpiry` and a no-op action to clear an expired flash. A server-side timer would remove the workaround. | question | low | open, livetemplate repo |
| `TestLargeTable_DeleteLatency_10k` (`examples/patterns`) fails: Chrome times out loading the 10k-row page before the latency check. Fix it on the rewrite branch as a Phase 0 task, or as its own issue and PR? | question | high | open. Fails on `main` at `85b51bf` (run 2026-11-28) and on #165's branch, so the rewrite didn't cause it |

## Acceptance criteria

Each phase:
- [ ] `/simplify` run on the phase's diff.
- [ ] `bash scripts/voice-check.sh` passes.
- [ ] `prereview check <changed files>` reports no `no-announcing-phrases` or
  `say-apps` finding. Sentence-length findings on raw HTML are livetemplate/prereview#298.
- [ ] `tinkerdown validate content/` reports 0 errors.
- [ ] `GOWORK=off E2E_BASE_URL=http://127.0.0.1:8084 go test ./e2e/...` passes.
- [ ] `make sweep SWEEP_URL=http://127.0.0.1:8084` flags no new page.
- [ ] `GOWORK=off E2E_BASE_URL=http://127.0.0.1:8084 go test ./e2e/ -run TestAnchors` passes.
- [ ] `scripts/read-length.sh --base docs-native-plan <files>` shows at least -40%
  on every page over 150 read-path words.
- [ ] Every page the phase lists under "Diagrams" has a ` ```mermaid ` block, and in
  chromedp at 390px each rendered diagram is at least 200px tall with no
  horizontal scroll.
- [ ] Every heading in the phase's files matches the heading decision:
  `grep -nE '^#{2,3} .*\.$' <files>` returns nothing.
- [ ] Reviewer approved the phase in prereview.

Milestone:
- [x] `grep -rniE 'pub/sub|publish/subscribe' content/{getting-started,recipes}` returns nothing. ✅ 2026-11-28
- [x] `grep -rn 'Tier [ABC]' content/{getting-started,recipes}` returns nothing. ✅ 2026-11-28
- [x] `grep -rlE '^## (What next\?|Where to go next|Reading list|See also|Related)$' content/{getting-started,recipes}` returns nothing. ✅ 2026-11-28
- [x] The stale references are fixed: `sharedAuth` cited from `pubsub.md:95-97`,
  "the landing page's Step 4" at `loading-states.md:64`, the GitHub link for
  progressive complexity at `apps/index.md:28`.

## Constraints

- Never hand-edit a mirrored page (CLAUDE.md). Fix upstream in M2.
- Never put a blank line inside a `<pre>` block on an HTML page.
- H1 text changes break `breadcrumb_test.go` and nav. Rename an H1 only on purpose, with the test updated.
- No first person, no "we" (VOICE.md). Second person for instructions.
- Run the seeded site (tinkerdown v0.4.3 plus `cmd/site` on :9091) for every
  browser check. The PATH `tinkerdown` is a `dev` build that fails on `content/.md`.

## Terms

| Concept | Use | Replaces |
|---|---|---|
| publish/subscribe | pubsub (Pubsub at the start of a sentence or heading) | pub/sub, PubSub in prose, Pub/Sub, publish/subscribe |
| several tabs, one user | sync across tabs | multi-tab sync, peer fan-out, peer refresh |
| several users | sync across users | multiplayer, cross-user real time |
| progressive enhancement modes | WebSocket / HTTP / no JavaScript | Tier A / B / C |
| loading feedback approaches | approach | tier (loading-states.md:14) |
| `lvt-*` usage levels | Tier 1 / Tier 2 (the mirrored guide's words) | unchanged |
| the WebSocket-off app | HTTP only | WebSocket Disabled |

## H1 changes

H1, front-matter `title:` and nav entry all become the "New" text.

| Page | H1 now | Nav now | New |
|---|---|---|---|
| recipes/apps/file-tree.md | File Tree — a template that calls itself | File Tree | File Tree |
| recipes/apps/seat-picker.md | Seat Picker — cross-user real time, standard HTML | Seat Picker | Seat Picker |
| recipes/apps/upload-modes.md | Upload Modes — one input, four destinations | Upload Modes | Upload Modes |
| recipes/apps/ws-disabled.md | WebSocket Disabled | HTTP Only | HTTP Only |
| recipes/counter/index.md | Counter, deeper | Counter (Deep Dive) | Counter (Deep Dive) |
| recipes/todos/index.md | Todos: a real LiveTemplate app | Todos | Todos |
| recipes/shared-notepad/index.md | Shared notepad: BasicAuth + per-user state + explicit peer refresh | Shared Notepad | Shared Notepad |
| recipes/progressive-enhancement/index.md | Progressive enhancement: graceful degradation | Transports & Progressive Enhancement | Transports & Progressive Enhancement |
| recipes/ui-patterns/navigation/tabs.md | Tabs (HATEOAS) | Tabs | Tabs |
| recipes/ui-patterns/realtime/multi-user-sync.md | Multi-User Refresh | Multi-User Refresh | Multi-User Sync |

## Phases

### Phase 0: anchor check

Audit: list the 116 `#slug` links in `content/` and which rendered pages they target.
Implementation: `e2e/anchors_test.go` loads each target page once and checks every
linked id exists. Fix any link already broken on `main`, so later failures mean
a rename broke it.
Acceptance: the test passes on the rewrite branch before Phase 1 starts.
Learn: the first run found two links already broken on `main`. `recipes/pubsub.md:97`
cited a `sharedAuth` that the counter replaced with `AnonymousAuthenticator`;
fixed. `reference/session.md:227` links `#connection-registry` but the heading
renders `#connectionregistry`; mirrored, so it sits in `knownBroken` until
livetemplate fixes `docs/references/session.md`. tinkerdown's watch mode adds a
copy of the sidebar on every content reload (32 sections after three edits),
which fails `TestDocsIASidebarSections` until the server restarts. `make sweep`
shares one 10-minute budget (`e2e/cmd/sweep/main.go:101`); the large-table
timeouts use it up, and the last pages in the run report `context deadline
exceeded` while loading fine on their own.

### Phase 1: getting-started (5 pages)

Audit: re-read the 5 pages against § Terms. `your-first-app.md:117` puts
`lvt:session:<groupID>` and "ACL-exempt" in a first tutorial.
Diagrams: introduction (click to patch), mental-model (the update cycle),
your-first-app (step 6, publish to your tabs).
Implementation: headings ("When LiveTemplate fits" becomes "When to use it"),
openings, the announcing lines (install.md:8, :16, your-first-app.md:41, :104),
and getting-started/index.md:12-17, which repeats introduction.md:47-51.
Acceptance: § Acceptance criteria, each phase.
Learn: `TestDocsIAIntroduction` pins the Introduction's links to all three
Learn pages, so a "Next steps" list there can't drop one. `/simplify` on prose
caught the Introduction repeating the landing's comparison row for row; it now
links to `/#compare`, and the landing owns the comparison. Passive constructions
fell from 34 to 31, and `MAX_PASSIVE` follows. Two inbound anchors moved with
the renames (`apps/counter.md`, `apps/seat-picker.md`); `TestAnchors` confirms them. The first
pass cut the read path only 15%; show-then-tell with accordions and an appendix
took it to 58% (2,820 to 1,173 words). Accordion titles count toward the
passive-voice check, so "How sessions are assigned" became "Who shares a session".

### Phase 2: recipe deep-dives (9 top-level pages)

Audit: architecture-flow.md repeats mental-model.md:44-89. Decide which keeps it.
Diagrams: architecture-flow and pubsub have sequence diagrams already; add one
to server-push (a server timer reaching sessions) and formnovalidate (two
buttons, one validation call).
Implementation: architecture-flow's numbered sentence headings become labels,
plus pubsub, server-push and formnovalidate, how-this-site-works ("The shape of
the dogfood loop"). Fix the `sharedAuth` reference.
Acceptance: as above.
Learn: three agents rewrote the nine pages in parallel from the plan, the
Phase 1 pages as examples, and the diagram template; read path 4,329 to 1,648
words (-61%). A sequence diagram with five participants renders at about 6px on
a 390px phone, so architecture-flow became a top-down flowchart of the same
eight steps; four participants (pubsub) stays readable. An agent's report of a
`validate` failure came from the `dev` tinkerdown on PATH. `/simplify` caught
pubsub's prose contradicting the library: `Publish` skips the sender
(`GetByTopicExcept`), so it reaches every other subscribed connection.

### Phase 3: recipe indexes (5 pages)

Audit: the shared skeleton (intro, walkthrough, "Where this recipe stops",
"What next?"). Keep the skeleton and rename its closing to `Next steps`.
Implementation: openings, the first person in counter/index.md:43, and the
dramatic lines (:107, :113, todos:46, :93, progressive-enhancement:116).
Acceptance: as above.
Learn: the rewrites carried code claims the code doesn't make: a `Sync` method
(removed in v0.10.0), a `GroupID` method, missed actions replayed on reconnect,
and the wrong order for how the client picks a form's action. Four include
ranges had drifted from the source. The altitude review found them, and the fix
pass verified each against the source, which also caught five wrong reviewer
corrections. Check prose against `examples/`, the client and the library every
phase, not only wording. The H1 renames needed `pubsub.md`'s two links to
`counter#...` updated; `TestAnchors` confirmed them.

### Phase 4: apps (10 pages)

Audit: two templates (README-style and narrative). Pick one closing per template.
Diagrams: seat-picker (two users, one seat map), upload-modes (one input, four
destinations), chat.
Implementation: the four apps rows in § H1 changes, the claim headings (seat-picker,
file-tree, upload-modes), cut the README leftovers in apps/index.md.
Acceptance: as above.
Learn: the app pages had drifted furthest from their code. Counter described a
different app, with a Reset action, an env table and a `/live` route. Chat had
an invented auto-scroll script, `ctx.Request()` and `room:` topics the library
rejects. Flash-messages said a flash clears after each action, and `ws-disabled`
named an `examples/ws-disabled/` that doesn't exist. Hand-copied snippets became
`include=` blocks. A balance check over all 49 line-range includes found two
Phase 3 ranges in `counter/index.md` that cut functions in half. `highlight=`
numbers are file-absolute. Chat syncs one user's tabs, not users, so its
diagram and the apps index say tabs. A diagram fanning out to four nodes
renders 376×197 at 390px wide, and the labels stay legible at three words.

### Phase 5: ui-patterns and single pages (37 pages)

Audit: confirm only the five flagged headings break the rule.
Implementation: the two ui-patterns rows in § H1 changes, "Client-owned or
server-owned?" becomes "Choosing an approach", the "Step 4" link. Prose passes on all 33 pages.
contributing/examples.md opens with what the page is for and moves the archive
history below it.
Acceptance: as above, plus the milestone criteria.
Learn: three demos didn't do what their names said. Inline Validation threw
away `ValidateForm` in `Change`, so no error showed while typing; a change
carries only the edited field, so `Change` now keeps only that field's errors.
Multi-User Sync, Presence and Pubsub published to `SelfTopic()`, which on this
site reaches one browser's tabs; they now publish to named topics admitted by
`allowTopic`, and each test has an `Other_Browser_*` subtest using
`chromedp.WithNewBrowserContext()`. The page rewrites found these by checking
prose against code, as Phase 3 warned. The VOICE.md heading rule moved here
from § Files.

## Known gaps

- Mirrored pages keep the old register until M2 lands upstream and a release syncs them.
- Restyling the docs pages (the original request was "rewrite and restyle";
  `mockups/docs-page.html`, `docs-home.html`) has no plan yet. M1 changes words only.
- `docs/proposals/docs-quality-roadmap.md` (untracked, status Proposed) covers IA,
  reference splitting and version metadata, not copy. M1 overlaps it only on the
  homepage comparison (its § 7), which the landing rewrite already has.

## Research

Section headings on comparable docs, read 2026-11-28:
- [Livewire quickstart](https://livewire.laravel.com/docs/quickstart): "Prerequisites", "Install Livewire", "Create a layout", "Next steps"
- [Livewire forms](https://livewire.laravel.com/docs/forms): "Submitting a form", "Adding validation", "Showing a loading indicator", "See also"
- [Phoenix LiveView welcome](https://phoenix-live-view.hexdocs.pm/welcome.html): "What is a LiveView?", "Example", "Bindings", "Navigation"
- [htmx examples](https://htmx.org/examples/): a table of pattern name and "Demonstrates …"; [Click to Edit](https://htmx.org/examples/click-to-edit/) opens with one sentence on the pattern
- [Fiber docs](https://docs.gofiber.io/): "Installation", "Hello, World", "Basic Routing", "Next Steps"
- Landing pages, for the landing rewrite: [htmx](https://htmx.org/), [Hotwire](https://hotwired.dev/), [Livewire](https://livewire.laravel.com/), [Datastar](https://data-star.dev/), [Phoenix](https://www.phoenixframework.org/), [templ](https://templ.guide/), [Alpine](https://alpinejs.dev/), [Fiber](https://gofiber.io/)
