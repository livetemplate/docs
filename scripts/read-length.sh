#!/usr/bin/env bash
# read-length.sh — words on a page's read path: what a reader meets without
# opening anything. Front matter, fenced code, HTML tag lines, <details>
# accordions and everything from "## Appendix" on are left out.
#
#   scripts/read-length.sh content/getting-started/*.md
#   scripts/read-length.sh --base docs-native-plan content/getting-started/*.md
#
# With --base, each file is also measured at that git ref, and the change is
# printed. The docs-native rewrite targets a 40% cut per page.
set -euo pipefail

base=""
if [ "${1:-}" = "--base" ]; then base="$2"; shift 2; fi

count() {
  awk '
    NR == 1 && /^---/ { fm = 1; next }
    fm && /^---/      { fm = 0; next }
    fm                { next }
    /^```/            { code = !code; next }
    code              { next }
    /^## Appendix/    { exit }
    /<details/        { det++ }
    /<\/details>/     { det--; next }
    det > 0           { next }
    /^[[:space:]]*</  { next }
    { n += NF }
    END { print n + 0 }
  '
}

total_now=0; total_base=0
for f in "$@"; do
  now=$(count < "$f")
  total_now=$((total_now + now))
  if [ -n "$base" ]; then
    # A page that is new since $base has no earlier version to measure.
    was=$(git show "$base:$f" 2>/dev/null | count) || was=0
    total_base=$((total_base + was))
    if [ "$was" -gt 0 ]; then pct=$(( (now - was) * 100 / was )); else pct=0; fi
    printf '%-55s %5d -> %5d  (%+d%%)\n' "$f" "$was" "$now" "$pct"
  else
    printf '%-55s %5d\n' "$f" "$now"
  fi
done
if [ -n "$base" ] && [ "$total_base" -gt 0 ]; then
  printf '%-55s %5d -> %5d  (%+d%%)\n' "total" "$total_base" "$total_now" $(( (total_now - total_base) * 100 / total_base ))
fi
