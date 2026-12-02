# M2: content design (Phase 6)

State: Done: audit (`audit-2026-11-29/`), plan approved in prereview 2026-11-29, Phase 6.0 (mirror cut, tinkerdown v0.12.0 pinned), Phase 6.1 (Learn and Concepts ladder; reviewed 2026-11-29), Phase 6.2 (recipes, patterns and apps; reviewed 2026-11-29), Phase 6.3 (reference and deploy; approved 2026-11-29), Phase 6.4 (CLI, client, Contributing, site page; approved 2026-12-02). Audit re-run done 2026-12-02. PR #172 merged 2026-12-02 (`9efaf51`) and deployed. Next: nothing in M2; open items are in the tracker.

M1 (`2026-11-28-docs-native-rewrite.md`) rewrote pages one at a time. Read as a whole, the site still repeats
itself: Subscribe/Publish on `SelfTopic()` is explained on 9 pages, button-name routing on 8, sessions on 7.
Pages use concepts the nav hasn't reached yet, and many wander into how the site, the sync or the release
process works. Half the problem comes from mirroring: 28 pages are copied from three upstream repos, so they
can't be cut, merged or reordered here. This milestone stops the mirror, gives every concept one owning
page, puts those pages in teaching order, and drops or merges the pages that repeat each other.

## Decisions

- **Stop mirroring.** Run one last sync from each repo's latest release, then cut every entry from
  `content/_meta/source-of-truth.yaml` except the three changelogs, and strip `source_repo`/`source_path`/
  `source_ref`/`source_commit` from the cut pages. From then on the docs repo is the only home of these
  pages; the upstream copies in livetemplate, lvt and client are theirs to keep or delete.
  alternative: keep mirroring and fix pages upstream (the old M2)
  because: a mirrored page can't be merged, reordered or dropped here, and every fix waits for a release.
- **Keep the changelog sync.** `sync.yml` and `cmd/sync` stay, driving only `changelog/{livetemplate,client,cli}.md`.
  alternative: copy the changelogs by hand at each release
  because: release notes are written upstream at release time and are the one thing that should track it.

```mermaid
%%{init: {"theme": "base", "themeVariables": {"primaryColor": "#FBFAF8", "primaryBorderColor": "#DCD8D0", "primaryTextColor": "#1B1A17", "lineColor": "#6B6862", "fontFamily": "IBM Plex Sans, sans-serif", "fontSize": "15px"}}}%%
flowchart TD
    rel["Upstream release"] e1@--> sync["sync.yml runs cmd/sync"]
    sync e2@--> cl["3 changelog pages"]
    sync -.-> old["28 guide, reference and CLI pages (cut)"]
    edit["Edit in docs repo"] e3@--> pages["Every other page"]
    e1@{ animate: true }
    e2@{ animate: true }
    e3@{ animate: true }
    classDef up fill:#FBF1DC,stroke:#A8741A,stroke-width:2px,color:#1B1A17
    classDef here fill:#E3EAF2,stroke:#2F5D8A,stroke-width:2px,color:#1B1A17
    classDef gone fill:#FFFFFF,stroke:#B4B0A8,stroke-width:1px,color:#6B6862
    class rel,sync up
    class cl,edit,pages here
    class old gone
```

- **One owner per concept.** Each concept is explained in depth on exactly one page (§ Concept owners).
  Every other page that needs it says it in one clause and links to the owner.
  alternative: allow short restatements where a page reads better standalone
  because: the audit found the restatements are where the 9 contradictions came from (§ Contradictions).
- **Concepts in teaching order.** The Learn and Concepts pages form a ladder: each page uses only concepts
  owned by itself or an earlier page. Plain HTML forms first, then the server model, then sessions, then
  real time, then `lvt-*` attributes, matching the progressive-complexity rule.
  alternative: order by topic area (forms, real time, deploy)
  because: the audit's ordering problems are all a page using a concept the nav introduces later.

```mermaid
%%{init: {"theme": "base", "themeVariables": {"primaryColor": "#FBFAF8", "primaryBorderColor": "#DCD8D0", "primaryTextColor": "#1B1A17", "lineColor": "#6B6862", "fontFamily": "IBM Plex Sans, sans-serif", "fontSize": "15px"}}}%%
flowchart TD
    a["Your first app"] e1@--> b["How a page updates"]
    b e2@--> c["Forms and actions"]
    c e3@--> d["Controller and state"]
    d e4@--> v["Validation and errors"]
    v e5@--> t["Transports and no JavaScript"]
    t e6@--> s["Sessions"]
    s e7@--> p["Sync across tabs and users"]
    p e8@--> push["Server push and slow work"]
    push e9@--> l["When HTML isn't enough: lvt-*"]
    e1@{ animate: true }
    e2@{ animate: true }
    e3@{ animate: true }
    e4@{ animate: true }
    e5@{ animate: true }
    e6@{ animate: true }
    e7@{ animate: true }
    e8@{ animate: true }
    e9@{ animate: true }
    classDef learn fill:#E3EAF2,stroke:#2F5D8A,stroke-width:2px,color:#1B1A17
    classDef concept fill:#E4F0E6,stroke:#3B7A4A,stroke-width:2px,color:#1B1A17
    class a,b learn
    class c,d,v,t,s,p,push,l concept
```

- **Site meta lives on one page.** "How This Site Works" keeps the release loop and live count, and absorbs
  what's worth keeping from "Live Releases". Every other page loses site internals, sync and release
  mechanics, version archaeology ("as of v0.8.38", "Phase 2 of #…", issue numbers), test-harness notes and
  roadmap labels. Version history goes to the changelogs; test notes go to Contributing.
  alternative: drop "How This Site Works" too
  because: reviewer, 2026-11-29: "we can just have one page for that".
- **Contributor material leaves the app-developer path.** The four Contributing pages become one; maintainer
  runbooks (npm OIDC, GoReleaser, version sync) are cut, since the repos' own CONTRIBUTING files hold them.
  alternative: none considered
- **Moved and dropped URLs redirect.** Add a generic `redirects:` map to tinkerdown's site config
  (`/old/path: /new/path`, 301), release it with `release.sh`, pin it, and list every moved URL.
  alternative: let old URLs 404
  because: the site is linked from READMEs and the three upstream repos' docs. Tinkerdown today only
  redirects alternate spellings of an existing page (`internal/server/server.go:568`).
- **Fix contradictions while merging, against the source.** Where two pages disagree, the surviving text
  is checked against the library, client or lvt source, as M1's Learn notes require.
  alternative: none considered

## Concept owners

| Concept | Owner (after this milestone) | Today also explained on |
|---|---|---|
| Update cycle, diff | Learn: How a page updates (mental-model + architecture-flow) | index, introduction |
| Button name routes to a method | Concepts: Forms and actions (standard-html-reactivity) | 8 pages incl. apps, decision tree |
| Controller vs state, Mount/OnConnect | Concepts: Controller and state (controller-pattern) | apps/chat, 4 list patterns |
| Validation, errors, flash | Concepts: Validation and errors (error-handling) | api, client-attributes, apps/flash-messages, navigate |
| No-JS, PRG, three transports | Concepts: Transports (recipes/progressive-enhancement) | 9 pages incl. standard-html, guide §12 |
| Session groups, authenticators, `lvt:"persist"` | Concepts: Sessions (new, from counter deep dive + reference/session) | 7 pages incl. pubsub, todos, login |
| Subscribe/Publish, topics, ACL | Concepts: Sync across tabs and users (recipes/pubsub) | 9 pages incl. reference/pubsub, server-actions |
| TriggerAction, Async, pending | Concepts: Server push and slow work (recipes/server-push) | 6 pages; push-vs-Async advice ×3 |
| `lvt-*` attributes, when to use them | Concepts: When HTML isn't enough (guide + decision tree + reference merged) | 5 pages |
| Scaling, Redis | Deploy: Scaling | 4 "Before production" tables, pubsub |
| Options and env vars | Deploy: Configuration | api, session, template matrix |

## Pages: merge and drop

96 pages today (excluding the 4 changelog pages). Target: about 70.

| Page | Verdict | Into |
|---|---|---|
| recipes/architecture-flow | MERGE | getting-started/mental-model |
| recipes/progressive-complexity-tree, reference/progressive-complexity | MERGE | guides/progressive-complexity |
| recipes/counter (Deep Dive) | MERGE | new Sessions page; Subscribe/Publish parts to pubsub |
| recipes/apps/counter | DROP | Introduction and Sessions cover it |
| getting-started/your-first-app | MERGE into introduction | reviewer, 6.1: the tutorial belongs on the first page, so it leads into How a page updates |
| recipes/apps/progressive-enhancement, apps/ws-disabled | MERGE | Transports page |
| recipes/apps/flash-messages | MERGE | ui-patterns/feedback/flash-messages, error-handling |
| recipes/custom-attributes | MERGE (demo only) | guides/custom-attributes |
| recipes/live-releases | MERGE | recipes/how-this-site-works |
| ui-patterns/realtime/pubsub | DROP | 95% of recipes/pubsub's message log |
| ui-patterns/realtime/server-push | MERGE | recipes/server-push |
| ui-patterns/realtime/multi-user-sync | MERGE | ui-patterns/realtime/presence |
| ui-patterns lists/click-to-load + infinite-scroll | MERGE | one pagination page |
| ui-patterns forms/reset-input + preserve-inputs | MERGE | one form-reset page |
| reference/pubsub | MERGE | topic API to api, Broadcaster/Redis to guides/scaling |
| reference/session | TRIM | concepts move to Sessions; keep the store and option reference |
| cli/ai-assistants | DROP | a Copilot system prompt; `lvt install-agent` moves to cli/index |
| cli/auth-customization | MERGE (~20 lines) | cli/index; drop templates teaching `lvt-click` |
| contributing/{livetemplate,client,cli,examples} | MERGE | one contributing page |
| guides/scaling | TRIM (~80%) | cut generic k8s/DB health probes (402-1186), M1-M3 labels |
| guides/observability, client/index, api, navigate, server-actions | TRIM | drop duplicated sections, archaeology, internals |

Not merged (each keeps one demo and one idiom): click-to-edit/edit-row, modal/confirm dialog,
animations/highlight, url-filters/tabs.

## Files

- `content/_meta/source-of-truth.{yaml,md}`: changelog entries only
- `content/**/*.md` with `source_repo`: front matter stripped (28 pages)
- `CLAUDE.md`: the mirrored-page rule covers the changelogs only
- `cmd/sync/sync_test.go`: manifest fixture matches the trimmed manifest
- `content/tinkerdown.yaml`: new nav order, merged/dropped entries removed, `redirects:` map
- `content/getting-started/mental-model.md`, `content/guides/progressive-complexity.md`,
  `content/recipes/{pubsub,server-push,progressive-enhancement/index}.md`, `content/reference/*.md`,
  `content/guides/*.md`, `content/cli/*.md`, `content/contributing/*.md`: merges and trims per § Pages
- `content/guides/sessions.md`: Sessions concept page
- `content/recipes/ui-patterns/lists/pagination.md` new?, `.../forms/form-reset.md` new?: merged patterns
- `e2e/*_test.go`: nav, breadcrumb, IA and staging page lists follow the new nav; a redirect test
- tinkerdown repo: `internal/config` + `internal/server` `redirects:` support, a test, a release
- `Dockerfile`: `TINKERDOWN_REF` bumped to the release with redirects

## Assumptions to verify before building

- The last sync's refs: livetemplate v0.27.1 is current; lvt v0.3.2 carries `StartServer` docs; client latest.
- No e2e test pins the H1 or URL of a page this plan drops (`grep -rn` each path in `e2e/`).
- Embeds on dropped pages (apps/counter, realtime/pubsub) have another page using the same demo.
- `repository_dispatch` from the three repos still targets `sync.yml` and needs no change upstream.

## Acceptance criteria

Milestone:
- [x] `grep -rlE '^source_repo: "?https://github.com/livetemplate/(livetemplate|lvt|client)' content | grep -v changelog/` returns nothing. ✅ 2026-11-29
- [x] `grep -c site_url content/_meta/source-of-truth.yaml` is 3. ✅ 2026-11-29
- [x] Page count (`find content -name '*.md' -not -path '*/changelog/*' -not -path '*/_meta/*' | wc -l`) is 75 or fewer, from 96. ✅ 75, 2026-11-29. 76 since 2026-12-02: main added the PocketBase recipe (#171), a new page, not a duplicate
- [x] `scripts/voice-pending.txt` lists no pages, and `scripts/voice-check.sh` passes. ✅ 2026-11-29
- [x] Re-running the audit brief (`docs/plans/audit-2026-11-29/BRIEF.md`) over the new nav reports no "assumes before introduced" entry on a Learn or Concepts page. ✅ 2026-12-02: the re-run found 13; 11 fixed with a sentence or a link, 2 left (see § Tracker)
- [x] For each concept owner in § Concept owners, `grep` for its key API (`SelfTopic`, `TriggerAction`, `AnonymousAuthenticator`, `lvt:"persist"`, `WithPubSubBroadcaster`) finds explanatory prose only on the owner; other hits are one clause plus a link (reviewed in prereview). ✅ 2026-12-02: the re-run found 5 overlaps, now fixed; the landing page links the owners
- [x] No meta outside the site page: `grep -rniE 'tinkerdown|cmd/site|cmd/sync|mirror|source_repo' content --include=*.md` hits only how-this-site-works, contributing and changelogs (and `_meta/`, which the site doesn't serve). ✅ 2026-11-29
- [x] Every dropped or moved URL in `redirects:` answers 301 to its target (`e2e/redirects_test.go`, `TestRedirects`). ✅ 26 redirects, 2026-11-29
- [x] Each item in § Contradictions is resolved, with the source line that settles it. ✅ 2026-11-29
- [x] `GOWORK=off go test ./...` with `E2E_BASE_URL` on the local site passes; `make sweep` passes. ✅ (2026-12-02, after the deploy, against `https://livetemplate.fly.dev`, not staging: `make sweep` 158 visits, 2 flagged, both the known `large-table` load error; `go test ./e2e/` passes there too, redirects included)

## Contradictions (from the audit; settle each against the source)

- [x] break/continue: both render, but the parser can't diff them and the whole template falls back to HTML diffing (template_test.go:2458, 2496; template.go:1694-1700). Both pages say so. ✅ 6.3
- [x] `ClearAllFlash`: exists (context.go:744); navigate no longer says otherwise. ✅ 6.3
- [x] `sync.Map` registry: legacy. `LiveHandler.Publish` with `UserTopic` replaces it (mount.go:137, topics.go:69); controller-pattern no longer teaches it. ✅ 6.1
- [x] `IsReconnect` + `IsNewConnect`: server-actions is right (mount.go:549-552, context.go:520-543); controller-pattern now agrees. ✅ 6.1
- [x] Redirect targets: a path or a relative reference is allowed; a scheme, a host or `//host` is refused (context.go:325-345, action.go:385-397). authentication and api agree. ✅ 6.3
- [x] Env vars: configuration lists all 14 (config.go); api links it. ✅ 6.3
- [x] `UploadConfig`: both show `Mode` and `Dir` (internal/uploadtypes/types.go:61-70). ✅ 6.3
- [x] Error display: error-handling's examples now use `ErrorTag` and `AriaInvalid` (error-handling 116-117). ✅ 6.1
- [x] `ctx.Action() == ""`: always true in `Mount` (mount.go:718, 975, 1268). No recipe or pattern teaches it; controller-pattern explains why. ✅ 6.2 (navigate.md follows in 6.3)

## Constraints

- Keep every demo that survives a merge; a merged page embeds the dropped page's demo if no other page does.
- One concept in depth per page; a merged page is not two pages concatenated.
- M1's rules still apply: VOICE.md, show then tell, accordions, `## Next steps`, read-path cut, diagrams.
- A Learn or Concepts page ends with `## Next steps`, which follows the nav order (next page first, no links
  back up the ladder), then `## Recipes and patterns`, which links the recipes, UI patterns and apps that use
  the concept, then `## Reference`, which links the reference pages for its API (reviewer, 6.1).
- Changelogs stay mirrored and are never hand-edited.
- Each phase is reviewed in prereview before the next starts.

## Risks

- A merge loses a fact that only the dropped page had. Mitigation: each merge lists the dropped page's
  facts and where each went, in the phase's Learn note.
- Upstream docs keep diverging and readers find two versions. Mitigation: a one-line pointer to the docs
  site at the top of each upstream guide, offered as a PR per repo (not required by this plan).

## Phases

### Phase 6.0: cut the mirror, add redirects

Audit: confirm § Assumptions; list every URL this plan moves.
Implementation: final sync; trim the manifest and front matter; CLAUDE.md; apply livetemplate#569's two
edits to `guides/standard-html-reactivity.md`; tinkerdown `redirects:`
(PR, release, pin); empty `redirects:` list wired in.
Acceptance: `/simplify`; first two milestone criteria; tinkerdown redirect test passes.
Learn: the last sync ran at livetemplate v0.27.1, lvt v0.3.2 and client v0.27.0. The 28
converted pages fail voice-check (239 passives, 159 Title Case headings), so
`scripts/voice-pending.txt` lists them and each phase empties it as it rewrites. A sync
rewrites links to pages outside the manifest as GitHub URLs (progressive-complexity's
Ephemeral Components link). `TestEditLinkForSyncedPage` now checks a changelog page.

### Phase 6.1: Learn and Concepts ladder

Audit: re-read each Concepts page against § Concept owners.
Implementation: the nav order in the ladder diagram; mental-model absorbs architecture-flow; the
progressive-complexity merge; the Sessions page; Transports absorbs apps/PE and ws-disabled; pubsub and
server-push absorb their pattern twins; owners keep depth, others link.
Acceptance: `/simplify`; the audit re-run shows no ordering problem on Learn/Concepts; redirects for every move.
Learn: the old pages carried claims the source contradicts; each rewrite checked its claims against
livetemplate v0.27.1 and client v0.27.0. `lvt-target`, `lvt-region` and `.lvt.Errors` don't exist.
`lvt-input` and `lvt-change` were removed. Action names match by camelCase, snake_case or kebab-case, not
case-insensitively. The no-JavaScript redirect goes to `./`. The Redis session store saves JSON, not gob.
A patch carries statics, dynamics and list operations, not DOM edits. The library needs Go 1.26.
The Sessions page lives at `guides/sessions.md`, beside the other concept pages; there is no `concepts/` folder.
Two pattern demos (pubsub, server push) now have no page of their own, so `PatternLink.Doc`
names the concept page the catalog links to. `read-length.sh` failed on a page with no base version.
Review moved Your First App into Introduction; Learn is now Introduction, How a page updates, Install.
Facts dropped by a merge and still without a page are in § Tracker.

### Phase 6.2: Recipes, patterns and apps

Audit: list each page's side quests from `audit-2026-11-29/A-core.md` and `B-apps-patterns.md`.
Implementation: the drops and merges in § Pages for recipes, apps and ui-patterns; replace restated
concepts with a clause and a link; `ctx.Action()` idiom.
Acceptance: `/simplify`; page count; meta grep.
Learn: 82 pages after this phase (target 75 or fewer; 6.3 and 6.4 hold the rest of the merges).
Inside `Mount`, `ctx.Action()` is always `""` (mount.go:718, 975, 1268), so the guards in
`examples/patterns` never skipped anything; they are removed, not replaced with `IsInitialMount`, which
would have stopped tab and filter links from reading the query on a navigate. Lazy Loading's
`!state.Loading` guard in `OnConnect` was dead for the same reason. The Shared Notepad demo on the site ran
with `AnonymousAuthenticator`, whose user ID is `""`, so every visitor shared one notepad; `noteKey` now
falls back to the session group. Demo templates carried `Tier 1/2` headings and version notes that the
pages include; those are gone. Merged pattern pages keep both demos, and the catalog links each demo to
its page through `PatternLink.Doc`. Facts only `apps/counter` had (its run commands, the
`AnonymousAuthenticator` wiring include, a two-of-six-values update JSON) were dropped; `apps/index`
keeps "Running an app". `/apps/draft-form/no-js/` is now embedded on no page.

### Phase 6.3: Reference and Deploy

Audit: `audit-2026-11-29/D-reference.md` and § Contradictions.
Implementation: reference/pubsub merge; trims; scaling and observability cuts; contradictions settled.
Acceptance: `/simplify`; every contradiction ticked with its source line.
Learn: 81 pages after this phase. The docs repo pinned livetemplate v0.26.0 while the pages described
v0.27.1; it now pins v0.27.1 and the suite passes. Reading the source for each page turned up library
and client defects, filed as livetemplate#572 (`UploadConfig.ChunkSize` unread), #573 (three env vars
parsed, never applied), #574 (`lvt-persist` has no server handler) and client#178 (camelCase scoped
triggers). Still to file: a signed-out visitor can join a user's session group through the
`livetemplate-id` cookie when an authenticator falls back to the anonymous group (see § Tracker);
`SessionStoreHealthChecker` reports `RedisSessionStore` unhealthy; 15 of 22 metrics never change; the
godoc for the connect helpers is wrong for a navigate. (All four are filed since: the cookie issue was
fixed in v0.27.2, and the other three are livetemplate#576, #577 and #578.) Attributes the client no longer reads
(`lvt-submit`, `lvt-data-*`, `lvt-value-*`, `lvt-on:click-away`) are gone from the reference. The CSRF
note lives in authentication § Cross-site requests: there is no token, only the origin check and a
`SameSite=Lax` cookie. `reference/pubsub` split into `reference/api#topics` and
`guides/scaling#pubsub-across-instances`. voice-check now covers the 13 rewritten pages; its passive
ceiling moved from 25 to 28 for three "is open" adjectives, and it no longer counts `<!--` as an
exclamation.

### Phase 6.4: Ecosystem and site meta

Audit: `audit-2026-11-29/C-guides-cli.md`.
Implementation: CLI merges, one Contributing page, client trim, the single site page.
Acceptance: `/simplify`; all milestone criteria; full test run.
Learn: 75 pages. livetemplate v0.27.1 pins client 0.26.0, not 0.27.0 (`client_assets.go:21`); the two
client versions differ only in `state/tree-renderer.ts`, so the attribute reference holds for both. The old
CLI page's examples didn't run against lvt v0.3.2 (`lvt gen posts`, an `internal/` layout, a `tailwind`
kit, passing `created_at`); the new page was checked by generating an app. The client page documented
options and methods that don't exist (`targetSelector`, `httpUrl`, `sendEvent`, `setDebug`). lvt's testing
package has helpers that can't work because they select removed attributes (`CRUDTester.Edit`/`Delete`,
`ModalTester.OpenByAction`/`CloseByAction`), and `lvt component list` prints a `menu:nested` variant with no
template: both need lvt issues. Docs-native pages no longer carry `source_repo` front matter; only the
changelogs do. The repo's `CONTRIBUTING.md` described the old mirroring and is rewritten. Facts cut with no
other page: building lvt from source, `LVT_LOCAL_CLIENT_JS`, the new-component scaffold layout, and when a
client attribute handler registered late first runs.

## Tracker

| Item | Type | Severity | Status |
|---|---|---|---|
| Shared Notepad overlaps Login (auth) and Todos (CRUD). Drop the page and its example, or keep it as the BasicAuth app? | question | medium | resolved 2026-11-29: keep (reviewer) |
| Should upstream repos delete their copies of the cut guides, or keep them for contributors? | question | low | open, upstream's call |
| The CSRF note for a no-JavaScript POST (was progressive-complexity §12) is on no page. | gap | medium | resolved 6.3: authentication § Cross-site requests |
| The LiveView feature-gap table (was in controller-pattern) is on no page. | gap | low | resolved 6.3: five verified rows in limitations |
| Group ID cookie: the handler writes any group ID into `livetemplate-id` (mount.go:1111), and the anonymous authenticator trusts that cookie, so an authenticator that falls back to the anonymous group lets a signed-out visitor name a user's group. authentication warns against the pattern. Needs a library issue; filing it from this session was blocked. | risk | high | resolved 2026-12-02: fixed in livetemplate v0.27.2 (anonymous IDs carry `anon-`; a signed-in group never reaches the cookie). The docs repo pins v0.27.2 and authentication says which version the fallback pattern needs |
| Facts cut in 6.3 with no other page: allocation and benchmark numbers (limitations, scaling), ~980 bytes per connection, the login rate-limiter example, `handler.Publish` updates carry no `meta.action` (mount.go:2261), the topic `Seq` rolling-upgrade rule, `__ping__` kept only in navigate's appendix. | note | low | open |
| The validation inference table and the infinite-scroll chat recipe were cut from progressive-complexity. 6.3 checks error-handling covers the first; 6.2 the second. | gap | low | resolved 2026-12-02: error-handling § rules covers the inferred rules; the infinite-scroll embed is on lists/pagination. The chat variant is not kept |
| `Tier 1/2` wording for plain HTML vs `lvt-*` is no longer defined; removed from the reference pages that used it. `guides/scaling.md` keeps its own deployment tiers. | note | low | resolved 6.1 |
| Client: a scoped trigger such as `lvt-el:addClass:on:saveDraft:pending` can't match a camelCase action, because HTML lowercases attribute names and `matchesEvent` compares exactly (`dom/reactive-attributes.ts:209`, `dom/directives.ts:129`). The page warns; needs a client issue. | risk | medium | resolved: filed as client#178 |
| Audit re-run leftovers: `guides/custom-attributes` 106 mentions the `ctx.Publish` action-name warning that no concept page introduces; `controller-pattern`'s IsReconnect accordion leans on persisted fields with one link. | note | low | resolved 2026-12-02: custom-attributes now explains the warning itself; the accordion keeps its one link to Sessions |
| Live Preview sits under Real-Time but is about typing into a form; moving it to Forms changes its URL and catalog group. | question | low | closed 2026-12-02: stays under Real-Time |
| `ClearAllFlash` exists (context.go:744), so navigate 101 is the wrong side of that contradiction; navigate.md is a 6.3 page. `ctx.Action() == ""` is always true in `Mount` (mount.go:718); 6.2 removed the guards. navigate.md 47-66 still teaches the idiom (6.3). | note | low | resolved 6.3: navigate.md no longer mentions either |
| livetemplate#569 drops the v0.8.38 callout and adds the sync-across-tabs diagram upstream; the last sync picks it up only if it's released first. | risk | low | resolved 2026-11-29: Phase 6.0 applies both edits to the docs copy after the cut, so the site doesn't wait on #569. #569 merged 2026-11-29 (d41effeb). |
