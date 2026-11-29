# Phase 6.1 brief: the Learn and Concepts ladder

Plan: `docs/plans/2026-11-29-content-design.md` (read § Decisions, § Concept owners, § Pages, § Constraints).
Audit evidence per page: `docs/plans/audit-2026-11-29/{A-core,B-apps-patterns,C-guides-cli,D-reference}.md`.
Writing rules: `CLAUDE.md`, `VOICE.md`, `docs/plans/2026-11-28-docs-native-rewrite.md` § Decisions (show then
tell, `<details class="more">` accordions, `## Next steps`, `## Appendix`, plain 2-6 word headings, H1 =
front-matter title, read-path cut), `~/.claude/skills/learned-writing/SKILL.md`,
`~/.claude/skills/learned-docs-plans-and-product-docs/SKILL.md`. Finished examples: `content/recipes/pubsub.md`,
`content/recipes/apps/seat-picker.md`.

## The ladder (nav order). A page may USE only concepts owned by itself or a page above it.

| # | Page (owner) | Owns | May not explain (link forward at most, one clause) |
|---|---|---|---|
| L1 | getting-started/introduction | what LiveTemplate is, buttons call Go methods (one paragraph) | everything else |
| L2 | getting-started/install | install | |
| L3 | getting-started/your-first-app | building the counter step by step | sessions, pubsub depth (one step + link) |
| L4 | getting-started/mental-model "How a page updates" | update cycle, diff, statics/dynamics (absorbs recipes/architecture-flow) | push, Async, config |
| C1 | guides/standard-html-reactivity "Forms and actions" | button name -> method, form data, ctx.GetString, no lvt-* needed | validation depth, pubsub, transports |
| C2 | reference/controller-pattern "Controller and state" | controller vs state, Mount, OnConnect, lifecycle | pubsub, push, persist, lvt-* |
| C3 | reference/error-handling "Validation and errors" | ValidateForm, field errors, flash | pubsub, transports |
| C4 | recipes/progressive-enhancement/index "Transports and no JavaScript" | WebSocket/HTTP/no-JS, PRG, flash cookie, WithWebSocketDisabled (absorbs apps/progressive-enhancement, apps/ws-disabled) | sessions, pubsub |
| C5 | guides/sessions "Sessions" (NEW) | session groups, authenticators, cookies, lvt:"persist", session stores (from recipes/counter/index "How session groups work" + reference/session concepts) | pubsub depth |
| C6 | recipes/pubsub "Sync across tabs and users" | Subscribe/Publish, SelfTopic, named topics, ACL (absorbs ui-patterns/realtime/pubsub) | push |
| C7 | recipes/server-push "Server push and slow work" | TriggerAction, background goroutines, Async, pending (absorbs ui-patterns/realtime/server-push) | |
| C8 | guides/progressive-complexity "When HTML isn't enough" | lvt-* attributes and when to use each (absorbs recipes/progressive-complexity-tree, reference/progressive-complexity) | |
| C9 | guides/custom-attributes "Custom attributes" | writing your own lvt-x:* (absorbs recipes/custom-attributes demo) | |

Reference pages (api, client-attributes, server-actions, configuration, authentication, session, ...) stay
as lookup and are out of this phase; link to them for detail.

## Rules for every page you touch
- Keep the page's URL (file path) unless your task says the page is merged away. When you merge page X into
  owner Y: move X's demo/embed and any fact Y lacks into Y, then `git rm` X. Record "X -> Y#anchor" in your report.
- Owners explain in depth. Every other mention of a concept owned elsewhere is one clause plus a link.
- Cut meta and side quests: site internals, sync/mirror, release mechanics, version archaeology ("as of
  v0.x", "since #123", "Phase N"), test-harness notes, roadmap labels. Version history belongs in changelogs.
- These pages were mirrored and never rewritten: apply the M1 style fully (open with what the reader learns,
  show then tell, accordions, Next steps, Appendix), and cut the read path >= 40%
  (`scripts/read-length.sh --base origin/main <file>`).
- Every claim about code: verify against the source. Library: `$(GOWORK=off go list -m -f '{{.Dir}}' github.com/livetemplate/livetemplate)`;
  client: `/home/adnaan/code/livetemplate/client`; examples: `examples/`. Settle any contradiction listed in
  the plan's § Contradictions that touches your pages, with the source line.
- Diagrams: where a page explains a flow between parts, an animated Mermaid flowchart TD, one colour per actor
  (browser #E3EAF2/#2F5D8A, server #FBF1DC/#A8741A, result #E4F0E6/#3B7A4A), every edge with an id and
  `animate: true`, no CSS, labels a few words, node id never `click`. Copy the init line from content/recipes/pubsub.md.
- H1 = front-matter `title`. If you rename a page's title, report old and new so the nav can follow.
- Do NOT edit content/tinkerdown.yaml, e2e/, scripts/voice-pending.txt or pages outside your task. Do not commit.

## Checks before you report (run them)
- `scripts/voice-check.sh` exits 0. It skips pages still in `scripts/voice-pending.txt`, so it won't see
  formerly mirrored pages you rewrite; `prereview check` covers those.
- `prereview check <your files>`.
- `/tmp/claude-1000/-home-adnaan-code-livetemplate-docs/805e4272-818e-4354-89a8-4489df3a2e33/scratchpad/tinkerdown validate content/`.

## Report (under 350 words)
Per page: before -> after read length, title changes, merges done (X -> Y#anchor), facts moved, claims
verified or corrected (file:line), contradictions settled, anything unsure.
