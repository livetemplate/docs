# D: content/reference/*.md audit (15 pages, ~37k words)

Nav positions matter here. Three of these pages do not sit in the Reference section:
- controller-pattern and error-handling are Concepts #6 and #7
- uploads is under Recipes
- configuration, authentication, session and pubsub are under Deploy & Operate

The remaining seven are under Reference: index, api, client-attributes, server-actions, navigate, template-support-matrix, progressive-complexity and limitations. All pages except index.md are mirrored from livetemplate/livetemplate at v0.27.1. Every mirrored page carries `blob/v0.27.1/...` links into upstream design, proposal and roadmap docs, and those links will rot once mirroring stops.

### content/reference/index.md  (words: 112, mirrored: no)
- Purpose: section hub (app developer).
- Introduces: none. Re-explains: none. Assumes: none.
- Side quests / meta: none.
- Problems:
  - Line 14 describes Server Actions as "how you declare actions and how the server dispatches them". That page is about server push (TriggerAction).
  - Line 18 labels configuration as "Deploy & Operate".
  - Progressive Complexity (Reference) is not listed.
- Overlap: none.
- Verdict: KEEP. Rewrite after the merges below.

### content/reference/api.md  (words: 3964, mirrored: yes)
- Purpose: Go API signature lookup (app developer).
- Introduces:
  - C-async: Async at 378–458, the only full treatment on the site
  - Context method tables at 249–340
  - Validate() at 120–180
  - LiveHandler/stdlib/Hijacker at 462–528
  - C-observability: health checks at 715–733
- Re-explains:
  - Quick Start counter at 13–49: getting-started/your-first-app
  - C-state, C-controller, C-actions and C-lifecycle at 184–245: controller-pattern
  - C-push: Session scope at 344–372, owned by server-actions
  - C-session: Authenticator and stores at 532–609, owned by authentication and session
  - C-config: env table at 613–661, owned by configuration
  - C-uploads at 665–711, owned by uploads
  - C-errors: error types at 743–779, owned by error-handling
  - C-flash: 318–328, owned by error-handling
- Assumes: none (it is a lookup page).
- Side quests / meta:
  - 128 "Why this exists: Execute and…" is design rationale
  - 141 "a future sample-data mode" and 162 "anticipates the multi-error reporting…" are roadmap
  - 328 "v0.8 → v0.9 migration guidance" is version archaeology
  - Cut all of them.
- Bug: the checkbox paragraph at 284–295 splits the Data Extraction table. The `Get`/`Bind`/`BindAndValidate` rows at 296–298 render orphaned below a code block.
- Overlap:
  - About 45% of the page duplicates the pages it links to.
  - Conflicts:
    - The env table at 623–633 lacks LVT_LOG_LEVEL, LVT_SHUTDOWN_TIMEOUT, LVT_METRICS_ENABLED and LVT_MAX_TEMPLATE_DEPTH, which configuration lists.
    - 309 says Redirect takes "relative paths only", but authentication 204–243 also allows `""`, `./x` and `../x`.
    - The UploadConfig at 670 has no `Mode`/`Dir`.
- Verdict: TRIM. Keep it as the owner of signatures for Context, Async, Validate, LiveHandler and the option list. Replace the duplicated sections with one-line links.

### content/reference/client-attributes.md  (words: 5825, mirrored: yes)
- Purpose: complete `lvt-*` lookup (app developer).
- Introduces:
  - C-lvt-attrs: events, reactive `lvt-el`, `lvt-fx`, modifiers, preservation, census
  - Form lifecycle events at 258–321
  - Modals at 787–810
- Re-explains:
  - C-button-name and C-nojs routing at 36–143: guides/standard-html-reactivity and guides/progressive-complexity §1–2
  - C-validation and error display at 526–579: error-handling
  - C-uploads at 930–959: uploads
  - C-transport table at 137–143: recipes/progressive-enhancement
- Assumes: none (it is a lookup page).
- Side quests / meta:
  - Table of contents at 17–32
  - 110–115 "lvt-submit … legacy": cut the legacy row or reduce it to a one-line deprecation
  - 897 "Requires @livetemplate/client v0.18.1": cut
  - 1092 Phoenix LiveView comparison: cut
  - 1209 "Why the server rather than a DOM scan": design rationale, cut
  - 651 and 816–926 morphdom internals: trim
  - 1256–1257 Architecture design-doc link and Contributing link: cut
- Internal duplication:
  - `lvt-scroll-sentinel` is described three times (732, 1078, 1102).
  - `lvt-upload` is described twice (949, 1081).
  - Best Practices at 1120–1186 repeats earlier examples verbatim: loading states, debounce, throttle, errors, reset.
  - Data Passing appears twice (87–103 and 206–254).
- Overlap:
  - About 20% overlaps reference/progressive-complexity, which is a subset of this page.
  - Conflict: 967 says "By default, forms reset after successful submission", yet 379–418 teaches `lvt-el:reset:on:success` to get a reset. Check which is true.
- Verdict: TRIM. Cut about 25%: the duplicate tables, Best Practices, the Validation section (point to error-handling instead), and the rationale.

### content/reference/server-actions.md  (words: 3275, mirrored: yes)
- Purpose: server-initiated updates (C-push) for the app developer.
- Introduces:
  - C-push: TriggerAction scope, thread safety, reconnect contract at 498–675
  - Out-of-band `handler.Publish` fan-out at 335–411
- Re-explains:
  - C-async export at 248–296: api#async
  - C-pubsub SelfTopic flow at 475–496: recipes/pubsub and controller-pattern
  - IsReconnect semantics at 650–663: controller-pattern
  - Timer example duplicated at 56–101 and 103–160, with a third copy at 164–195
  - recipes/server-push covers the same two cases in 551 words
- Assumes: `lvt:"persist"` (owned by session, in the later Deploy section) and groupID/Authenticator (owned by authentication, also in Deploy).
- Side quests / meta:
  - 298 "legacy sync.Map pattern": cut
  - 507 "deliberate design — see the … proposal": cut
  - 588 "Implementation Notes in patterns.md": a link into the proposals folder, cut
  - 549 "see handleWebSocket in mount.go": source pointer, cut
  - 668–675 "Open a new issue referencing #342": contributor material, cut
- Correctness:
  - 61–80, 168–186 and 426–452 store one `session` on the singleton controller.
  - 571–577 then says this slot "is overwritten by the next user's OnConnect".
  - The page's main examples are the anti-pattern it warns about.
- Overlap:
  - About 50% overlaps recipes/server-push plus recipes/pubsub.
  - Conflicts:
    - 298–308 calls the registry legacy, but controller-pattern 417–453 presents the same registry as a "Common Pattern".
    - 659–663 says pairing IsReconnect with IsNewConnect does not separate first-WS from blip; controller-pattern 199 says it does.
- Verdict: TRIM. Keep the Session interface, scope, thread safety and the reconnect contract. Cut the triplicated timers and the legacy registry, and fix the singleton examples.

### content/reference/navigate.md  (words: 1342, mirrored: yes)
- Purpose: `__navigate__` invariants. About half is for app developers and half for contributors.
- Introduces: C-navigation (same-path query re-Mount, IsInitialMount inside navigate).
- Re-explains:
  - C-flash lifecycle at 94–103: error-handling#flash-message-lifecycle
  - C-diff at 107–111: recipes/architecture-flow
- Assumes: none (it is a lookup page).
- Side quests / meta:
  - 13 "This page is the invariant catalogue (issue #349)"
  - 26 "lives at livetemplate/action.go — grep…", 32 "client/dom/link-interceptor.ts" and 51 "Grep mount.go for…" are source pointers
  - 96 "PR #344 paired…" and 103 "semantics from older versions are gone" are version archaeology
  - 101 "proposed in issue #345 but has not landed"
  - 115–124 "Verification": test names and CLAUDE.md test strategy, contributor material
  - 128–145 `__ping__` heartbeat is not about navigation; move it to client/transport
  - 154–155 PR and issue links
  - Cut all of these, except moving `__ping__`.
- Overlap:
  - About 15% overlaps guides/standard-html-reactivity (navigation) and guides/progressive-complexity §6.
  - Conflict: 24 says `ClearAllFlash()` removes flash, but 101 says the API has not landed.
- Verdict: TRIM to about 40%. The app-developer content (47–90) could MERGE into controller-pattern's Mount section as "Mount re-runs on navigate".

### content/reference/template-support-matrix.md  (words: 2828, mirrored: yes)
- Purpose: which Go template constructs work (app developer). About 40% of the page is contributor and QA material.
- Introduces: C-template support, composition and recursion depth (189–206).
- Re-explains:
  - C-config LVT_MAX_TEMPLATE_DEPTH at 191–199: configuration 184–194
  - The arg-method rule at 215: controller-pattern 237–276
- Assumes: none (it is a lookup page).
- Side quests / meta:
  - 13–17 "6 phases of fuzz testing… Last Updated 2026-03-07"
  - The Phase column in every table at 33–174
  - 42–65 StripHTMLComments/parseInternal internals, including "both pre-existing, unchanged by the stripping"
  - 182 and 262 `internal/parse/*.go` paths
  - 184 "Supported since v0.19.0"
  - 228–242 Testing Coverage by Phase
  - 246–267 Validation Levels (fuzz)
  - 283 "Works perfectly after Phase 1 fix"
  - 331–349 References/Maintenance
  - 353–360 Summary
  - Cut all of these.
- Suspect content:
  - 126 `{{$$. Root}}` and 325 `{{$$$.Field}}` are not valid Go template syntax.
  - 217–224 Performance table claims "✅ Good" with no data.
- Overlap:
  - About 30% overlaps limitations' Template Features table.
  - Conflict: 102–103 marks break/continue "✅ Phase 2, Go 1.18+", but limitations 26 says "Planned — parser doesn't yet handle BreakNode/ContinueNode (Go 1.23+)". Go added these in 1.18.
- Verdict: TRIM by about 45%. Drop the Phase column and the fuzz material, and absorb limitations' Template Features table so one page owns template support.

### content/reference/progressive-complexity.md  (words: 1125, mirrored: yes)
- Purpose: a table restatement of the progressive-complexity guide (app developer).
- Introduces: only the Validation Inference table at 47–62 (HTML attribute → ValidateForm rule) and the chat-with-infinite-scroll composition at 131–170.
- Re-explains:
  - C-button-name routing at 15–35: client-attributes and guides/standard-html-reactivity
  - Change() at 37–45: controller-pattern 79–87
  - Dialogs at 64–72: client-attributes 787–806
  - C-navigation at 74–83: navigate
  - Loading at 85–93: guides/progressive-complexity §7
  - C-transport at 95–106: recipes/progressive-enhancement
  - C-lvt-attrs prefixes at 110–129: client-attributes
- Assumes: none.
- Side quests / meta: none. The CSRF note at 108 is a security fact that should live with C-security (configuration or authentication).
- Overlap:
  - About 85% overlaps guides/progressive-complexity plus client-attributes.
  - The nav label "Progressive Complexity (Reference)" sits beside a guide of the same name.
- Verdict: DROP.
  - Move Validation Inference to error-handling.
  - Move the chat recipe to ui-patterns (infinite scroll).
  - Move the transport table to recipes/progressive-enhancement.
  - Retarget the links at limitations 47 and guides/progressive-complexity 604.

### content/reference/limitations.md  (words: 920, mirrored: yes)
- Purpose: known constraints (app developer).
- Introduces: the ValidateForm one-schema-per-template limit (92), the per-group mutex in HTTP mode (68), and performance costs.
- Re-explains:
  - The template fallback table at 17–30: template-support-matrix
  - JS-only features at 34–47: recipes/progressive-enhancement "What each mode can't do" and progressive-complexity transport
  - The HTTP/WS split at 74–84: recipes/progressive-enhancement
  - State purity at 51–59: session 116–193
- Assumes: none.
- Side quests / meta:
  - 11 and 111 Roadmap links
  - 13 "All limitations verified against the current codebase"
  - 30, 105, 114 and 115 links into upstream roadmap and performance docs
  - 101 "Investigated — sync.Pool yielded only 2.7%… not worth the complexity" is optimisation history
  - 101–103 allocation percentages
  - Cut all of these.
- Overlap:
  - About 50% overlaps the matrix, session and recipes/progressive-enhancement.
  - Conflict: break/continue (see the matrix entry above). Session 558–564 has its own Limitations list that duplicates 51–57.
- Verdict: TRIM. Hand the template rows to the matrix and keep a single short list. Absorb session 558–564.

### content/reference/configuration.md  (words: 1399, mirrored: yes)
- Purpose: env vars and options (operator/app developer).
- Introduces: C-config (every LVT_* variable, LoadEnvConfig/Validate, precedence at 364).
- Re-explains:
  - Option table at 351–362: api 635–661
  - WS buffer advice at 113–129: session 461–495, the same recommendation table
  - Origins/dev-mode security at 89–147, which overlaps C-security
- Assumes: none.
- Side quests / meta:
  - H1 says "Configuration Guide" on a reference page
  - 289–336 Docker Compose and Kubernetes ConfigMap examples: generic ops boilerplate, move to guides/scaling or cut
  - 390–398 Best Practices restates the defaults
  - 428 ROADMAP link and 429–430 link text "OBSERVABILITY.md"/"SCALING.md" (upstream filenames)
  - Cut the links and the Best Practices list.
- Overlap:
  - About 25% overlaps api and session.
  - Conflict: api's env table is missing four variables.
- Verdict: KEEP as the single owner of env vars and options. TRIM the k8s/compose examples and Best Practices. api and session should link here.

### content/reference/authentication.md  (words: 1899, mirrored: yes)
- Purpose: Authenticator, session groups, cookies and redirects (app developer).
- Introduces: C-session groupID and Authenticator, C-security (redirect guard, cookie flags), custom authenticators (JWT, tenant).
- Re-explains:
  - The groupID isolation diagram at 13–27: session 195–242
  - Context HTTP methods at 149–258: api 300–309
  - Error types at 245–258: api 743–752
- Assumes: none.
- Side quests / meta:
  - 209–227 "Redirecting to your own mount (recipes behind http.StripPrefix)… /apps/login/": this docs site's mounting leaking into a library page; cut or generalise it
  - 375–402 Authentication Flow: internal sequence, trim
  - 166–180 and 406–420 repeat the same Secure-cookie block twice
- Overlap:
  - About 25% overlaps session and api.
  - Conflict: 204–243 allows relative references, but 448–453 says Redirect allows "only relative paths starting with /" (api 309 agrees with 448).
- Verdict: KEEP as the owner of C-session groups and C-security. TRIM the duplicated cookie block and fix the redirect contradiction.

### content/reference/session.md  (words: 3555, mirrored: yes)
- Purpose: persistence, state safety, stores and connection tuning. Mixes app developer, operator and contributor material.
- Introduces:
  - C-persist (`lvt:"persist"`, persistence matrix, path-navigation reset at 24–84)
  - State purity layers at 120–193
  - Store options
- Re-explains:
  - Peer refresh with SelfTopic at 86–114: recipes/pubsub and controller-pattern 457–504
  - Isolation via groupID at 195–242: authentication
  - SessionStore interface at 244–276: api 559–609
  - Buffer and connection limits at 445–495: configuration
  - Limitations at 558–564: limitations
- Assumes: none.
- Side quests / meta:
  - 28 "equivalent to the old WithEphemeralState() behavior" and 75 "matches the pre-lvt:persist behavior": version archaeology
  - 136 `validatePureState[T]()`, 214 `Template.Clone()` and 231 `httpTemplateCacheEntry`: internal symbols
  - 388–443 Connection/ConnectionRegistry structs (not app API)
  - 407–421 writePump diagram
  - 544–556 "165M (lock-free)" benchmark
  - The memory calculation is repeated at 488–493 and 552–556
  - Cut all of these.
- Overlap:
  - About 40% overlaps api, configuration, authentication and recipes/pubsub.
  - The persistence sections never appear in Concepts, although controller-pattern and server-actions rely on them.
- Verdict: TRIM by about 40%. Keep it as the owner of C-persist and state purity. Consider moving the persistence material (24–84) earlier in the nav, because C-persist is used by Concepts pages.

### content/reference/pubsub.md  (words: 2165, mirrored: yes)
- Purpose:
  - Cross-instance Redis transport (operator and contributor).
  - Also the topic API (app developer).
- Introduces:
  - C-scaling: Broadcaster, DynamicSubscriber, channel schema
  - C-pubsub: topic grammar and wildcards at 180–187, the `lvt:error` envelope at 197–230
- Re-explains:
  - The Subscribe/Publish primer at 176–178: controller-pattern 457–533 and recipes/pubsub
  - Data isolation at 157–174: session 195–242
  - TriggerAction cross-instance at 46–56: server-actions 677–679
- Assumes: none in nav terms. Placing it under Deploy hides the app-developer topic API.
- Side quests / meta:
  - 90–100 type-assertion code: internal, cut
  - 139–155 dedup, replay and "No Unsubscribe … optimized with reference counting in the future"
  - 189–195 "seq == 0 ⇒ pre-upgrade sender… pre-Phase-2 code": rolling-upgrade archaeology
  - 205 "@livetemplate/client v0.9.0+ … handleWebSocketPayload" and 226 "form-lifecycle-manager.ts": internals
  - 230 "pre-existing Phase-1 behavior"
  - 236 "see the proposal §Design constraints"
  - 242–246 "pre-v0.10.0 peer-fan-out API it replaced", "template.go"
  - 163 and 268 links to upstream design docs
- Overlap:
  - About 35% overlaps recipes/pubsub, controller-pattern and session.
  - The title "PubSub Reference" collides with recipes/pubsub ("Pubsub") and the nav label "Pub/Sub".
- Verdict: MERGE, split two ways.
  - The topic API (176–236, without its internals) goes to a reference section that recipes/pubsub links to, or into api.md.
  - The Broadcaster, channel and troubleshooting material goes into guides/scaling.
  - Cut the rest.

### content/reference/controller-pattern.md  (words: 3233, mirrored: yes; nav: Concepts #6)
- Purpose: the controller/state model and lifecycle (app developer).
- Introduces:
  - C-controller and C-state at 11–34
  - C-actions naming at 101–123
  - C-lifecycle Mount, OnConnect and OnDisconnect, with connect-kind helpers, at 125–214
  - State methods in templates at 216–276
  - `ctx` as context.Context at 282–308
  - Static assets at 559–576
- Re-explains:
  - C-state, C-controller and C-actions are already taught in getting-started/mental-model and your-first-app.
  - C-button-name table at 89–99: guides/standard-html-reactivity
  - Change() at 79–87: guides/progressive-complexity §10
  - CRUD example at 341–415: recipes/todos
  - Testing at 582–591: session 175–185
- Assumes before introduced, by nav (it sits before Transports #8, Pubsub #10 and Server push #11):
  - Tier-2 `lvt-form:action`/`lvt-on:click` at 98–99
  - TriggerAction and Async at 417–455
  - Subscribe, Publish, SelfTopic, WithTopicACL and `lvt:error` at 457–533
  - IsReconnect plus persisted state at 199
- Side quests / meta:
  - 55 "Cached method lookups (O(1) after first call)"
  - 174 "The older ctx.Action()=="" idiom still works"
  - 504 "MaxPublishesPerAction (declared in topic_context.go)"
  - 529 "The Phase 4 contract is on the propagated-error scenario"
  - Cut all of these.
- Overlap:
  - About 35% overlaps mental-model, recipes/pubsub, server-push and session.
  - Conflicts: the sync.Map registry at 417–453 (server-actions calls it legacy), and IsReconnect plus IsNewConnect at 199 (server-actions 650–663 contradicts it).
- Verdict: TRIM.
  - Move 417–533 (push, fan-out and ACL topics) to recipes/server-push and recipes/pubsub, which come after it in the nav.
  - Drop the CRUD and counter examples.
  - This page then owns C-lifecycle.

### content/reference/error-handling.md  (words: 2888, mirrored: yes; nav: Concepts #7)
- Purpose: action errors, field errors, template display and flash (app developer).
- Introduces:
  - C-errors: error flow and types
  - C-validation: BindAndValidate, field errors, `.lvt.*Error` helpers
  - C-flash: full lifecycle at 604–627
- Re-explains:
  - Error types at 384–437: api 743–779
  - The `lvt:error` JS listener at 319–380: client-attributes 258–321
  - Flash basics: recipes/apps/flash-messages
  - It omits HTML-attribute validation (ValidateForm), which lives in reference/progressive-complexity 47–62 and guides/progressive-complexity §4.
- Assumes before introduced, by nav:
  - SetFlash, before the Flash Messages recipe
  - `lvt:error`/`lvt:success` events, before client-attributes
  - SelfTopic at 627
  - HTTP-vs-WS connection semantics at 619, before Transports #8
- Side quests / meta:
  - Table of contents at 13–23
  - 629–647 "Migration: v0.8 → v0.9 (PR #344)": version archaeology, cut
  - 31–49 the ASCII Error Flow restates the sentence at 29, cut
  - 268–283 CSS styling and 346–380 generic DOM JS are tutorial, not lookup
- Internal contradiction: 212 marks AriaInvalid/ErrorTag as "Recommended", but Best Practices (686–711), the Complete Example (741–862, about 120 lines) and client-attributes 553–579 all teach the verbose `{{if .lvt.HasError}}` pattern.
- Bug: 518 calls `NewFieldError(id, err.Error())` with a string where the signature takes an error.
- Overlap:
  - About 30% overlaps api, client-attributes and recipes/apps/flash-messages.
- Verdict: TRIM by about 40%.
  - Owns C-errors, C-validation and C-flash.
  - Absorb Validation Inference.
  - Rewrite the examples to the recommended helpers.
  - Cut the migration note and Best Practices.

### content/reference/uploads.md  (words: 2570, mirrored: yes; nav: Recipes)
- Purpose: the upload modes and API (app developer).
- Introduces: C-uploads (four modes, `lvt-upload-with`, OnUpload streaming, presigners, template helpers, events).
- Re-explains:
  - UploadConfig, UploadEntry and Presigner at 255–290 and 388–403: api 665–711
  - Upload attributes: client-attributes 930–959
  - Mode walkthroughs: recipes/apps/upload-modes and avatar-upload
- Assumes before introduced, by nav: `lvt-upload`/`lvt-upload-with`, the client events, and the WebSocket chunked transport, all before client-attributes and Transports.
- Side quests / meta:
  - 42 "(the legacy stage-then-move pattern)" and 49 "treated as Direct for backward compatibility"
  - 133–136 "Tracked as #508. Requires @livetemplate/client v0.20.0"
  - 536–540 "Upgrade to @livetemplate/client >= v0.13.1. Before that fix… #453"
  - 33 "the upload-modes example": an unlinked reference to the archived examples repo
  - Cut all of these.
- Overlap:
  - About 25% overlaps api and recipes/apps/upload-modes.
  - Conflicts:
    - The UploadConfig struct at 260–267 has no `Mode`/`Dir`, yet the page configures `Mode` at 18–28 and `Dir` at 40.
    - Quick Start at 166–226 never sets a mode.
- Verdict: KEEP as the owner of C-uploads. Fix the struct, cut the version notes, and move the page from Recipes to Reference in the nav.

## Slice summary

### Top 5 most-repeated concepts, and where each should live once
1. **C-pubsub (Subscribe/Publish/SelfTopic/ACL).** Appears in:
   - controller-pattern 457–533
   - session 86–114
   - server-actions 335–411 and 475–496
   - pubsub 176–236
   - api 269–272
   - recipes/pubsub
   - It should live in recipes/pubsub for the model, plus one reference section for the topic grammar and the `lvt:error` envelope.
2. **C-push (TriggerAction plus the session registry).** Appears in:
   - server-actions (three copies of the timer)
   - controller-pattern 417–455
   - api 344–372
   - pubsub 46–56
   - recipes/server-push
   - It should live in recipes/server-push for the model and server-actions for the contract. Cut the singleton-session examples.
3. **C-session/C-persist (groupID, isolation, stores).** Appears in authentication 13–27, session 15–242, api 532–609 and pubsub 157–174.
   - authentication should own groupID.
   - session should own persistence and stores.
   - api should only link to them.
4. **C-config (options, env vars, buffer sizes).** Appears in configuration, api 613–661, session 445–521 and template-support-matrix 191–199. configuration should own it.
5. **C-button-name/C-transport routing tables.** Appear in:
   - client-attributes 36–143
   - progressive-complexity (ref) 15–106
   - controller-pattern 89–99
   - limitations 34–84
   - guides/progressive-complexity
   - recipes/progressive-enhancement
   - guides/standard-html-reactivity should own routing. recipes/progressive-enhancement should own the transport matrix.

Also repeated:
- C-errors and C-validation: error-handling, client-attributes 526–579, api 743–779
- C-flash: error-handling, api 318–328, navigate 94–103, recipes/apps/flash-messages

### Pages to drop or merge
- **reference/progressive-complexity.md:** DROP. Move Validation Inference to error-handling, the chat recipe to ui-patterns, and the transport table to recipes/progressive-enhancement.
- **reference/pubsub.md:** MERGE. The topic API goes into api.md or a reference anchor; the Broadcaster and channel material goes into guides/scaling.
- **reference/limitations.md:** keep it small. The Template Features table merges into template-support-matrix, and the page absorbs session 558–564.
- **reference/navigate.md:** TRIM to about 40%. Its Mount rules could merge into controller-pattern, and `__ping__` moves to client/transport.
- **api.md:** TRIM about 45% of duplicated sections down to signatures and links.

### Ordering problems (concept used before the nav introduces it)
- controller-pattern (Concepts #6) uses:
  - pubsub, ACL topics and `lvt:error` (457–533)
  - TriggerAction and Async (417–455)
  - persisted state and IsReconnect (199)
  - Tier-2 attributes (98–99)
  - Pubsub (#10), Server push (#11) and session (Deploy) all come later.
- error-handling (Concepts #7) uses:
  - SetFlash, before the Flash Messages recipe
  - `lvt:error`/`lvt:success` client events, before client-attributes
  - SelfTopic (627)
  - HTTP-vs-WS semantics (619), before Transports #8
- uploads (Recipes) uses `lvt-upload-with` and client events before client-attributes.
- server-actions (Reference) relies on `lvt:"persist"` and groupID/Authenticator, which are owned by session and authentication under Deploy & Operate.
- C-persist itself is first explained only in session.md (Deploy), although Concepts and Recipes pages use it.

### Cross-page contradictions (evidence that duplicates have rotted)
- **break/continue:** matrix 102–103 marks it ✅, but limitations 26 says "Planned".
- **ClearAllFlash:** navigate 24 uses it as if it exists; navigate 101 says it has not landed.
- **sync.Map registry:** controller-pattern 417–453 presents it as a Common Pattern; server-actions 298–308 calls it legacy.
- **IsReconnect + IsNewConnect:** controller-pattern 199 says the pair disambiguates; server-actions 650–663 says it does not.
- **Redirect targets:** authentication 204–243 allows relative references; authentication 448–453 and api 309 say only "/" paths.
- **Env vars:** api 623–633 lists 9 of the 13 variables in configuration.
- **UploadConfig:** the struct at api 670 and uploads 260 has no `Mode`/`Dir`.
- **Error display:** error-handling recommends AriaInvalid/ErrorTag but its own examples, and client-attributes, teach the verbose form.
- **Server Actions description:** index.md 14 does not match what the page covers.
