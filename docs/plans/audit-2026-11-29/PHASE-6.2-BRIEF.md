# Phase 6.2 brief: recipes, UI patterns and apps

Plan: `docs/plans/2026-11-29-content-design.md` (read § Decisions, § Concept owners, § Pages, § Constraints).
Audit evidence per page: `docs/plans/audit-2026-11-29/{A-core,B-apps-patterns}.md`. Each page's entry lists
its repeated concepts, side quests and meta. Act on every item for your pages.
Writing rules: `CLAUDE.md`, `VOICE.md`, `docs/plans/2026-11-28-docs-native-rewrite.md` § Decisions,
`~/.claude/skills/learned-writing/SKILL.md`, `~/.claude/skills/learned-docs-plans-and-product-docs/SKILL.md`.
Finished examples: `content/recipes/pubsub.md`, `content/guides/sessions.md`, `content/recipes/apps/seat-picker.md`.

## Concept owners (done in Phase 6.1). A recipe, pattern or app page explains none of these: one clause and a link.

| Concept | Owner |
|---|---|
| Update cycle, diff, keys | /getting-started/mental-model |
| Button name runs a method, reading fields | /guides/standard-html-reactivity |
| Controller vs state, Mount, OnConnect | /reference/controller-pattern |
| Validation, field errors, flash | /reference/error-handling |
| WebSocket, HTTP, no JavaScript, PRG | /recipes/progressive-enhancement/ |
| Session groups, authenticators, `lvt:"persist"` | /guides/sessions |
| Subscribe, Publish, SelfTopic, named topics, ACL | /recipes/pubsub |
| TriggerAction, Async, `.lvt.Pending`, goroutines | /recipes/server-push |
| `lvt-*` attributes and when to use each | /guides/progressive-complexity |
| Scaling, Redis | /guides/scaling |

## Rules for every page you touch
- These pages already have the M1 shape. This phase removes what doesn't belong: concepts an owner explains,
  side quests, and meta (site internals, `cmd/site`, tinkerdown, test names, e2e notes, version archaeology
  such as "since v0.x" or "#123", phase or roadmap labels, bug histories). Keep what is specific to the
  page's own demo.
- A UI pattern page keeps its skeleton: Template / Handler & state / When to use / Next steps.
- Merging page X into Y: Y keeps one idea, shows both demos (embeds) if both still teach something, and
  takes any fact Y lacks. Then `git rm` X. Report "X -> Y#anchor". A merged page is not two pages glued.
- Next steps: 2-4 links to pages that exist. Don't link back to an owner the page already linked in its body.
- Every claim about code: verify against the source. Library:
  `$(GOWORK=off go list -m -f '{{.Dir}}' github.com/livetemplate/livetemplate)`; client:
  `/home/adnaan/code/livetemplate/client`; examples: `examples/`. Known corrections from Phase 6.1:
  `ctx.Action()` is always `""` inside `Mount` (the guards are gone from `examples/patterns`);
  an `Async` result reaches only the tab that clicked; `TriggerAction` runs on every connection in the
  session; a form resets itself on success unless it has `lvt-form:preserve`; `.lvt.Errors` doesn't exist.
- Code includes (`include="..." lines="a-b"` or `region=`): after any edit, check the range still shows
  whole functions. Prefer `region=`. `examples/patterns/handlers_{search,loading,navigation}.go` changed
  today, so re-check line ranges into them.
- One term per concept: "pubsub", "sync across tabs/users". Never "Tier 1/2/A/B/C". Call them apps.
- Heading rule: plain, 2-6 words, sentence case, names what the reader sees or does.
- Do NOT edit: `content/tinkerdown.yaml`, `e2e/`, `examples/**/*.go`, `examples/**/*_test.go`,
  `examples/patterns/data.go`, pages outside your task. You MAY fix a wrong sentence in a `.tmpl` under
  `examples/` if a page's demo shows it; report it. Do not commit. Other agents share this worktree:
  touch only your files.

## Checks before you report (run them)
- `scripts/voice-check.sh` exits 0.
- `prereview check <your files>` passes.
- `/tmp/claude-1000/-home-adnaan-code-livetemplate-docs/805e4272-818e-4354-89a8-4489df3a2e33/scratchpad/tinkerdown validate content/`
  shows a tick for each of your pages (the run may fail overall on the nav while pages are being removed).

## Report (under 350 words)
Per page: what you cut (concept -> owner link), merges done (X -> Y#anchor) with the redirect needed, title
changes, claims verified or corrected (file:line), links from other pages that now break, anything unsure.
