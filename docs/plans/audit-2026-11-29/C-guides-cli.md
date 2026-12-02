# Slice C: guides, cli, client, contributing

Line numbers are file line numbers (front matter included). Nav positions are from content/tinkerdown.yaml.

### content/guides/index.md  (words: 163, mirrored: no)
- Purpose: section landing for Concepts; app developer.
- Introduces: none. Re-explains: none.
- Assumes before introduced: none.
- Side quests / meta: none.
- Overlap: none. Gap: it lists 9 pages but leaves out Custom Attributes (guides/custom-attributes.md), although the nav (tinkerdown.yaml:42) puts it 4th in Concepts.
- Verdict: KEEP. Fix the list to match the nav, or move Custom Attributes out of Concepts (see Ordering).

### content/guides/standard-html-reactivity.md  (words: 1683, mirrored: yes)
- Purpose: positioning page: why plain HTML, how it compares with htmx, Livewire and LiveView. App developer and evaluator.
- Introduces: C-button-name (25-34), C-nojs/C-transport (36-44) in brief, and the framework comparison (104-142).
- Re-explains: C-validation 46-61 -> reference/error-handling. C-pubsub 65-100 (SelfTopic, Publish-after-With* rule, Redis broadcaster) -> recipes/pubsub + reference/pubsub. C-lvt-attrs tiers 163-180 -> guides/progressive-complexity (the next page restates it in its first 16 lines). C-transport 36-44 -> recipes/progressive-enhancement.
- Assumes before introduced: `ctx.Subscribe`/`Publish`/`Mount` (65-90) come before Pubsub, which is last in Concepts. `BindAndValidate`/`ValidateForm` (46-61) come before Error Handling.
- Side quests / meta:
  - 13 "Recent reinforcement: As of client v0.8.38…attribute reduction pass": version archaeology. Cut.
  - 146 "Tracked gaps as of v0.8.23": stale version stamp, since the page is synced at v0.27.1.
  - 152 "Streaming-range rendering (PRs #366/#368/#369/#370)": PR numbers. Cut.
  - 154 links a proposal doc.
  - 156 "Testing Helpers: Minimal" contradicts cli/testing.md, which documents a whole framework.
  - 210 links the archived livetemplate/examples repo. Cut.
- Voice/claim: 189 "Make the common case simple" and 193 "No framework vocabulary…for common interactions" contradict line 110 ("The boundary is what HTML can express, not how common the case is"). This is the hedge the owner has rejected.
- Overlap: content/index.md landing comparison rows (321-330) and getting-started/introduction.md:57, about 40% on the comparison. progressive-complexity guide, about 30%.
- Verdict: TRIM. Keep 25-44 and the comparison table (104-142), and fix the "common case" framing. Cut the fan-out section (point to Pubsub), the feature-gap table (move it to reference/limitations) and the tier recap.

### content/guides/progressive-complexity.md  (words: 3941, mirrored: yes)
- Purpose: tour of every Tier 1 HTML feature, then Tier 2 `lvt-*`. App developer.
- Introduces: C-lvt-attrs, the loading-state models §7 (7.1-7.3), `Change()` live updates §10, and the Tier 2 tour §13.
- Re-explains:
  - C-button-name §2 -> mental-model / reference/progressive-complexity "Form Routing".
  - C-validation and formnovalidate §4 (117-176) -> reference/error-handling + recipes/formnovalidate.
  - Dialogs §5 -> recipes/ui-patterns/navigation/modal-dialog.
  - C-navigation §6 -> reference/navigate, recipes/.../spa-navigation.
  - C-async §7.3 (301-441, about 140 lines) -> recipes/ui-patterns/loading/async-operations + reference/api#async.
  - C-push manual TriggerAction (393-441) -> recipes/server-push.
  - C-nojs/C-transport §12 (565-614: PRG, transport detection, CSRF) -> recipes/progressive-enhancement.
  - C-flash (575, the lvt-flash cookie) -> recipes/apps/flash-messages.
  - §13 Tier 2 (618-806) -> reference/client-attributes.
- Assumes before introduced: `OnConnect` (241, 315, 397-399), `lvt:"persist"` (389), `session.TriggerAction` + peer fan-out (386), CSRF (580). None of these is introduced in Learn or earlier in Concepts. Async, TriggerAction and Pending are covered in mental-model, so they are fine.
- Side quests / meta:
  - 297 "Since @livetemplate/client v0.18.1 the classes…are client-owned": version archaeology. Cut the version.
  - 395 "Before Async, server-owned loading required two methods": history framing. Reword as "use this when".
- Overlap: reference/progressive-complexity.md, about 65%. Its headings (Form Routing, Live Updates, Validation Inference, Dialog Routing, Navigation Interception, Loading States, Transport Compatibility, Tier 2) map almost 1:1 onto §1-13. recipes/progressive-complexity-tree.md, about 20%.
- Verdict: MERGE with reference/progressive-complexity into one page. Keep each section to one example plus a link, and move §7.3, §12 and §13 out to their owners. The page discloses every feature at once and in no order of need.

### content/guides/custom-attributes.md  (words: 954, mirrored: yes)
- Purpose: write your own `lvt-x:*` client handler (JS). Advanced app developer.
- Introduces: custom attribute handler API (lvtAttributes queue, onElementAdded, ctx.signal/send, low-level setup/claims, census, `WithActionAttributes`, testing a handler).
- Re-explains: none within the slice beyond the duplicates below.
- Assumes before introduced: `lvt-*` attribute model and Tier 2. Nav places this before Controller & State Pattern (tinkerdown.yaml:42 vs 44), so readers meet a JS extension API before the server model.
- Side quests / meta:
  - 142 "declare that attribute on the server (from v0.26.0)": version stamp. Cut the parenthetical.
  - 175 links the GitHub client README for semver rules, which are also on client/index.md:189-199 on this site. Link there.
- Overlap: client/index.md:139-199 "Attribute handlers", about 60% (same copy example, same ctx.signal explanation, census, stability). recipes/custom-attributes.md, about 25% (same three handlers: rating, copy, hotkey).
- Verdict: KEEP as the single owner of handler authoring. Move it to Reference or after Pubsub in nav, and drop the copy in client/index.

### content/guides/observability.md  (words: 1370, mirrored: yes)
- Purpose: logs (slog) and Prometheus metrics. Operator / app developer.
- Introduces: C-observability (MetricsHandler, metric names, log levels).
- Re-explains: none in depth. reference/configuration.md:233 "Observability" overlaps lightly.
- Assumes before introduced: none (Deploy & Operate).
- Side quests / meta:
  - 16 "via internal/observe package" and 18-40 ASCII architecture: internals. Cut.
  - 83 "Breaking change in v0.11.0" and 112-147 "Metric Migration (v0.10.x → v0.11.0)", including "From v0.11.0 through v0.15.0…always reported 0" (122): changelog material. Move to changelog/livetemplate.
  - 140-147 "Programmatic Go callers…unexported metric API": contributor-only. Cut.
  - 224-235 `metrics.EmitPeriodically`: an app can't call it, and the page's own note (201) says internal/observe can't be imported. Cut or fix.
  - 337-346 overhead numbers and 348-369 "Testing with Observability" (it tests slog itself, not LiveTemplate). Cut.
  - 403-408 "Future Enhancements" checklist: roadmap. Cut.
  - 410-414 links to ARCHITECTURE.md and internal/observe. Cut.
- Overlap: guides/scaling.md "Monitoring and Alerting" (1827-1869) and its alert examples, about 30%.
- Verdict: TRIM to about 40%. Keep: wire MetricsHandler, the metric list, slog setup, request-ID correlation.

### content/guides/scaling.md  (words: 6386, mirrored: yes)
- Purpose: deploy tiers, memory-to-Redis migration, capacity planning. DevOps/SRE (line 11).
- Introduces: C-scaling (tiers, Redis store + broadcaster, capacity math).
- Re-explains:
  - C-state/C-controller in Step 2 before/after code (245-292) -> reference/controller-pattern.
  - gob registration (245-292) -> reference/session.md:346-368.
  - Redis broadcaster -> reference/pubsub.md "Setup".
  - Connection limits -> reference/session.md:445 / reference/configuration.md:63.
  - Monitoring/alerts (1827-1869) -> guides/observability.
- Assumes before introduced: none (last in Deploy).
- Side quests / meta:
  - 13 "Last Updated: 2025-11-01": stale stamp. Cut.
  - 179, 1420, 1606, 1754-1764, 1798-1799, 1822 "M1/M2/M3 feature": internal milestone labels. Cut.
  - 1872 links ROADMAP.md: roadmap. Cut.
  - 402-1186 (about 780 lines): generic Kubernetes probe, DB pool, Prometheus DB-health and kubectl material, not LiveTemplate. Cut to a pointer to health.go endpoints.
  - 1750-1773 benchmark tables labelled by milestone, with no provenance.
  - 29-36 and 1-tier cost/user counts ("$5-20/month").
- Correctness (verify against reference/api.md): `livetemplate.Mount(rootStore, …)` (40, 79, 120, 174, Step 3), `WithFallbackToMemory`, `WithWebSocketCompression` and `rootStore` appear on no other page. Every other page uses `tmpl.Handle(...)`. The code is likely stale.
- Overlap: reference/session.md RedisSessionStore (306-385), about 15%. reference/pubsub, about 10%.
- Verdict: TRIM hard, to about 20% (tiers table, migration steps 1-4 with current API, capacity estimate, checklist). Longest page in the slice; it discloses everything at once.

### content/cli/index.md  (words: 2469, mirrored: yes)
- Purpose: `lvt` command reference (new, gen, auth, migration, kits). App developer.
- Introduces: C-cli (commands, kits, type inference, generated layout).
- Re-explains: C-testing 550-590 -> cli/testing.md. Auth flags/handlers 235-378 -> cli/auth-customization overlaps.
- Assumes before introduced: none (Ecosystem).
- Side quests / meta:
  - 11 and 239, 288 "Phoenix-inspired…like mix phx.gen.auth": other-project framing, used three times. Keep at most one.
  - 13-27 Table of Contents: site renders its own TOC. Cut.
  - 37-43 build from source: contributor material. Move to contributing/cli.
  - 831-833 absolute `livetemplate.fly.dev` links to its own site, plus a GitHub "Documentation" link. Make relative or cut.
- Internal conflicts:
  - Kit names: `multi/single/simple` (100-127, 461-465) vs `tailwind` (447-456).
  - The same new→gen→migration→run sequence appears four times: Quick Start 55-70, Standard Workflow 635-652, Best Practices 673-724, Examples 770-818.
  - The project tree appears twice (106-121, 598-620).
- Overlap: cli/ai-assistants.md, about 50%.
- Verdict: TRIM. Cut Best Practices, Development Workflow and two of three Examples. Reconcile kit names.

### content/cli/auth-customization.md  (words: 855, mirrored: yes)
- Purpose: restyle the `lvt gen auth` template (Bulma, Pico, plain). App developer.
- Introduces: kit override path for auth (28-44).
- Re-explains: kit customization -> cli/index.md "Kits System" 469-503.
- Assumes before introduced: none.
- Side quests / meta:
  - 283-285 "Need Help?" links the core GitHub repo. Cut.
- Correctness: every example template uses `lvt-click` / `lvt-change` (83-197), and Tip 278 says "Keep LiveTemplate attributes: lvt-change, lvt-click". This contradicts the Tier 1 model (button name, form auto-intercept). Neither attribute appears anywhere else outside the changelog; reference/client-attributes only lists `lvt-submit` as legacy. Three roughly 70-line full HTML templates (48-275) differ only in CSS classes.
- Overlap: cli/index.md auth and kits sections, about 30%.
- Verdict: MERGE into cli/index.md as a short "Restyle auth" subsection (Option 1/2, 22-44). DROP the three templates, which teach the wrong attributes.

### content/cli/ai-assistants.md  (words: 1046, mirrored: yes)
- Purpose: none for a human reader. It is the lvt repo's `.github/copilot-instructions.md`, a system prompt ("You are an AI assistant helping developers…", line 11; "Integration Tips…Always suggest appropriate commands", 226-245).
- Introduces: commands cli/index doesn't document: `gen resource`, `gen schema`, `seed`, `resource list/describe`, `parse`, `env generate`, `install-agent` (17-37).
- Re-explains: C-cli workflows, field types and file tree -> cli/index.md.
- Assumes before introduced: none.
- Side quests / meta:
  - 249 points to `docs/WORKFLOWS.md` (a repo-relative file).
  - 250 "LiveTemplate Docs" link goes to the lvt GitHub repo.
- Conflicts with cli/index:
  - Install path differs: 260 `github.com/livetemplate/lvt@latest` vs cli/index:34 `.../lvt/cmd/lvt@latest`.
  - Command name: `lvt gen resource posts` (119) vs `lvt gen posts` (cli/index:61).
- Overlap: cli/index.md, about 50%.
- Verdict: DROP. Add the missing commands and one `lvt install-agent` line to cli/index.

### content/cli/components.md  (words: 934, mirrored: yes)
- Purpose: the `lvt/components` Go UI library (use, style, eject). App developer.
- Introduces: C-components.
- Re-explains: none.
- Assumes before introduced: none.
- Side quests / meta:
  - 11 CI badge "Components Independence": repo meta. Cut.
  - 203-262 "Component Development" (scaffold, internal struct with base.Base): contributor material. Move to contributing/cli.
  - 264-285 "Independence Guarantee…What CI checks": repo internals. Keep the last two lines (standalone import), cut the CI list.
  - 287-297 Contributing/License. Cut.
- Claim: 20 "lvt-* Attributes - Uses existing generic attributes, no client library changes needed" frames `lvt-*` as the default. It contradicts the HTML-first boundary, and standard-html-reactivity's gap table says "Stateful Components: Stateless templates only".
- Overlap: none significant.
- Verdict: TRIM (cut 203-297 except the import note).

### content/cli/testing.md  (words: 1016, mirrored: yes)
- Purpose: `lvttest` e2e helpers (Setup, Assert, CRUD tester). App developer.
- Introduces: C-testing.
- Re-explains: generated tests 265-295 -> also cli/index.md 550-590 and 354-378.
- Assumes before introduced: none.
- Side quests / meta:
  - 171-185 "Testing an unreleased client build" (`LVT_LOCAL_CLIENT_JS`): contributor-only. Move to contributing/client.
  - 201-206 "See `examples/testing/`": repo path with no link, probably in the archived repo.
  - 208-263 "Code Reduction" before/after: marketing, and 11 already claims "85-90%". Cut.
  - 393-403 License/Contributing. Cut.
- Correctness (verify): import path `github.com/livetemplate/livetemplate/cmd/lvt/testing` (16, 26) predates the lvt repo split. The source is lvt `testing/README.md`, so it is likely `github.com/livetemplate/lvt/testing`.
- Overlap: cli/index.md Testing, about 25%.
- Verdict: TRIM. Keep it as the testing owner, and replace cli/index 550-590 with a link.

### content/client/index.md  (words: 1332, mirrored: yes)
- Purpose: npm README for @livetemplate/client: install, options, events, attribute handlers. It has two readers: app developers (139-210) and contributors (220-303).
- Introduces: client options/events (84-137), drag-and-drop (201-209).
- Re-explains:
  - Custom attribute handlers 139-199 -> guides/custom-attributes (third copy, with recipes/custom-attributes).
  - C-diff 211-218 -> recipes/architecture-flow.
- Assumes before introduced: none.
- Side quests / meta:
  - 13 "Framework documentation: https://livetemplate.fly.dev…The /client section of the docs site covers this package": self-referential site meta. Cut.
  - 218 "~75% reduction": unsourced.
  - 220-288 "Development" (clone, project structure, npm scripts): contributor-only. It duplicates contributing/client.md:13-73. Cut.
  - 290-294 links the archived examples repo.
  - 296-303 "Version Synchronization" says client major.minor must match core. The site itself pins core v0.27.1 vs client v0.26.0 (source_ref), so the claim contradicts the site's own versions. Move to contributing.
  - 305-317 Contributing/License/Support. 317 "Documentation" links the core GitHub repo.
- Correctness (verify): Quick Start 45-82 has apps construct `LiveTemplateClient` with `wsUrl/httpUrl`, while every other page loads `{{lvtClientScriptURL}}` with auto-wiring. The options block (84-98) may be stale.
- Verdict: TRIM to an app-developer page: install, the auto-wired script, events, drag-and-drop, a link to the handler guide. Cut 220-317.

### content/contributing/livetemplate.md  (words: 2042, mirrored: yes)
- Purpose: contributor guide for the Go core. Contributor.
- Introduces: none of the app concepts. Repo internals (directory map 192-230, pre-commit, golden files).
- Re-explains: none.
- Assumes before introduced: n/a.
- Side quests / meta:
  - 20, 140, 231-234, 526, 540 send contributors to the archived `livetemplate/examples` (`git clone …examples.git`). This contradicts contributing/examples.md:33 on the same site.
  - 26-37 Table of Contents. Cut.
  - 231 "are now in separate repositories": history. Cut.
  - 534 "`CLAUDE.md` - Development guidelines": agent file pointed at humans.
  - 561 "Check if there's a Discord/Slack (if available)": placeholder. Cut.
- Overlap: contributing/cli.md 58-100 and contributing/client.md share the same workspace/setup, workflow and commit sections, about 30% each.
- Verdict: TRIM. Fix the examples references. Since the three contributing pages are now editable here, consider collapsing them (see the next block).

### content/contributing/client.md  (words: 1039, mirrored: yes)
- Purpose: contributor guide for the TS client. Contributor.
- Introduces: none (setup, style, adding features, release).
- Re-explains: setup/test/build 13-73 duplicates client/index.md:220-288.
- Side quests / meta:
  - 224-236 Versioning restates client/index 296-303.
  - 237-280 "Release Process" + "Watching a release" (npm OIDC, provenance badge, propagation lag, "Never use npm unpublish"): maintainer-only runbook. Move to the client repo's RELEASING.md.
  - "Code of Conduct" 4 generic bullets. Cut.
- Overlap: contributing/cli.md, about 60%. Same skeleton: Setup → Workflow 1-5 → Code Style → Testing → Adding Features → Versioning → Release → Docs → Help → License.
- Verdict: MERGE with contributing/cli.md and contributing/livetemplate.md into one "Contributing" page, with a per-repo setup tab or table. Drop the release sections.

### content/contributing/cli.md  (words: 861, mirrored: yes)
- Purpose: contributor guide for lvt. Contributor.
- Introduces: none (local core via go.work, generators, kits).
- Re-explains: workspace setup 58-100 -> contributing/livetemplate 117-190.
- Side quests / meta:
  - 248-273 Versioning/Release Process ("maintainers only", GoReleaser): maintainer runbook. Cut.
  - 274-280 "Core Library Coordination: Protocol changes: Update client code" belongs to the client, not the CLI.
  - 95-99 directory tree includes `examples/` (archived).
- Overlap: contributing/client.md, about 60%.
- Verdict: MERGE (see contributing/client.md). Move cli/index:37-43 (build from source) and cli/components:203-262 here.

### content/contributing/examples.md  (words: 231, mirrored: no)
- Purpose: points contributors to the docs repo's CONTRIBUTING.md for adding an example. Contributor.
- Introduces: none. Re-explains: none.
- Side quests / meta:
  - 29-35 "Appendix: Why examples moved here…The chat recipe documented a `Change(ctx *ActionContext)` API that never existed…Title Case headings, emoji": repo history and a post-mortem. Cut.
- Overlap: none. Its "Next steps" (23-27) duplicate the nav.
- Verdict: MERGE into the single contributing page as a section, or KEEP at lines 7-21 only.

## Slice summary

- **Top 5 most-repeated concepts in this slice and their single owner:**
  1. C-lvt-attrs / tiers: restated in standard-html 163-180, progressive-complexity 11-16 and §13, components:20, auth-customization (the legacy `lvt-click`), and reference/progressive-complexity.
     - Owner: one merged progressive-complexity page for the narrative, reference/client-attributes for the list.
  2. C-transport / C-nojs (PRG, three transports): standard-html 36-44, progressive-complexity 39 and §12 565-614, client/index 211-218.
     - Owner: recipes/progressive-enhancement.
  3. Custom attribute handlers: guides/custom-attributes, client/index 139-199, recipes/custom-attributes.
     - Owner: guides/custom-attributes (the recipe keeps only the demo).
  4. C-pubsub / C-scaling (SelfTopic, Publish, Redis broadcaster): standard-html 65-128, progressive-complexity 386 and 590, scaling tiers 3-4.
     - Owners: recipes/pubsub for the model, reference/pubsub for ops, scaling for deployment only.
  5. C-cli workflow and C-testing: the new→gen→migrate→run sequence appears 4 times in cli/index and twice more in ai-assistants. Generated tests are explained in cli/index 354-378 and 550-590 and in cli/testing 265-295.
     - Owners: cli/index Quick Start for the workflow, cli/testing for tests.
  - Also repeated: C-validation (standard-html 46-61, progressive-complexity §4) -> reference/error-handling. C-async (progressive-complexity §7.3) -> recipes/ui-patterns/loading/async-operations.
- **Pages to drop or merge:**
  - cli/ai-assistants.md: DROP. It is a Copilot system prompt. Fold the missing commands and `lvt install-agent` into cli/index.
  - cli/auth-customization.md: MERGE about 20 lines into cli/index. Drop the templates that teach `lvt-click`/`lvt-change`.
  - guides/progressive-complexity.md + reference/progressive-complexity.md: MERGE (about 65% overlap).
  - contributing/client.md + contributing/cli.md + contributing/livetemplate.md (+ examples.md): MERGE into one contributing page. Drop the release and maintainer runbooks.
  - client/index.md: TRIM. Drop its Development, Version Sync and handler sections, about 45% of the page.
  - guides/scaling.md: TRIM about 80%. Cut lines 402-1186 (generic k8s) and the M1-M3 roadmap labels, and verify the `livetemplate.Mount` API.
  - guides/observability.md: TRIM. Move the v0.11 metric migration to the changelog.
- **Ordering problems:**
  - standard-html-reactivity (Concepts #2) uses `Mount`/`Subscribe`/`Publish`/`WithPubSubBroadcaster` (65-128) before Pubsub (Concepts, last), and `BindAndValidate`/`ValidateForm` (46-61) before Error Handling.
  - progressive-complexity (Concepts #3) uses `OnConnect`, `lvt:"persist"`, `session.TriggerAction` peer fan-out and CSRF (241-441, 580) before the nav introduces them. Async, TriggerAction and Pending are covered in getting-started/mental-model.
  - custom-attributes (Concepts #5, a JS extension API) sits before Controller & State Pattern (#6). It belongs after the server model, or in Reference.
  - guides/index.md omits Custom Attributes, so the landing page and the nav disagree.
- **Correctness flags to verify:**
  - scaling `livetemplate.Mount`, `WithFallbackToMemory`, `WithWebSocketCompression`.
  - cli/testing import path.
  - client/index manual `LiveTemplateClient` Quick Start.
  - cli/index kit names (`tailwind` vs `multi`).
  - The install path differs between cli/index:34 and ai-assistants:260.
