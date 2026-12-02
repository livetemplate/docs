# Audit slice B: content/recipes/apps/* and content/recipes/ui-patterns/**

All 44 pages carry `source_repo: https://github.com/livetemplate/docs`, so none are mirrored. Word counts are `wc -w` and include front matter. Line numbers are real file lines.

Nav context (`content/tinkerdown.yaml`): Learn (your-first-app, mental-model) → Concepts (controller-pattern, error-handling, **Transports & PE** `recipes/progressive-enhancement/index.md`, **Pubsub** `recipes/pubsub.md`, **Server push** `recipes/server-push.md`) → Recipes (`apps/counter`, formnovalidate, `recipes/counter/`, `apps/progressive-enhancement`, `apps/ws-disabled`, `apps/flash-messages`, reference/uploads) → UI Patterns → Apps (index, todos, login, chat, seat-picker, file-tree, custom-attributes, avatar-upload, upload-modes, shared-notepad).

Structural problem before any page: four `apps/*` pages (counter, progressive-enhancement, ws-disabled, flash-messages) sit in the **Recipes** nav section (tinkerdown.yaml:64-75), while `apps/index.md:14-19` lists them as the "Start here" group of **Apps**. `recipes/index.md:14-16,33` links them a third time. Each of those four lands *after* the Concepts page that already covers it.

---

## apps/

### content/recipes/apps/index.md  (words: 328, mirrored: no)
- Purpose: hub for the runnable apps (app developer).
- Introduces: none.
- Re-explains: C-lvt-attrs, the progressive complexity rule at line 12 (canonical `guides/progressive-complexity.md`).
- Assumes before introduced: none.
- Side quests / meta: "Contributing an example — how to add an app here" (41), contributor meta; move to the contributing section. "### Loading the client" (60-62) repeats `getting-started/install.md`; cut. "### Related projects" (64-68) links to the ecosystem repos; cut (Ecosystem nav owns it). "### Running an app" (45-58) is useful, but it is the only place the `cmd/` vs `main.go` convention lives, so keep it.
- Overlap: `recipes/index.md` lists the same apps (~70%).
- Verdict: TRIM. Cut 41 and 60-68. Settle which nav section the four "Start here" apps live in.

### content/recipes/apps/counter.md  (words: 444, mirrored: no)
- Purpose: the counter app, with actions and sync across tabs (app developer).
- Introduces: none uniquely.
- Re-explains: C-actions, C-state (27), C-controller in "Controller or state" (29-34, canonical `reference/controller-pattern.md`), C-button-name (41), C-nojs (41, canonical your-first-app Step 5), C-pubsub SelfTopic (27, canonical your-first-app Step 6 and `recipes/pubsub.md`), C-session AnonymousAuthenticator cookie (48, canonical `recipes/counter/#how-session-groups-work`), C-diff (50-63, canonical `getting-started/mental-model.md#patching-the-page`).
- Assumes before introduced: none (it comes after Learn).
- Side quests / meta: "The library's own counter test template has six dynamic values… (`testdata/e2e/counter/update_02_large_increment.golden.json`)" (53) points the reader at the library's test fixtures; cut or move the JSON to mental-model. "--dev relaxes the WebSocket origin check… only the docs hosts and a few localhost ports may connect" (82) is about this site's deploy, not the reader's app; cut. 84 repeats `LoadEnvConfig` and install; cut.
- Overlap: `getting-started/your-first-app.md` Steps 2-6 (~75%, same `examples/counter` regions and the same embed). `recipes/counter/index.md` (~60%, same embed, `state` region and SelfTopic story). That makes three pages on one app.
- Verdict: DROP. Your First App builds it and Counter (Deep Dive) explains it. Move the "What a click sends" JSON into mental-model if it is wanted.

### content/recipes/apps/progressive-enhancement.md  (words: 368, mirrored: no)
- Purpose: one todo app with and without JS (app developer).
- Introduces: `WithProgressiveEnhancement(false)` in "Turning it off" (37-50). Nothing else on the page is unique.
- Re-explains: C-nojs/PRG with 303 See Other (24-28), C-flash cookie across the redirect (30-35), C-button-name `name="add"` (22). All three are canonical in `recipes/progressive-enhancement/index.md` (lines 79-86 and 116-119 there), which uses the same embed and the same `add-form` region.
- Assumes before introduced: none.
- Side quests / meta: "`LVT_PROGRESSIVE_ENHANCEMENT=false` does the same, but only in an app that passes `LoadEnvConfig()` through `ToOptions()`. This one doesn't." (46) is a footnote about the example; cut. "### Files" (70-76) lists the example's files, including the e2e test; cut.
- Overlap: `recipes/progressive-enhancement/index.md` (~85%). Concepts puts that page *earlier* in the nav, so this one is pure repetition.
- Verdict: MERGE into `recipes/progressive-enhancement/index.md`. Move only "Turning it off" (37-50) there.

### content/recipes/apps/ws-disabled.md  (words: 260, mirrored: no)
- Purpose: the same todo app with `WithWebSocketDisabled()` (app developer).
- Introduces: the HEAD probe and the `X-LiveTemplate-WebSocket: disabled` header (23-28), plus when to use it: "behind a proxy, a firewall…" (21).
- Re-explains: C-transport HTTP mode and "sync doesn't work over HTTP" (30). Both are canonical in `recipes/progressive-enhancement/index.md` "Over HTTP" and "What each mode can't do", which use the same `/no-ws/` embed.
- Assumes before introduced: none.
- Side quests / meta: "### Files" (49-53) is a repo file list with tests; cut.
- Overlap: `recipes/progressive-enhancement/index.md#over-http` (~80%).
- Verdict: MERGE into the transports page's "Over HTTP" section. Move lines 21 and 23-28 into its existing "The refused upgrade" detail.

### content/recipes/apps/flash-messages.md  (words: 247, mirrored: no)
- Purpose: flash vs field error (app developer).
- Introduces: the flash vs field error comparison table (26-34).
- Re-explains: C-flash SetFlash/HasFlash/FlashTag/ClearFlash/FlashExpiry (12-41). Canonical: `reference/error-handling.md#flash-messages` (441-604, which has its own "Errors vs Flash Messages" at 445) and the live `ui-patterns/feedback/flash-messages.md`.
- Assumes before introduced: none.
- Side quests / meta: none. Note that it has **no embed**: the only "app" page with nothing to try.
- Overlap: `ui-patterns/feedback/flash-messages.md` (~60%). `reference/error-handling.md` flash sections (~80%).
- Verdict: MERGE. The table goes to `reference/error-handling.md#errors-vs-flash-messages`, if that section lacks the "Lasts" row. Line 34 ("Flash belongs to one connection") and the redirect caveat (39) go to the ui-pattern page. Then drop this page and the `examples/flash-messages` link.

### content/recipes/apps/chat.md  (words: 934, mirrored: no)
- Purpose: a realtime chat room (app developer).
- Introduces: OnConnect resetting per-tab state (59-62), `lvt-fx:scroll` (76), rooms as topics (134-145), rate-limit keyed by GroupID (149-163), and an authenticator with one global group (186-205).
- Re-explains: C-controller vs C-state in "What goes where" (42-47, canonical `reference/controller-pattern.md`; also repeated in apps/counter 29-34). C-pubsub Subscribe/Publish/SelfTopic (49-57, canonical `recipes/pubsub.md`). C-session one cookie per browser (33, canonical `recipes/counter/#how-session-groups-work`). C-actions "Method names are action names" (69). The constant-group authenticator (186-205) repeats `recipes/counter/` "Sharing one counter with every visitor". The topic ACL (145) repeats `recipes/pubsub.md`.
- Assumes before introduced: C-persist ("keep the room in persisted state", 145) and C-session `GroupID()` (154). Persist is only explained in ui-patterns/realtime/reconnection and `reference/session.md` (Deploy, later).
- Side quests / meta: "To start from scratch with the `simple` kit… `lvt new chat --kit simple`… `--kit multi`" (99-106) is a CLI detour; move to `cli/`. The mermaid (14-31) restates the pubsub diagram in `recipes/pubsub.md:14-35` with only the labels changed.
- Overlap: `recipes/pubsub.md` (~35%). `ui-patterns/realtime/pubsub.md` (~40%: both are a shared message log with a join form, a mutex and a publish).
- Verdict: TRIM. Cut 42-47, 99-106 and the duplicate diagram. Cut 186-205 down to a link to Counter (Deep Dive). The appendix "Before production" (147-205) holds most of the page's unique value; promote it.

### content/recipes/apps/seat-picker.md  (words: 610, mirrored: no)
- Purpose: sync across users on a named topic, with ownership by session (app developer).
- Introduces: a cross-user named topic `event/main` (57-68), seat ownership by `ctx.GroupID()` with the reasons (77-86), and holds and conflicts (88-90).
- Re-explains: C-button-name/value (55, canonical `reference/server-actions.md`). "A publish skips the connection that sent it" (40, canonical `recipes/pubsub.md`). The ACL (68). "How this differs from chat and todos" (70-75) compares this page with other pages instead of saying what it does.
- Assumes before introduced: none.
- Side quests / meta: "The markup carries no `hx-*`, `x-*` or `lvt-*` attributes" (55) holds the page against other frameworks; cut the hx/x part. "…fails on any inline event handler or inline style" (105) describes the test suite; cut. Cut 70-75, or reduce it to one line.
- Overlap: `ui-patterns/realtime/multi-user-sync.md` and `presence.md` show the same named-topic shape (~30%).
- Verdict: KEEP (TRIM 55, 70-75, 105). It is the only page on cross-user ownership.

### content/recipes/apps/file-tree.md  (words: 394, mirrored: no)
- Purpose: a recursive template (app developer).
- Introduces: a self-invoking `{{template}}` (19-24), keying `data-key` on the full path (26), and the depth limit `WithMaxTemplateDepth` (46-51).
- Re-explains: C-diff, per-leaf updates (37-44), lightly.
- Assumes before introduced: "statics and dynamics" (31) is never defined for the reader in Learn/Concepts except mental-model.
- Side quests / meta: "Why recursion failed before v0.19.0" (28-35) is version archaeology; cut, or reduce it to one line in `reference/template-support-matrix.md`. "Before per-leaf diffing, a change under a branch re-sent the whole branch… about 100 times the bytes" (42) is changelog material; cut. "the end-to-end test checks that" (40) is test meta; cut.
- Overlap: `reference/template-support-matrix.md#recursion-depth` (depth limit, ~20%).
- Verdict: TRIM. Without 28-35 and 42 the page is the pattern and its limit.

### content/recipes/apps/avatar-upload.md  (words: 495, mirrored: no)
- Purpose: a single-image upload on an ordinary form submit (app developer).
- Introduces: an upload that rides a plain multipart submit, validation by `UploadConfig` (50-65), and saving from `TempPath` (40-48).
- Re-explains: C-uploads Volume default and `Dir` (17-24, canonical `reference/uploads.md#volume--staged-to-the-servers-disk`). The chunked `lvt-upload` path (33-38, canonical `ui-patterns/forms/file-upload.md`). C-button-name (48). `lvt-form:preserve` (31, canonical `ui-patterns/forms/preserve-inputs.md`).
- Assumes before introduced: none (reference/uploads sits earlier in the nav).
- Side quests / meta: "The end-to-end test drives the same flow" (81); cut.
- Overlap: `ui-patterns/forms/file-upload.md` Tier 1 (~45%). `apps/upload-modes.md#volume` (~20%).
- Verdict: KEEP (TRIM 17-24 down to a link). Its validation and preview angle sets it apart from the File Upload pattern.

### content/recipes/apps/upload-modes.md  (words: 858, mirrored: no)
- Purpose: one input with four destinations (app developer).
- Introduces: the mode comparison as a runnable app, and Proxied `UploadStreamer`/`OnUpload` (71-79).
- Re-explains: C-uploads modes table (33-40) and per-mode prose (63-110), all canonical in `reference/uploads.md#upload-modes` (35-160). `lvt-upload-with` (81-101) is canonical at `reference/uploads.md` 74-147 ("Sending form fields with an upload", "Marked fields are multipart-only").
- Assumes before introduced: none.
- Side quests / meta: version archaeology at "which keeps configs written before modes existed working" (42-47). More at "Since `@livetemplate/client` v0.19.1… The old denylist failed open" (84) and "From client v0.20.0, the console warns" (99). Issue numbers "([#449])… ([#448])" (115). Cut all of these. 45 and 84 belong in the changelog. "The end-to-end test… checks that the Proxied upload leaves no file" (133) is test meta; cut.
- Overlap: `reference/uploads.md#upload-modes` (~60%).
- Verdict: TRIM. Keep the diagram, the four inputs and Proxied. Replace the table and the marked-fields details with links to the reference.

---

## ui-patterns/

Every pattern page has the same shape: a one-line claim, an embed, Template, Handler & state, When to use, Next steps. It works. The repetition sits in the explanatory sentences, which re-teach the same five mechanisms on page after page (see the slice summary).

### content/recipes/ui-patterns/index.md  (words: 232, mirrored: no)
- Purpose: catalog hub (app developer). Half the page is site meta.
- Introduces: none.
- Re-explains: none.
- Side quests / meta: the rendered catalog prints "Loaded N categories from the in-process patterns endpoint" (15); cut the sentence and keep the list. "### How this page works" (34-58) covers the tinkerdown `lvt-source` REST source, `cmd/site`, cache TTL, "the package is right: open an issue or PR" (56). It is entirely about how the docs site renders this page; cut, or move to `recipes/how-this-site-works.md`.
- Overlap: none.
- Verdict: TRIM (drop 15 and 34-58).

### forms/click-to-edit.md  (words: 145, mirrored: no)
- Purpose: a read-only record that becomes a form in place.
- Introduces: an `{{if .Editing}}` toggle.
- Re-explains: C-button-name "Each button's `name` is the action it runs" (20).
- Overlap: `forms/edit-row.md` (~70%: same Edit/Save/Cancel trio, one flag vs one ID).
- Verdict: MERGE with edit-row into one "Edit in place" page with two demos, or KEEP both if every pattern keeps one demo. Weak case for two pages.

### forms/edit-row.md  (words: 151, mirrored: no)
- Purpose: inline row editing in a table.
- Introduces: `EditingID` instead of per-row flags (30).
- Re-explains: C-button-name/value (20).
- Overlap: click-to-edit (~70%).
- Verdict: MERGE with click-to-edit (see above).

### forms/inline-validation.md  (words: 217, mirrored: no)
- Purpose: server validation read from the HTML attributes.
- Introduces: C-validation `ValidateForm` reading the template's rules, `AriaInvalid`/`ErrorTag` (20, 32-37), `errorsForSentFields` (30).
- Re-explains: Change() auto-wiring (30; also in active-search, live-preview, value-select, large-table; canonical `reference/controller-pattern.md:79`).
- Assumes before introduced: none.
- Verdict: KEEP. It is the only demo of attribute-derived validation.

### forms/bulk-update.md  (words: 115, mirrored: no)
- Purpose: one submit saves many checkboxes.
- Introduces: `active-<id>` naming with `ctx.GetBool` (20, 30).
- Re-explains: none. It is the only pattern page with no Next steps.
- Verdict: KEEP (thin but distinct).

### forms/reset-input.md  (words: 134, mirrored: no)
- Purpose: the client resets a form after a successful submit.
- Introduces: the default `form.reset()` after success, and the no-JS reload behaviour (20).
- Overlap: `forms/preserve-inputs.md` (~60%; each page is the other's inverse and they link to each other).
- Verdict: MERGE with preserve-inputs into one "Form reset after submit" page: the default, then `lvt-form:preserve`.

### forms/preserve-inputs.md  (words: 168, mirrored: no)
- Purpose: `lvt-form:preserve`.
- Introduces: `lvt-form:preserve`, and the fact that a server can't refill a file input (20).
- Re-explains: the reset rule from reset-input (20, 30).
- Side quests: the title "Preserving File Inputs" undersells a page about all fields (8).
- Overlap: reset-input (~60%). The same attribute is also explained in avatar-upload:31 and reconnection:39.
- Verdict: MERGE with reset-input.

### forms/file-upload.md  (words: 193, mirrored: no)
- Purpose: a plain multipart upload vs a chunked one with progress.
- Introduces: C-uploads at the pattern level, Tier 1 vs Tier 2 (20).
- Re-explains: Volume default in "Where the bytes go" (32-37, canonical `reference/uploads.md`; also avatar-upload 17, upload-modes 63-65).
- Overlap: `apps/avatar-upload.md` (~45%).
- Verdict: KEEP. Cut 32-37 down to a link.

### lists/delete-row.md  (words: 150, mirrored: no)
- Purpose: remove one row from a shared table.
- Introduces: a controller-held shared snapshot copied into session state (30).
- Re-explains: `data-key` keyed diff (20; also click-to-load, large-table, animations, file-tree).
- Assumes before introduced: `lvt-fx:animate="slide"` (20), which the nav does not introduce until feedback/animations, in a later category.
- Overlap: `lists/large-table.md` covers delete as well (~40%).
- Verdict: KEEP.

### lists/click-to-load.md  (words: 129, mirrored: no)
- Purpose: a Load More button.
- Introduces: `HasMore` paging.
- Re-explains: C-button-name (20), data-key (30).
- Overlap: `lists/infinite-scroll.md` (~75%, which says so itself: "It matches Click to Load except for the dataset", 30).
- Verdict: MERGE with infinite-scroll into one "Pagination" page: the button, then the sentinel.

### lists/infinite-scroll.md  (words: 169, mirrored: no)
- Purpose: load on scroll.
- Introduces: `lvt-scroll-sentinel` (20), and one `load_more` in flight at a time (32-37).
- Overlap: click-to-load (~75%).
- Verdict: MERGE with click-to-load.

### lists/value-select.md  (words: 157, mirrored: no)
- Purpose: dependent dropdowns.
- Introduces: field-aware `Change` (30).
- Re-explains: Change() wiring (20).
- Verdict: KEEP.

### lists/sortable.md  (words: 227, mirrored: no)
- Purpose: drag-to-reorder.
- Introduces: `lvt-on:dragstart/dragover/drop`, `dragSourceKey`/`dragTargetKey` (20, 30).
- Re-explains: the stale-session-copy mutex rule (30; also delete-row, large-table).
- Assumes before introduced: `lvt-on:` (20), which navigation/keyboard-shortcuts introduces later in the nav.
- Side quests: "What this demo leaves out" (33-37) is honest and useful; keep.
- Verdict: KEEP.

### lists/large-table.md  (words: 232, mirrored: no)
- Purpose: a 10k-row grid with filter, sort and edit.
- Introduces: shared rows with a view per session (32-37).
- Re-explains: data-key (20), Change debounce (20), controller vs state (35; canonical controller-pattern).
- Side quests: "`LARGE_TABLE_SIZE` overrides the 10,000-row seed" (35) is an example knob; cut. The CLAUDE.md note says this 4.9 MB page times out the sweep; consider a smaller default seed.
- Overlap: delete-row (~40%).
- Verdict: KEEP (TRIM 35).

### search/active-search.md  (words: 157, mirrored: no)
- Purpose: filter as you type.
- Introduces: Change() auto-wiring, which is introduced here *in prose* (20).
- Re-explains: the same Change() paragraph appears in `realtime/live-preview.md:20` and `reference/controller-pattern.md:79`.
- Overlap: `realtime/live-preview.md` (~50%: the same mechanism with a different output).
- Verdict: KEEP. Make it the one place in ui-patterns that explains Change() wiring.

### search/url-filters.md  (words: 157, mirrored: no)
- Purpose: filter state carried in the URL.
- Introduces: query-string links with an allowlist read in Mount (30).
- Re-explains: `ctx.Action() == ""` (30; also tabs:28 and lazy-loading:35). `reference/controller-pattern.md:174` calls this idiom "older" and recommends the new lifecycle helpers, yet three patterns teach it.
- Overlap: `navigation/tabs.md` (~70%: links with `aria-current`, Mount reads the param, an allowlist).
- Verdict: MERGE with tabs, or keep one and link the other. Switch the idiom to the current helper in either case.

### loading/lazy-loading.md  (words: 225, mirrored: no)
- Purpose: send the page at once, push the slow part in later.
- Introduces: OnConnect goroutine → TriggerAction → DataLoaded (30), and reconnect guards (32-37).
- Re-explains: C-push. `recipes/server-push.md:29-45` uses the *same* example (OnConnect, goroutine, `DataLoaded`) with no demo.
- Assumes before introduced: none (server push is in Concepts).
- Overlap: `recipes/server-push.md` "Updating one session" (~70%).
- Verdict: KEEP, and make `recipes/server-push.md` embed this demo instead of its own code sample.

### loading/progress-bar.md  (words: 223, mirrored: no)
- Purpose: a server-driven progress bar.
- Introduces: a repeated TriggerAction, `tickWithRetry`, and why one field persists and another doesn't (35).
- Re-explains: the TriggerAction goroutine (30).
- Assumes before introduced: `lvt:"persist"` (35), explained properly only in realtime/reconnection (later) and `reference/session.md` (Deploy).
- Overlap: `realtime/server-push.md` (~60%: goroutine, ticks, TriggerAction).
- Verdict: KEEP. MERGE realtime/server-push into this page or into `recipes/server-push.md`.

### loading/async-operations.md  (words: 373, mirrored: no)
- Purpose: a four-state slow call that can fail.
- Introduces: idle/loading/success/error state.
- Re-explains: "For most slow work, start with `livetemplate.Async`" (34) and "Why this page uses two actions instead" (36-41). Both restate `recipes/server-push.md` "When to use Async instead" (47-54) and the table in `feedback/loading-states.md` (38-45). The page teaches the shape it then tells the reader not to use first.
- Assumes before introduced: C-async `Async` is only in `reference/api#async` (Reference, later).
- Overlap: lazy-loading (~40%), loading-states table (~30%).
- Verdict: TRIM. Either demo `Async` (the recommended path) or say in one line why this demo can't use it. Drop the second Async-vs-TriggerAction explanation.

### navigation/modal-dialog.md  (words: 201, mirrored: no)
- Purpose: a native `<dialog>` with a form.
- Introduces: `command`/`commandfor`, and auto-close on success (20-27).
- Re-explains: `AriaInvalid`/`ErrorTag` (20; canonical inline-validation).
- Overlap: `navigation/confirm-dialog.md` (~50%, same `command`/`commandfor` mechanism).
- Verdict: KEEP, or MERGE confirm-dialog in as a second section.

### navigation/confirm-dialog.md  (words: 174, mirrored: no)
- Purpose: confirm before delete.
- Introduces: a dialog per row, and the CSP reason for no inline `confirm()` (22-27).
- Re-explains: button name/value with `ctx.GetString("value")` (37; also seat-picker:55).
- Overlap: modal-dialog (~50%).
- Verdict: MERGE into modal-dialog (weak). KEEP is defensible.

### navigation/tabs.md  (words: 170, mirrored: no)
- Purpose: tabs as `?tab=` links.
- Re-explains: url-filters' Mount and allowlist idiom (28). SPA same-path routing (20).
- Overlap: `search/url-filters.md` (~70%).
- Verdict: MERGE with url-filters (see there).

### navigation/spa-navigation.md  (words: 275, mirrored: no)
- Purpose: link interception with no router.
- Introduces: C-navigation `__navigate__` vs fetch-and-swap (20-39), `lvt-nav:no-intercept` (48).
- Re-explains: none.
- Side quests: the `__navigate__` label in the diagram (24) is a wire-level internal name that the reader never types; consider "navigate message".
- Overlap: `reference/navigate.md` (not read in depth).
- Verdict: KEEP.

### navigation/keyboard-shortcuts.md  (words: 132, mirrored: no)
- Purpose: window key bindings.
- Introduces: `lvt-on:window:keydown`, `lvt-key` (18).
- Verdict: KEEP.

### feedback/animations.md  (words: 155, mirrored: no)
- Purpose: `lvt-fx:animate`.
- Introduces: `lvt-fx:animate`, `--lvt-animate-duration` (20-22).
- Re-explains: data-key (20).
- Side quests: "The client also records every element it has animated in a `WeakSet`" (20) is a client implementation detail; cut.
- Overlap: highlight (~50%, a sibling `lvt-fx` effect with the same page shape).
- Verdict: KEEP, or MERGE with highlight into "lvt-fx effects" (weak).

### feedback/highlight.md  (words: 163, mirrored: no)
- Purpose: `lvt-fx:highlight`.
- Introduces: highlight and its CSS variables (20-27).
- Verdict: KEEP (see animations).

### feedback/loading-states.md  (words: 273, mirrored: no)
- Purpose: pending feedback in the browser.
- Introduces: automatic `aria-busy` and fieldset disable, `lvt-form:disable-with`, `lvt-el:…:on:pending` (20).
- Re-explains: the "Choosing an approach" table (38-45), the third copy of Async-vs-TriggerAction (see async-operations).
- Side quests: "Since `@livetemplate/client` v0.18.1 the client re-applies `lvt-el:` classes…" (22) is version archaeology; keep the fact and cut the version. The `greet-loading-server` link (45) points to an app that no page in this slice introduces.
- Assumes before introduced: `Async`, `{{.lvt.Pending}}` (43), only in Reference.
- Verdict: TRIM (22; move the 38-45 table to `recipes/server-push.md` and link it).

### feedback/flash-messages.md  (words: 217, mirrored: no)
- Purpose: render flash with `FlashTag`.
- Introduces: FlashTag roles (20), and an expiry nudge via TriggerAction (32-37).
- Re-explains: C-flash basics (canonical `reference/error-handling.md#flash-messages`; also apps/flash-messages, apps/progressive-enhancement:30-35).
- Overlap: `apps/flash-messages.md` (~60%).
- Verdict: KEEP as the single demo-backed flash page and absorb apps/flash-messages. Lines 32-37 hint at a library gap (expiry runs only on render); if that is a limitation, link `reference/limitations.md`.

### realtime/multi-user-sync.md  (words: 186, mirrored: no)
- Purpose: a counter shared by every visitor on a named topic.
- Introduces: nothing the Concepts pubsub page lacks.
- Re-explains: C-pubsub named topic and ACL. "Why a named topic" (32-37) is **verbatim** the same detail as `presence.md:32-37`, and its point recurs in `pubsub.md:27` and `recipes/pubsub.md:107-112`.
- Side quests: "which `allowTopic` in `examples/patterns/handler.go` does" (35) refers to a file outside the page's code blocks; show the call or cut it.
- Overlap: `recipes/pubsub.md` "Two tabs, one counter" (~60%). `realtime/presence.md` (~70%).
- Verdict: DROP, or MERGE into presence. Counter, Your First App and Counter (Deep Dive) already cover counter sync.

### realtime/pubsub.md  (words: 183, mirrored: no)
- Purpose: a shared message log.
- Introduces: nothing. `recipes/pubsub.md:100-167` embeds the *same* demo (`/apps/ui-patterns/realtime/pubsub`) and walks the *same four* regions (`pubsub-state`, `-controller`, `-send`, `-newmessage`) in more depth. This page even links there for "the mutex rules" (32).
- Overlap: `recipes/pubsub.md` (~95% subset). `apps/chat.md` (~40%).
- Verdict: DROP. Point the catalog entry at `recipes/pubsub#a-shared-message-log`. Otherwise one of the two pages has to keep the other's prose in sync.

### realtime/presence.md  (words: 195, mirrored: no)
- Purpose: an online count with explicit Join and Leave.
- Introduces: a shared user map with per-connection identity (30).
- Re-explains: the verbatim "Why a named topic" detail (32-37).
- Overlap: multi-user-sync (~70%), pubsub pattern (~50%).
- Verdict: KEEP (absorb multi-user-sync, and state the shared-topic point once).

### realtime/reconnection.md  (words: 258, mirrored: no)
- Purpose: state that survives a drop or a reload.
- Introduces: C-persist `lvt:"persist"` (49), heartbeat and visibility retries (32).
- Re-explains: `lvt-form:preserve` (39). The session store (52-56, canonical `reference/session.md`).
- Assumes before introduced: this is the first real explanation of persist in the nav, yet progress-bar (Loading, earlier) and chat (Apps) lean on it.
- Side quests: "The client retries on its 20-second heartbeat" (32) is a client internal, but useful; keep it in a detail.
- Verdict: KEEP. It should own C-persist at the pattern level. Earlier pages should link to it.

### realtime/live-preview.md  (words: 197, mirrored: no)
- Purpose: preview on keystroke, save on submit.
- Introduces: why `Change` must not write the input's own value (cursor jump) (32-37), and `lvt-debounce` (35).
- Re-explains: the Change() wiring paragraph (20), duplicated from active-search:20.
- Overlap: active-search (~50%).
- Verdict: KEEP. Cut 20 to a link to active-search. Move it from Real-Time to Forms: nothing here is multi-user or pushed.

### realtime/server-push.md  (words: 194, mirrored: no)
- Purpose: a goroutine ticks the page.
- Introduces: when the goroutine stops: the error on a single instance, nil with a cross-instance broadcaster (32-37), which is unique and important.
- Re-explains: C-push TriggerAction (30, canonical `recipes/server-push.md`).
- Overlap: `recipes/server-push.md` (~60%; that page has no one-session demo and links here at 89). `loading/progress-bar.md` (~60%).
- Verdict: MERGE into `recipes/server-push.md`. Embed this demo under "Updating one session" and move 32-37 there. Then drop this page.

---

## Slice summary

### Top 5 most-repeated concepts and where each should live once
1. **C-pubsub (SelfTopic vs named topic, ACL, "publish skips the sender")**. Appears in apps/counter:27, apps/chat:33,49-57,145, apps/seat-picker:40,68,70-75, realtime/multi-user-sync:32-37, realtime/presence:32-37 (verbatim copy) and realtime/pubsub:27. Outside the slice: recipes/pubsub, recipes/counter, your-first-app. **Owner: `recipes/pubsub.md`**, whose "Which topic to use" detail already says it. Patterns should state the topic in one clause and link.
2. **C-push / TriggerAction goroutine, and Async vs TriggerAction**. Appears in lazy-loading:30, progress-bar:30, async-operations:34-41, feedback/flash-messages:35, realtime/server-push:30-37, and loading-states:38-45. The "which to use" advice exists three times (recipes/server-push:47-54, async-operations:36-41, loading-states:38-45). **Owner: `recipes/server-push.md`** (one decision table), with the lazy-loading demo embedded.
3. **C-controller vs C-state (shared data on the controller, per-session copy, mutex)**. Appears in apps/counter:29-34, apps/chat:40-47,132,149, large-table:32-37, delete-row:30, sortable:30, presence:30. **Owner: `reference/controller-pattern.md`**, and every app/pattern links instead of restating.
4. **C-button-name / value routing**. Appears in apps/counter:41, apps/chat:69, apps/avatar-upload:48, apps/seat-picker:55, apps/progressive-enhancement:22, click-to-edit:20, edit-row:20, click-to-load:20, confirm-dialog:37. Short each time, so the cost is low. **Owner: your-first-app (Step 3), with the detail in `reference/server-actions.md`**. Drop it from the apps pages.
5. **C-nojs / PRG / flash cookie and C-transport**. Appears in apps/progressive-enhancement:22-35, apps/ws-disabled:19-30, apps/counter:41, file-upload:20, lazy-loading:20, alongside recipes/progressive-enhancement. **Owner: `recipes/progressive-enhancement/index.md`**.
   (Runners-up: Change() auto-wiring in 5 pattern pages, owned by active-search plus controller-pattern:79; `data-key` keyed diff in 5 pages, owned by mental-model#patching-the-page.)

### Pages to drop or merge
- `apps/counter.md` → DROP. Three pages on one app; your-first-app and recipes/counter cover it.
- `apps/progressive-enhancement.md` → MERGE into `recipes/progressive-enhancement/index.md` (only "Turning it off" is new).
- `apps/ws-disabled.md` → MERGE into the transports page's "Over HTTP" section (the HEAD-probe detail).
- `apps/flash-messages.md` → MERGE into `ui-patterns/feedback/flash-messages.md` and `reference/error-handling.md` (no demo of its own).
- `ui-patterns/realtime/pubsub.md` → DROP. It is a 95% subset of `recipes/pubsub.md#a-shared-message-log` (same embed, same four regions).
- `ui-patterns/realtime/server-push.md` → MERGE into `recipes/server-push.md` (embed the demo, move the "When the goroutine stops" detail).
- `ui-patterns/realtime/multi-user-sync.md` → DROP or MERGE into presence (counter sync is covered three times already).
- `ui-patterns/lists/click-to-load.md` and `infinite-scroll.md` → MERGE into one pagination page.
- `ui-patterns/forms/reset-input.md` and `preserve-inputs.md` → MERGE into one form-reset page.
- `ui-patterns/search/url-filters.md` and `navigation/tabs.md` → MERGE (same Mount-reads-query idiom).
- Weaker merges, keep if one-demo-per-page is a rule: click-to-edit and edit-row; modal-dialog and confirm-dialog; animations and highlight.
- Removing the four apps from the Recipes nav section (tinkerdown.yaml:64-75) leaves Recipes holding formnovalidate, Counter (Deep Dive) and the Uploads reference, so that section needs its own rethink.

### Ordering problems (concept used before the nav introduces it)
- `lvt:"persist"` is used in loading/progress-bar:35 (Loading category) and apps/chat:145, but explained only in realtime/reconnection (the last category) and `reference/session.md` (Deploy).
- `Async` / `{{.lvt.Pending}}` are recommended in async-operations:34 and loading-states:43, but explained only in `reference/api#async` (Reference, after the patterns).
- `lvt-fx:animate` is used in lists/delete-row:20 before feedback/animations introduces it. `lvt-on:` is used in lists/sortable:20 before navigation/keyboard-shortcuts.
- `ctx.Action() == ""` is taught in url-filters:30, tabs:28 and lazy-loading:35, but `reference/controller-pattern.md:174` calls it "the older idiom". The patterns teach the deprecated path.
- The four `apps/*` pages in the Recipes nav section come *after* the Concepts pages that cover them (transports, pubsub), so they read as repeats, not introductions.
- `realtime/live-preview.md` sits under Real-Time but is a single-user Change() form pattern; it belongs next to active-search and inline-validation.
