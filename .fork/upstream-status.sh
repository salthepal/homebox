#!/usr/bin/env bash
# Upstream drift report: how far the fork is behind sysadminsmedia/homebox, and which incoming
# upstream changes are likely to hit the fork (seams, ent schema, migrations, packages our adapters use).
# Read-only: fetches into FETCH_HEAD-style refs under refs/x-upstream/, never touches branches.
#
# Usage: .fork/upstream-status.sh [--short|--json]
set -euo pipefail
cd "$(git rev-parse --show-toplevel)"
mode="${1:-}"
URL=https://github.com/sysadminsmedia/homebox

git fetch -q --no-tags "$URL" "+main:refs/x-upstream/main" 2>/dev/null || { echo "upstream-status: fetch of $URL failed"; exit 2; }
git fetch -q --no-tags origin "+main:refs/remotes/origin/main" "+custom:refs/remotes/origin/custom" 2>/dev/null || true

up=refs/x-upstream/main
mirror=$(git rev-parse -q --verify origin/main || true)
custom=$(git rev-parse -q --verify origin/custom || git rev-parse HEAD)
base=$(git merge-base "$custom" "$up")
behind=$(git rev-list --count "$base..$up")
mirror_behind=$([ -n "$mirror" ] && git rev-list --count "$mirror..$up" || echo "?")
ours=$(git rev-list --count "$base..$custom")
tag=$(git ls-remote --tags --refs "$URL" 2>/dev/null | awk '{sub("refs/tags/","",$2); print $2}' | grep -E '^v[0-9]' | grep -v -- '-rc' | sort -V | tail -1 || true)
up_date=$(git log -1 --format=%cs "$up")

# Paths whose upstream changes need attention, by risk.
mapfile -t seams < <(grep -v '^\s*#' .fork/SEAMS.txt | sed '/^\s*$/d')
adapter_pkgs=$(grep -ho '"github.com/sysadminsmedia/homebox/backend/internal/[^"]*"' \
  backend/internal/custom/upstream/*.go backend/app/api/x_*.go backend/internal/custom/xtest/*.go 2>/dev/null |
  tr -d '"' | sed 's#github.com/sysadminsmedia/homebox/##' | grep -v '/custom' | sort -u)
hits() { git diff --name-only "$base..$up" -- "$@" 2>/dev/null | sort -u; }
seam_hits=$(hits "${seams[@]}")
schema_hits=$(hits backend/internal/data/ent/schema backend/internal/data/migrations)
adapter_hits=$(hits $adapter_pkgs)
dep_hits=$(hits backend/go.mod frontend/package.json frontend/pnpm-lock.yaml)
layer_hits=$(hits frontend/nuxt.config.ts frontend/plugins/i18n.ts frontend/composables/use-api.ts frontend/lib/requests)

if [ "$mode" = --json ]; then
  j() { printf '%s' "$1" | python3 -c 'import json,sys; print(json.dumps([l for l in sys.stdin.read().splitlines() if l]))'; }
  cat <<EOF
{"upstream_head":"$(git rev-parse --short "$up")","upstream_date":"$up_date","latest_tag":"$tag",
 "behind":$behind,"mirror_behind":"$mirror_behind","custom_commits":$ours,
 "seams":$(j "$seam_hits"),"schema_or_migrations":$(j "$schema_hits"),"adapter_packages":$(j "$adapter_hits"),
 "dependency_manifests":$(j "$dep_hits"),"frontend_layer_hooks":$(j "$layer_hits")}
EOF
  exit 0
fi

echo "upstream: $(git rev-parse --short "$up") ($up_date), latest release $tag"
echo "custom is $behind commit(s) behind upstream (mirror main is $mirror_behind behind), with $ours fork commit(s) on top"
[ "$mode" = --short ] && exit 0
[ "$behind" -eq 0 ] && { echo "Nothing to rebase."; exit 0; }

section() { [ -n "$2" ] && { echo; echo "$1"; printf '%s\n' "$2" | sed 's/^/  /'; }; return 0; }
echo; echo "Incoming upstream commits:"; git log --oneline "$base..$up" | sed 's/^/  /' | head -40
section "SEAM files changed upstream (expect a rebase conflict, re-apply the spread/call):" "$seam_hits"
section "Upstream ent schema / migrations changed (check R2-R4, adapter queries):" "$schema_hits"
section "Packages our adapters import changed (compile errors land in internal/custom/upstream):" "$adapter_hits"
section "Dependency manifests changed (take upstream's side, then re-check Dependabot):" "$dep_hits"
section "Frontend files the layer relies on changed (i18n plugin, API client):" "$layer_hits"
echo; echo "Next: follow the fork-sync-upstream skill (.claude/skills/fork-sync-upstream/SKILL.md)."
