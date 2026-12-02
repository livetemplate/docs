# Phase 6.3 brief: Reference and Deploy

Plan: `docs/plans/2026-11-29-content-design.md` (read § Decisions, § Concept owners, § Pages, § Contradictions,
§ Constraints, § Tracker). Audit evidence per page: `docs/plans/audit-2026-11-29/D-reference.md` (and
`C-guides-cli.md` for scaling and observability). Each page's entry lists repeated concepts, side quests,
meta and contradictions. Act on every item for your pages.
Writing rules: `CLAUDE.md`, `VOICE.md`, `docs/plans/2026-11-28-docs-native-rewrite.md` § Decisions,
`~/.claude/skills/learned-writing/SKILL.md`, `~/.claude/skills/learned-docs-plans-and-product-docs/SKILL.md`.

## What a reference page is here

Lookup, not teaching. The concept pages (done) teach; a reference page lists every option, signature, rule
and edge case for its subject, and links the concept page for the explanation.

| Concept | Teaching page (link it, don't re-teach) |
|---|---|
| Update cycle, diff, keys | /getting-started/mental-model |
| Button name runs a method, reading fields | /guides/standard-html-reactivity |
| Controller vs state, Mount, OnConnect, Change | /reference/controller-pattern |
| Validation, field errors, flash | /reference/error-handling |
| WebSocket, HTTP, no JavaScript, PRG | /recipes/progressive-enhancement/ |
| Session groups, authenticators, `lvt:"persist"`, stores (intro) | /guides/sessions |
| Subscribe, Publish, SelfTopic, named topics, ACL | /recipes/pubsub |
| TriggerAction, Async, `.lvt.Pending`, goroutines | /recipes/server-push |
| `lvt-*` attributes and when to use each | /guides/progressive-complexity |

Reference owners: options and env vars -> `reference/configuration`; groupID and authenticators ->
`reference/authentication`; persistence schedule and stores -> `reference/session`; every `lvt-*` attribute
-> `reference/client-attributes`; Go signatures -> `reference/api` (signatures and one line each, then a
link); `Session`/`TriggerAction` contract -> `reference/server-actions`; Redis and several instances ->
`guides/scaling`.

## Rules for every page you touch
- These pages were mirrored from the library repo and never rewritten. Apply the house style: open with
  one or two sentences saying what the page lists; plain sentence-case headings of 2-6 words (H1 = the
  front-matter `title`; you may retitle, report old and new); tables and code first, prose after; detail a
  reader rarely needs goes in `<details class="more"><summary>…</summary>` or under `## Appendix`; end with
  `## Next steps` (2-4 links to pages that exist).
- Cut: anything a teaching page or another reference owner covers (one clause plus a link), tutorials and
  repeated worked examples, version archaeology ("since v0.x", "as of", "#123", "Phase N", "M1"), internal
  implementation tours, roadmap and "planned" notes, test-suite notes, emoji outside comparison tables,
  "See Also" lists that repeat the nav. Version history belongs in the changelogs.
- Keep every fact that only this page has. If you cut a fact that has no other home, report it.
- Every claim about code: verify against the source and fix what is wrong. Library:
  `$(GOWORK=off go list -m -f '{{.Dir}}' github.com/livetemplate/livetemplate)` (v0.27.1); client:
  `/home/adnaan/code/livetemplate/client` (v0.27.0). Settle each § Contradictions item that touches your
  pages and report the source line. Known corrections: `ctx.Action()` is always `""` inside `Mount`
  (mount.go:718, 975, 1268), so no page may teach `if ctx.Action() == ""`; `ClearAllFlash` exists
  (context.go:744); `.lvt.Errors` doesn't exist (`HasAnyError`, `AllErrors` do); `lvt-target`, `lvt-region`,
  `lvt-input`, `lvt-change` don't exist; the Redis session store saves JSON; `SelfTopic` is
  `lvt:user:<id>` for a signed-in user; an `Async` result reaches only the tab that clicked;
  `TriggerAction` runs on every connection in the session.
- One term per concept: "pubsub", "sync across tabs/users". Never "Tier 1/2/A/B/C" for plain HTML vs
  attributes (scaling's deployment sizes need plain names too, e.g. "one instance", "several instances").
  Call them apps.
- Anchors: other pages link into yours. Before renaming or removing a heading, run
  `grep -rn '<your-page-path>#' content` and either keep that heading's text or report the link to fix.
- Do NOT edit: `content/tinkerdown.yaml`, `e2e/`, `examples/`, `scripts/`, `content/reference/pubsub.md`
  (read it if your task takes material from it), pages outside your task. Do not commit. Other agents
  share this worktree: touch only your files.

## Checks before you report (run them on your files)
- Title Case headings, must print nothing:
  `grep -nE '^#{2,4} .*[a-z] [A-Z][a-z]+ [A-Z]' <file>` (a proper noun or Go identifier in a heading is fine
  if it's in backticks or genuinely a name; otherwise sentence case).
- Passives, keep them rare (under about 4 per 1000 words), rewrite the rest in the active voice:
  `awk '/^```/{c=!c;next} !c' <file> | grep -cE '\b(is|are|was|were|be|been)\s+(not\s+)?[a-z]+(ed|en)\b'`
- No `!` in prose, no emoji outside comparison tables, none of the banned words in VOICE.md.
- `prereview check <your files>` passes.
- `/tmp/claude-1000/-home-adnaan-code-livetemplate-docs/805e4272-818e-4354-89a8-4489df3a2e33/scratchpad/tinkerdown validate content/`
  ticks each of your pages.
- `scripts/read-length.sh --base origin/main <file>` and report before -> after.

## Report (under 400 words)
Per page: before -> after words, title changes, sections cut (-> where the reader now finds it), facts cut
with no other home, claims corrected (file:line), contradictions settled (source line), headings renamed
that other pages link to, anything unsure.
