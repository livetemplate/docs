# Phase 6.4 brief: CLI, client, Contributing and the site page

Plan: `docs/plans/2026-11-29-content-design.md` (read § Decisions, § Pages, § Constraints, § Tracker).
Audit evidence per page: `docs/plans/audit-2026-11-29/C-guides-cli.md` (and `A-core.md` for
`recipes/how-this-site-works` and `recipes/live-releases`). Act on every item for your pages.
Writing rules: `CLAUDE.md`, `VOICE.md`, `docs/plans/2026-11-28-docs-native-rewrite.md` § Decisions,
`~/.claude/skills/learned-writing/SKILL.md`, `~/.claude/skills/learned-docs-plans-and-product-docs/SKILL.md`.
Finished examples of the style: `content/guides/sessions.md` (concept page),
`content/reference/server-actions.md` (lookup page).

## Rules for every page you touch
- These pages were mirrored from other repos and never rewritten. Apply the house style: open with one or
  two sentences saying what the reader gets; plain sentence-case headings of 2-6 words (H1 = the
  front-matter `title`; you may retitle, report old and new); commands and code first, prose after; rare
  detail in `<details class="more"><summary>…</summary>` or under `## Appendix`; end with `## Next steps`
  (2-4 links to pages that exist).
- The reader is an app developer. Cut what only a maintainer needs (release runbooks, npm OIDC, GoReleaser,
  version sync, CI internals): the repos' own CONTRIBUTING files hold it. Cut version archaeology ("since
  v0.x", "#123", "Phase N"), roadmap notes, internal tours, emoji outside comparison tables, "See Also"
  lists that repeat the nav.
- Anything a concept or reference page owns gets one clause and a link. Owners: `lvt-*` attributes ->
  `/reference/client-attributes` and `/guides/progressive-complexity`; forms and actions ->
  `/guides/standard-html-reactivity`; sessions and auth -> `/guides/sessions`, `/reference/authentication`;
  pubsub -> `/recipes/pubsub`; server push -> `/recipes/server-push`; uploads -> `/reference/uploads`.
- Keep every fact only this page has; report any fact you cut that has no other home.
- Verify every claim about code and fix what is wrong. Sources: lvt CLI `/home/adnaan/code/livetemplate/lvt`
  (v0.3.2); client `/home/adnaan/code/livetemplate/client` (v0.27.0); library
  `~/go/pkg/mod/github.com/livetemplate/livetemplate@v0.27.1`. Known: `lvt-click`, `lvt-submit`,
  `lvt-input`, `lvt-change`, `lvt-data-*` are gone from the client; no page may teach them.
- When you merge page X into Y: move the facts Y lacks, then `git rm` X, and report "X -> Y#anchor".
- One term per concept. Never "Tier 1/2". Call them apps.
- Anchors: run `grep -rn '<your-page-path>#' content` before renaming a heading that other pages link.
- Do NOT edit: `content/tinkerdown.yaml`, `e2e/`, `examples/`, `scripts/`, `cmd/`, the changelog pages,
  pages outside your task. Do not commit. Other agents share this worktree: touch only your files.

## Checks before you report (run them on your files)
- Title Case headings, must print nothing: `grep -nE '^#{2,4} .*[a-z] [A-Z][a-z]+ [A-Z]' <file>`
- Passives, keep them rare and rewrite the rest in the active voice:
  `awk '/^```/{c=!c;next} !c' <file> | grep -cE '\b(is|are|was|were|be|been)\s+(not\s+)?[a-z]+(ed|en)\b'`
- No `!` in prose, no emoji outside comparison tables, none of the banned words in VOICE.md.
- `prereview check <your files>` passes.
- `/tmp/claude-1000/-home-adnaan-code-livetemplate-docs/805e4272-818e-4354-89a8-4489df3a2e33/scratchpad/tinkerdown validate content/`
  ticks each of your pages (the run may fail overall on the nav while pages are being removed).
- Skip the Go test suites.

## Report (under 350 words)
Per page: before -> after words, title changes, merges (X -> Y#anchor) and the redirect needed, sections
cut (-> where the reader finds it now), facts cut with no other home, claims corrected (file:line), links
elsewhere in `content/` that now break (`grep -rn`), anything unsure.
