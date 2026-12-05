#!/usr/bin/env bash
# SessionStart hook: gets a fresh (cloud) session ready for fork work and prints where things stand.
# Idempotent and quick: slow steps run in the background, and nothing here changes tracked files.
set -uo pipefail
cd "${CLAUDE_PROJECT_DIR:-$(git rev-parse --show-toplevel)}" || exit 0
log=/tmp/x-session-start.log

# Warm the Go 1.27 toolchain (go.mod pins it; GOTOOLCHAIN=auto downloads it) and the module cache,
# and install the frontend dependencies, without blocking the session.
if [ "${CLAUDE_CODE_REMOTE:-}" = true ] || [ ! -d frontend/node_modules ]; then
  ( (cd backend && go mod download) >"$log" 2>&1
    command -v pnpm >/dev/null && (cd frontend && pnpm install --frozen-lockfile) >>"$log" 2>&1 ) >/dev/null 2>&1 &
fi

echo "Homebox (salthepal/homebox, split from upstream at v0.27.1). Start with .claude/CLAUDE.md; checks: .fork/check.sh; API: .fork/API.md; surfaces: .fork/manifest.json."
timeout 20 .fork/upstream-status.sh --short 2>/dev/null || echo "(upstream status unavailable offline; run .fork/upstream-status.sh later)"
exit 0
