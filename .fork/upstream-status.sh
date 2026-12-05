#!/usr/bin/env bash
# Upstream watch (TASKS S1). The fork split from sysadminsmedia/homebox at .fork/UPSTREAM's fork_point
# and no longer rebases. This lists upstream commits since the last review (`reviewed`), flagging the
# ones that look like security or bug fixes, so they can be ported by hand (skill fork-port-upstream).
# Read-only: fetches into refs/x-upstream/main, never touches branches.
#
# Usage: .fork/upstream-status.sh [--short|--json]
set -euo pipefail
cd "$(git rev-parse --show-toplevel)"
mode="${1:-}"
URL=https://github.com/sysadminsmedia/homebox

val() { sed -n "s/^$1=//p" .fork/UPSTREAM; }
fork_point=$(val fork_point)
reviewed=$(val reviewed)

git fetch -q --no-tags "$URL" "+main:refs/x-upstream/main" 2>/dev/null || { echo "upstream-status: fetch of $URL failed"; exit 2; }
up=refs/x-upstream/main
git cat-file -e "$reviewed^{commit}" 2>/dev/null || git fetch -q --no-tags "$URL" "$reviewed" 2>/dev/null || true

new=$(git rev-list --count "$reviewed..$up" 2>/dev/null || echo "?")
FIX_RE='(^|[^a-z])(security|cve|ghsa|vuln|xss|csrf|ssrf|injection|traversal|auth|fix|bump)'
fixes=$(git log --format='%h %s' "$reviewed..$up" 2>/dev/null | grep -Ei "$FIX_RE" || true)
nfix=$(printf '%s' "$fixes" | grep -c . || true)
tag=$(git ls-remote --tags --refs "$URL" 2>/dev/null | awk '{sub("refs/tags/","",$2); print $2}' | grep -E '^v[0-9]' | grep -v -- '-rc' | sort -V | tail -1 || true)

if [ "$mode" = --json ]; then
  j() { printf '%s' "$1" | python3 -c 'import json,sys; print(json.dumps([l for l in sys.stdin.read().splitlines() if l]))'; }
  cat <<JSON
{"fork_point":"${fork_point:0:7}","reviewed":"${reviewed:0:7}","upstream_head":"$(git rev-parse --short "$up")",
 "latest_tag":"$tag","new_since_review":$new,"likely_fixes":$(j "$fixes")}
JSON
  exit 0
fi

echo "upstream (split at ${fork_point:0:7}): $new new commit(s) since last review ${reviewed:0:7}, $nfix look like fixes; latest release $tag"
[ "$mode" = --short ] && exit 0
[ "$new" = 0 ] && exit 0
echo; echo "New upstream commits (* = looks like a fix):"
git log --format='%h %s' "$reviewed..$up" | while read -r line; do
  if printf '%s' "$line" | grep -Eqi "$FIX_RE"; then echo "  * $line"; else echo "    $line"; fi
done | head -60
echo; echo "Next: skill fork-port-upstream (.claude/skills/fork-port-upstream/SKILL.md)."
