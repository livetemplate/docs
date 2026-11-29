# Content-design audit brief (read-only)

Repo worktree: /home/adnaan/code/livetemplate/docs/.worktrees/docs-phase-2 (read only; do NOT edit any repo file).
Nav order: content/tinkerdown.yaml. Write your findings ONLY to the output file you are given.

Goal: the reviewer finds the docs repeat concepts again and again, disclose them all at once or out of order, and wander into side quests and meta commentary (how the site works, how docs are built/synced, history of the repo, "this page", release process) that don't serve the page's reader. We are about to stop mirroring pages from upstream repos, so every page is now editable here, and pages may be merged or dropped.

## Concept list (tag with these ids; add new ids only if needed)
C-state (per-session state struct), C-controller (controller holds deps), C-actions (exported methods = actions), C-button-name (button name routes to method), C-template (Go html/template, .lvt helpers), C-nojs (plain form POST works without JS / PRG), C-transport (WebSocket vs HTTP vs no-JS), C-diff (tree diff / statics+dynamics / wire format), C-lvt-attrs (lvt-* attributes, progressive complexity, tiers), C-validation (ValidateForm, field errors), C-flash, C-session (session groups, authenticators, cookies), C-pubsub (Subscribe/Publish/SelfTopic/topics/ACL), C-push (server push, TriggerAction, background goroutines), C-async (ctx.Async, pending), C-uploads, C-persist (lvt:"persist", session store, reconnection), C-scaling (Redis, multiple replicas), C-navigation (SPA nav, __navigate__), C-config (options, env vars, LoadEnvConfig), C-security (origins, CSRF, auth), C-testing (e2e helpers, lvt testing), C-cli (lvt new/gen, kits), C-components (lvt components), C-deploy, C-observability, C-lifecycle (Mount, OnConnect, Close), C-errors (error handling).

## For EACH page in your slice, record one block:
### <path>  (words: N, mirrored: yes/no from front-matter source_repo != livetemplate/docs)
- Purpose (one line, who it's for: app developer / contributor / site meta)
- Introduces: concept ids explained here in depth
- Re-explains: concept ids explained here that are already explained elsewhere -> name the canonical page you think owns it (grep content/ to find it)
- Assumes before introduced: concepts used without explanation that the nav order hasn't introduced yet (compare against nav position)
- Side quests / meta: quote the first few words + line number of each passage that is off-topic for this page (site internals, docs build/sync, repo history, release mechanics, version archaeology like "as of v0.x", changelog-style notes, other projects' history) — say whether to cut or move
- Overlap: other page(s) covering mostly the same ground (name them, rough % overlap)
- Verdict: KEEP / TRIM / MERGE into <page> / DROP — with a one-line reason

End your file with:
## Slice summary
- Top 5 most-repeated concepts in your slice and where each should live once
- Pages to drop or merge (one line each)
- Ordering problems (concept used before the nav introduces it)

Be concrete (paths, line numbers, short quotes). Keep each page block under 12 lines. Do not rewrite anything.
