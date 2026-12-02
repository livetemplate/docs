# Slice A-core: landing, changelog hub, Learn, top-level recipes, recipe deep dives

Every page in this slice has `source_repo: livetemplate/docs` or none, so none is mirrored. Word counts come from `wc -w` and include front matter and code.

### content/index.md  (words: 2106, mirrored: no)
- Purpose: landing page for app developers evaluating the library.
- Introduces: nothing in depth. It is a tour with one demo per concept.
- Re-explains: none. As the landing page it may preview everything: C-button-name (L147), C-nojs (L178-202), C-validation (L204-226), C-async (L228-273), C-pubsub/C-push (L275-316), C-diff pipe (L280-285).
- Assumes before introduced: OK for a landing page. The full guestbook (L85-131) shows WithTopicACL, SelfTopic, GroupID and ValidateForm before any of them is explained, which is acceptable as a "whole thing first" demo.
- Side quests / meta: L350 "This site is a LiveTemplate app too, including this page. See how it's built": a link to site meta, cut. L7-10 is an editor HTML comment and is invisible, so keep it.
- Overlap: getting-started/introduction (~40%: the same button→method framing; the React row at L332 is nearly verbatim in introduction L51). guides/standard-html-reactivity "Comparison" (~50% of the compare section).
- Verdict: KEEP. Cut L350's meta sentence, and pick one home for the comparison (this page), so standard-html-reactivity's comparison can go.

### content/changelog.md  (words: 201, mirrored: no)
- Purpose: hub that links the three changelogs, for app developers upgrading.
- Introduces: version pairing of client and server (L20-32).
- Re-explains: client version pinning, already in getting-started/install L23-30 ("Why the client URL names a version"). Install should own it.
- Assumes before introduced: none.
- Side quests / meta: L10-11 "Every page below mirrors that repository's CHANGELOG.md at release time. Nobody has to remember to copy it across": sync mechanics, cut. Once mirroring stops this is also false, unless cmd/sync keeps changelogs. L30-32 "client 0.20.0 accompanies livetemplate v0.20.0 … will jump its minor version to re-sync": release-numbering policy, move to contributing or cut.
- Overlap: install.md details block (~50% of this page's prose).
- Verdict: TRIM to the three links plus one line: "the server pins the client; see Install".

### content/getting-started/index.md  (words: 120, mirrored: no)
- Purpose: Learn section overview for new app developers.
- Introduces: none. Re-explains: none.
- Assumes before introduced: none.
- Side quests / meta: none.
- Overlap: introduction "Next steps" (L59-63) lists three of the same four pages (~60%).
- Verdict: KEEP. It is short, and the nav needs a section page.

### content/getting-started/introduction.md  (words: 363, mirrored: no)
- Purpose: what the library is and when to use it, for new app developers.
- Introduces: C-button-name (L10-23), plus the update-cycle diagram (C-diff, L25-38).
- Re-explains: C-diff/update cycle, owned by getting-started/mental-model L12-37 (the same 3-4 box flowchart). The "Why keep the state on the server" details (L48-53) repeats index.md L332 almost word for word.
- Assumes before introduced: the term `lvt-*` (L40) before progressive complexity, which is fine as a forward mention.
- Side quests / meta: none.
- Overlap: index.md (~40%), mental-model (~25%).
- Verdict: TRIM. Drop the mermaid (mental-model owns the cycle) and the React details (index owns the comparison).

### content/getting-started/install.md  (words: 318, mirrored: no)
- Purpose: add the module and the client tags, for app developers.
- Introduces: lvtClientScriptURL/StyleURL, version pinning, self-hosting the client.
- Re-explains: none. It is the canonical page for pinning; changelog.md duplicates it.
- Assumes before introduced: none.
- Side quests / meta: none. The CLI install (L32-40) is a mild detour, but it is labelled optional.
- Overlap: changelog.md L20-28; recipes/apps/counter appendix links here.
- Verdict: KEEP.

### content/getting-started/your-first-app.md  (words: 669, mirrored: no)
- Purpose: tutorial building a counter, for new app developers.
- Introduces: C-state, C-actions, C-button-name (L34, L76), C-nojs (step 5), C-pubsub with SelfTopic (step 6), C-lifecycle Mount (L113).
- Re-explains: C-session/AnonymousAuthenticator (L146-150), owned by recipes/counter/index.md "How session groups work" or reference/session. C-diff (L105), owned by mental-model.
- Assumes before introduced: "Tier 1 of progressive complexity" (L107) comes before the Concepts nav. Mount and Subscribe/Publish/SelfTopic (L113-143) come before Concepts→Pubsub; the page explains them briefly, which is acceptable, but step 6 pulls pubsub into Learn.
- Side quests / meta: none.
- Overlap: recipes/apps/counter.md (~60%: the same app, the same `counter.go` regions, and the same Mount/Publish explanation). recipes/counter/index.md (~35%: the same actions region with the same highlight lines 19,28,37 at L115 and L79).
- Verdict: KEEP. Make it the single counter walkthrough, and fold or drop recipes/apps/counter.md.

### content/getting-started/mental-model.md  (words: 860, mirrored: no)
- Purpose: how the pieces fit together, for app developers after the first app.
- Introduces: C-diff update cycle (L12-52), C-controller vs C-state (L69-71), C-transport table (L80-88), data-key and recursion depth (L90-101).
- Re-explains: C-button-name (L54-67, a repeat of introduction L10-23 with the same snippet). C-session (L73-78), owned by reference/session. C-lvt-attrs list (L103-118), owned by guides/progressive-complexity. C-pubsub (L120-122), owned by recipes/pubsub. C-async (L113-118), owned by reference/api#async.
- Assumes before introduced: `session.TriggerAction` (L48), `livetemplate.Async` / `.lvt.Pending` (L116), and `WithMaxTemplateDepth` / `LVT_MAX_TEMPLATE_DEPTH` (L99, C-config) all come before Concepts and Reference.
- Side quests / meta: the "Nested templates and the depth limit" details (L94-101) is reference trivia; move it to reference/template-support-matrix or limitations.
- Overlap: recipes/architecture-flow.md (~60%: the same click→render→diff→patch). introduction (~25%).
- Verdict: TRIM. Cut the click snippet (introduction has it), the depth-limit details and the lvt list (link instead). Absorb architecture-flow's DevTools tip.

### content/recipes/architecture-flow.md  (words: 450, mirrored: no; nav: Concepts → "The Update Flow")
- Purpose: one click traced end to end, for app developers.
- Introduces: nothing new beyond the 8-step flow and the "what a patch contains" details (L83-88).
- Re-explains: C-diff and C-button-name (L74 "The button's name picks the method, so there is no route table"), both owned by mental-model. C-transport (L63).
- Assumes before introduced: none.
- Side quests / meta: L47-52 "Presenting this page as slides … presentation-mode button": a site feature, cut.
- Overlap: mental-model (~60%), introduction mermaid (~30%).
- Verdict: MERGE into getting-started/mental-model. Keep the DevTools/WS frame tip (L81) and the patch-ops details (L86).

### content/recipes/custom-attributes.md  (words: 308, mirrored: no; nav: Apps)
- Purpose: a live demo of three app-written `lvt-x:*` attributes, for app developers.
- Introduces: nothing the guide lacks.
- Re-explains: the `lvt-x:rating` / `lvt-x:copy` / `lvt-x:hotkey` handlers, owned by guides/custom-attributes.md, which walks the same three attributes (copy L16, rating L46, hotkey L98).
- Assumes before introduced: none (Custom Attributes is in Concepts, earlier in the nav).
- Side quests / meta: L55-69 "Appendix / What the test checks / TestCustomAttributesE2E drives the page through a real Chrome…": contributor test notes, cut.
- Overlap: guides/custom-attributes.md (~60%).
- Verdict: MERGE into guides/custom-attributes.md. Put the embed (L14) at the top of the guide and drop the test appendix.

### content/recipes/formnovalidate.md  (words: 476, mirrored: no; nav: Recipes)
- Purpose: one button that skips validation, for app developers.
- Introduces: `formnovalidate` handling in ValidateForm (L45-63).
- Re-explains: C-nojs (L65-70, "Without JavaScript" embed), owned by recipes/progressive-enhancement. The C-button-name case-matching details (L72-77, kebab/camel/snake/Pascal), owned by reference/server-actions or controller-pattern "Naming Conventions".
- Assumes before introduced: `lvt-on:submit` routing (L61), and `WithWebSocketDisabled()` (L70) before the HTTP Only recipe (which sits two entries later in Recipes).
- Side quests / meta: L59 `FormSchema.NoValidateSubmitters`: implementation internals, cut or move to reference.
- Overlap: guides/progressive-complexity §4 "Validation from HTML Attributes" (~20%).
- Verdict: TRIM. Drop the no-JS second embed and the name-matching details, and keep the core recipe.

### content/recipes/how-this-site-works.md  (words: 397, mirrored: no; nav: Ecosystem)
- Purpose: site meta (tinkerdown dogfooding, the sync pipeline). Readers who build apps get nothing from it.
- Introduces: nothing about LiveTemplate.
- Re-explains: none.
- Assumes before introduced: n/a.
- Side quests / meta: the whole page. L12-37 is the build/release loop, L16 is "GitHub Action syncs docs from source repos" (soon false), and L63-74 is the "What lives in the docs repo" table (cmd/sync, sync.yml, source-of-truth).
- Overlap: live-releases.md (same lvt-source demo idea, ~40%).
- Verdict: DROP. At most, move the sync table to contributing/README. Mirroring is ending, so the table goes stale.

### content/recipes/index.md  (words: 177, mirrored: no)
- Purpose: Recipes hub, for app developers.
- Introduces/Re-explains: none.
- Assumes before introduced: none.
- Side quests / meta: L42 links "How this docs site works — build and release", cut. Under "How it works", L37-42 lists pubsub, server-push and architecture-flow, which the nav files under Concepts, and lists formnovalidate, a recipe, under "How it works". This hub disagrees with the nav.
- Overlap: recipes/apps/index.md (the Apps list, ~70%), guides/index.md (the "How it works" list).
- Verdict: TRIM. List only what the Recipes nav holds, link to the Apps hub instead of repeating it, and drop the meta link.

### content/recipes/live-releases.md  (words: 314, mirrored: no; nav: Ecosystem)
- Purpose: site meta, a demo of tinkerdown's `lvt-source` REST binding (a tinkerdown feature, not a LiveTemplate one).
- Introduces: tinkerdown `sources:` YAML (L39-80). Nothing about LiveTemplate.
- Re-explains: none.
- Assumes before introduced: n/a.
- Side quests / meta: the whole page. L14 "rate-limits unauthenticated requests to 60/hour…", L47-50 cache rationale, L59-80 tinkerdown source options.
- Overlap: how-this-site-works "Live pattern count" (~40%).
- Verdict: DROP. It documents tinkerdown, so it belongs in the tinkerdown docs.

### content/recipes/progressive-complexity-tree.md  (words: 420, mirrored: no; nav: Concepts)
- Purpose: decide between plain HTML and an `lvt-*` attribute, for app developers.
- Introduces: the decision tree (L12-41).
- Re-explains: C-lvt-attrs tiers (L8, L43-50), owned by guides/progressive-complexity (L13-14 define the tiers). C-button-name in a form (L52-60), owned by guides/progressive-complexity §2 / standard-html-reactivity; it is also the last paragraph of that guide's Tier 2 "Prefer Tier 1" note (L636).
- Assumes before introduced: `lvt-el:setAttr`, `lvt-fx:*`, `lvt-target` and `lvt-region` (L20-24) are named with no explanation; the nav reaches them only at Reference → Client Attributes.
- Side quests / meta: none.
- Overlap: guides/progressive-complexity (~30%), reference/progressive-complexity (~20%).
- Verdict: MERGE into guides/progressive-complexity as its opening diagram, and drop "Buttons inside a form" (§2 covers it).

### content/recipes/pubsub.md  (words: 1012, mirrored: no; nav: Concepts)
- Purpose: Subscribe/Publish across tabs and users, with a worked message log, for app developers.
- Introduces: C-pubsub in depth (topics, SelfTopic resolution L62, WithTopicACL L63, the pubsub vs push table L90-98), plus the mutex rules (L144-151).
- Re-explains: the C-session details on why embeds share a session (L83-88, which points at counter). C-persist (L119-126), owned by reference/session "State Persistence". C-scaling Redis (L160-167), owned by guides/scaling / reference/pubsub "Redis Channel Schema". C-controller vs C-state (L133).
- Assumes before introduced: `lvt:"persist"` (L119) is used before any page in the nav explains it (reference/session sits in Deploy). Redis and `WithPubSubBroadcaster` come before Deploy too.
- Side quests / meta: L165 "`livetemplate:topic_action:<topic>` … the library drops the duplicate delivery its two Redis subscriptions would cause": internals, move to reference/pubsub.
- Overlap: the "Two tabs, one counter" embed (L69-81) duplicates your-first-app step 6 and counter deep dive "Two counters, one session" (all three embed the same `/apps/counter/` pair). recipes/ui-patterns/realtime/pubsub.md has the same message-log embed (~25%). reference/pubsub (~20%).
- Verdict: KEEP as the canonical pubsub concept page. Cut the counter pair and the persist details, and move the Redis internals to reference.

### content/recipes/server-push.md  (words: 551, mirrored: no; nav: Concepts)
- Purpose: push from server-owned work (TriggerAction, handler.Publish), for app developers.
- Introduces: C-push (TriggerAction L29-45, handler.Publish to many L63-78), and when to use Async instead (L47-54).
- Re-explains: the pubsub vs push distinction (L56-61), already in pubsub.md L90-98, where it should stay. WithTopicACL (L80-85), owned by pubsub.md. C-async (L50), owned by reference/api#async.
- Assumes before introduced: `OnConnect` (L30, C-lifecycle) is covered by controller-pattern earlier in Concepts, so it is OK.
- Side quests / meta: none.
- Overlap: recipes/ui-patterns/realtime/server-push.md (~30%), pubsub.md table (~15%).
- Verdict: KEEP. Drop the "How TriggerAction differs from pubsub" and "Allowing a shared topic" details, and link to pubsub instead. Next steps (L87-93) links pubsub twice.

### content/recipes/counter/index.md  (words: 874, mirrored: no; nav: Recipes → "Counter (Deep Dive)")
- Purpose: session groups, Subscribe/Publish, and scaling limits on the counter, for app developers.
- Introduces: C-session via AnonymousAuthenticator lifecycle (L25-58, the best treatment in the slice), the publish delivery semantics (L119-125), and the scaling limits table (L98-106).
- Re-explains: C-pubsub Subscribe/Publish (L77-82, the same region as your-first-app step 6), owned by recipes/pubsub. C-scaling Redis (L104), owned by guides/scaling.
- Assumes before introduced: none. It follows Learn.
- Side quests / meta: L63 "An early version of this recipe did that, and the switch took one line" plus the before/after code (L65-73): repo history, cut. L132-134 "The docs site's `cmd/site` mounts this recipe, so handler.go exposes a Handler() … The embed.FS and temp-file code…": site internals, cut.
- Overlap: recipes/apps/counter.md (~50%: the same embed, the same state region and the same AnonymousAuthenticator line). your-first-app step 6 (~35%). pubsub "Two tabs" (~15%).
- Verdict: MERGE recipes/apps/counter.md into this page, or this page into reference/session "Session groups". Keep the group lifecycle and the scaling table, and cut the history and the cmd/site appendix.

### content/recipes/todos/index.md  (words: 811, mirrored: no; nav: Apps)
- Purpose: a multi-user app with BasicAuthenticator, sqlc, persist and components, for app developers.
- Introduces: per-user scoping with UserID in queries (L54-72), the C-persist reconnect rules (L74-94), and C-components modal/toast (L96-110).
- Re-explains: C-pubsub SelfTopic (L59), owned by recipes/pubsub. C-scaling (L118), owned by guides/scaling.
- Assumes before introduced: `WithComponentTemplates` and lvt/components (L30, L96) come before Ecosystem → CLI: Components. `lvt:"persist"` comes before reference/session.
- Side quests / meta: L18-23 "Why the demo opens in a new tab": demo-hosting explanation, acceptable but meta-ish. "One Fly machine" (L118) is a hosting detail of this site.
- Overlap: login and shared-notepad share the "Before production" table shape (Redis, auth and storage rows, ~30% each).
- Verdict: KEEP. Shorten "Before production" to the rows unique to it (storage, audit).

### content/recipes/login/index.md  (words: 887, mirrored: no; nav: Apps)
- Purpose: form login as an action with a cookie, redirect, OnConnect push and logout, for app developers.
- Introduces: ctx.SetCookie / DeleteCookie / Redirect (L66-72), `lvt-form:no-intercept` (L60), and relative redirects under StripPrefix (L74-83).
- Re-explains: C-validation NewFieldError / ErrorTag (L69), owned by index/validation docs (progressive-complexity §4). C-flash SetFlash (L72), owned by recipes/apps/flash-messages. C-push TriggerAction from OnConnect (L92-111), owned by server-push (which uses the same OnConnect+goroutine shape). C-persist (L53).
- Assumes before introduced: none serious; Apps comes after Concepts.
- Side quests / meta: L18-23 "Why the demo opens at its own URL": embed mechanics. The "Where the session handle goes" details (L104-111) is a detour; cut it.
- Overlap: server-push "Updating one session" (~30% of the push half). The page title says Login, but its middle half is server push.
- Verdict: TRIM. Drop the welcome-push section, or shrink it to a link to server-push; Login should own cookies and redirects.

### content/recipes/progressive-enhancement/index.md  (words: 786, mirrored: no; nav: Concepts → "Transports & Progressive Enhancement")
- Purpose: one app over WebSocket, HTTP and no JS, for app developers.
- Introduces: C-transport and C-nojs in depth (the mode table L33-39, the 303/PRG wire trace L79-93, action resolution L116-126, the limits L128-135).
- Re-explains: none in this slice. It is the canonical page. guides/progressive-complexity §12 (L567+) covers the same ground again, along with recipes/apps/progressive-enhancement.md and recipes/apps/ws-disabled.md.
- Assumes before introduced: C-flash cookie (L90), `Change()` (L131).
- Side quests / meta: L75 "`TestPE_TierB_WebSocketRejected` checks this in the e2e suite. A 101 from this mount means something is wrong.": test internals, cut.
- Overlap: recipes/apps/progressive-enhancement.md (~70%, the same app and the same add-form region). recipes/apps/ws-disabled.md (~80% of that page is the "Over HTTP" section here), guides/progressive-complexity §12 (~50%), mental-model transport table (~15%).
- Verdict: KEEP as canonical. MERGE recipes/apps/progressive-enhancement.md and ws-disabled.md into it (ws-disabled's HEAD-probe details is worth keeping), and cut guides §12 down to a link.

### content/recipes/shared-notepad/index.md  (words: 772, mirrored: no; nav: Apps)
- Purpose: per-user notes with BasicAuth and sync across tabs, for app developers.
- Introduces: `lvt-form:preserve` (L105-117), and the Refresh-name deploy caveat (L96-103).
- Re-explains: C-pubsub SelfTopic/Publish (L33-52, L84-89, a fourth Subscribe/Publish-to-SelfTopic walkthrough), owned by recipes/pubsub. C-session BasicAuthenticator → UserID (L61-66), owned by todos (which does the same with BasicAuthenticator). C-persist (L59). C-scaling (L125).
- Assumes before introduced: none serious.
- Side quests / meta: L26-31 "How older versions synced tabs / Before v0.10.0 … livetemplate#406": version archaeology, cut. L17-24 "Why the demo above skips the sign-in … NewDemoBasicAuth … e2e suite": demo/test mechanics, trim. "One Fly machine" (L125) is a hosting detail.
- Overlap: todos (~40%: BasicAuth per user, SelfTopic sync, the same Before-production rows), counter deep dive (~25%), ui-patterns/forms/preserve-inputs (~15%).
- Verdict: MERGE into todos, or DROP. Its only unique material, `lvt-form:preserve`, already has a UI-pattern page.

## Slice summary
- Top 5 most-repeated concepts, and where each should live once:
  1. C-pubsub (Subscribe + Publish on SelfTopic): explained in index, your-first-app step 6, mental-model, pubsub, counter deep dive, server-push, todos, login and shared-notepad (9 pages). The model should live in recipes/pubsub.md; your-first-app keeps one tutorial step; the others link.
  2. C-button-name (`name="increment"` → Increment): appears in index, introduction, your-first-app, mental-model, architecture-flow, decision tree, formnovalidate and progressive-enhancement, plus apps/counter (8+ pages). It should live in introduction (the first mention) and reference/server-actions (name-matching rules).
  3. C-session (AnonymousAuthenticator, cookie → group): appears in your-first-app, mental-model, pubsub, counter deep dive, todos, shared-notepad and login, plus apps/counter. It should live in counter deep dive's "How session groups work", moved into reference/session.
  4. C-diff / update cycle (click → render → diff → patch): appears in index, introduction, your-first-app, mental-model and architecture-flow. It should live in getting-started/mental-model only.
  5. C-nojs / C-transport: appears in index, your-first-app step 5, mental-model, formnovalidate, login, progressive-enhancement, apps/progressive-enhancement, apps/ws-disabled and guides §12. It should live in recipes/progressive-enhancement/index.md.
  - Runners-up: C-scaling (Redis rows in four "Before production" tables plus pubsub, belongs in guides/scaling). C-persist (pubsub, todos, login and notepad, belongs in reference/session). C-lvt-attrs "only when HTML can't" (index, intro, mental-model, install, tree, belongs in guides/progressive-complexity).
- Pages to drop or merge:
  - recipes/how-this-site-works.md: DROP. It is site meta and the sync story is ending.
  - recipes/live-releases.md: DROP. It documents tinkerdown.
  - recipes/architecture-flow.md: MERGE into getting-started/mental-model.md.
  - recipes/progressive-complexity-tree.md: MERGE into guides/progressive-complexity.md.
  - recipes/custom-attributes.md: MERGE (embed only) into guides/custom-attributes.md.
  - recipes/shared-notepad/index.md: MERGE into recipes/todos or DROP.
  - recipes/apps/counter.md (outside the slice): MERGE into your-first-app or counter deep dive.
  - recipes/apps/progressive-enhancement.md and recipes/apps/ws-disabled.md (outside the slice): MERGE into recipes/progressive-enhancement/index.md.
  - changelog.md: keep as a 3-link hub, and remove the sync and versioning prose.
- Ordering problems (a concept used before the nav introduces it):
  - your-first-app (Learn) uses Mount, Subscribe/Publish/SelfTopic and AnonymousAuthenticator before Concepts → Pubsub and before reference/session. It explains them inline, so this is a step 6 scope question.
  - mental-model (Learn) names `session.TriggerAction` (L48), `livetemplate.Async`/`.lvt.Pending` (L116) and `WithMaxTemplateDepth`/`LVT_MAX_TEMPLATE_DEPTH` (L99) before Concepts and Reference.
  - progressive-complexity-tree (Concepts, 3rd) names `lvt-el:setAttr`, `lvt-fx:*`, `lvt-target` and `lvt-region` with no explanation; Reference → Client Attributes is the first page to explain them.
  - pubsub.md (Concepts) uses `lvt:"persist"` and Redis/`WithPubSubBroadcaster` before reference/session and guides/scaling (Deploy).
  - formnovalidate (Recipes) uses `WithWebSocketDisabled()` and `lvt-on:submit` before HTTP Only, the recipe two entries later.
  - todos (Apps) uses `WithComponentTemplates` and lvt/components before Ecosystem → CLI: Components.
  - Nav and hub mismatch: recipes/index.md lists pubsub, server-push and architecture-flow under Recipes "How it works", but the nav puts them in Concepts. "Counter (Deep Dive)" and "Transports & Progressive Enhancement" are Concepts-style pages filed under Recipes and Concepts respectively, next to their thin twins in recipes/apps/.
