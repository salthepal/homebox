#!/usr/bin/env bash
# The fork's checks in one place. CI (x-ci, x-rebase) and agents call this script, so local
# and CI checks cannot drift apart.
#
# Usage: .fork/check.sh [be|be-pg|lint|fe|seam|manifest|all]...   (default: all)
#
#   be        go build, go vet, every test under internal/custom, and the TestCustom* tests in app/api (SQLite)
#   be-pg     the same tests against Postgres (TEST_X_DB=postgres). Uses $TEST_X_PG_DSN, or starts a
#             throwaway local Postgres under /var/tmp/x-pg if nothing listens on :5432 (needs initdb/pg_ctl).
#   lint      golangci-lint with upstream's backend/.golangci.yml over the whole backend, exactly as
#             upstream's "backend / Go" job does (it lints our test files too). Uses $GOLANGCI_LINT, or
#             golangci-lint on PATH, or builds the latest one with the repo's Go into ~/.cache/x-golangci.
#   fe        pnpm install --frozen-lockfile, lint:ci, typecheck, and the layer's unit tests
#   seam      .fork/seam-guard.sh (rebase contract)
#   manifest  .fork/manifest-check.py (manifest.json and API.md match the code)
#
# Env: X_CHECK_SKIP_INSTALL=1 skips pnpm install. GO_TEST_FLAGS adds flags to every go test (e.g. -race).
set -euo pipefail
cd "$(git rev-parse --show-toplevel)"
ROOT=$PWD

say() { printf '\n\033[1m==> %s\033[0m\n' "$*"; }
ok=()

be_tests() { # $@ = extra go test flags
  (cd backend
    # shellcheck disable=SC2086
    go test -count=1 ${GO_TEST_FLAGS:-} "$@" ./internal/custom/...
    # The -run filter applies only to app/api, where upstream's own tests also live.
    # shellcheck disable=SC2086
    go test -count=1 ${GO_TEST_FLAGS:-} "$@" -run '^TestCustom' ./app/api/)
}

check_be() {
  say "backend: build + vet"
  (cd backend && go build ./... && go vet ./internal/custom/... ./app/api/)
  say "backend: tests (SQLite)"
  be_tests
  ok+=(be)
}

local_pg() {
  # Starts a throwaway Postgres if none is listening. Prints the DSN to use.
  if pg_isready -q -h localhost -p 5432 2>/dev/null; then
    echo "${TEST_X_PG_DSN:-postgres://postgres:pg@localhost:5432/postgres?sslmode=disable}"; return
  fi
  local bin; bin=$(ls -d /usr/lib/postgresql/*/bin 2>/dev/null | sort -V | tail -1)
  [ -n "$bin" ] || { echo "be-pg: no Postgres on :5432 and no initdb found; set TEST_X_PG_DSN" >&2; return 1; }
  local data=/var/tmp/x-pg run=(); [ "$(id -u)" = 0 ] && run=(runuser -u postgres --)
  if [ ! -d "$data" ]; then
    mkdir -p "$data"; [ "$(id -u)" = 0 ] && chown postgres "$data"
    "${run[@]}" "$bin/initdb" -D "$data" -U postgres --auth=trust >/dev/null
  fi
  "${run[@]}" "$bin/pg_ctl" -D "$data" -l "$data/log" -o "-p 5432 -k /tmp" -w start >/dev/null
  echo "postgres://postgres@localhost:5432/postgres?sslmode=disable"
}

check_be_pg() {
  say "backend: tests (Postgres)"
  local dsn="${TEST_X_PG_DSN:-}"
  [ -n "$dsn" ] || dsn=$(local_pg)
  TEST_X_DB=postgres TEST_X_PG_DSN="$dsn" be_tests -p 1
  ok+=(be-pg)
}

check_fe() {
  say "frontend: install, lint, typecheck, layer tests"
  (cd frontend
    [ "${X_CHECK_SKIP_INSTALL:-}" = 1 ] || pnpm install --frozen-lockfile
    pnpm run lint:ci
    pnpm run typecheck
    pnpm exec vitest --run --config layers/custom/vitest.config.ts)
  ok+=(fe)
}

golangci() {
  # A golangci-lint built with a Go older than go.mod's refuses to run; build a matching one then.
  local bin="${GOLANGCI_LINT:-$(command -v golangci-lint || true)}"
  if [ -z "$bin" ] || ! (cd backend && "$bin" config verify >/dev/null 2>&1); then
    local gobin="$HOME/.cache/x-golangci"
    bin="$gobin/golangci-lint"
    if ! { [ -x "$bin" ] && (cd backend && "$bin" config verify >/dev/null 2>&1); }; then
      echo "lint: building golangci-lint with $(cd backend && go env GOVERSION) into $gobin" >&2
      (cd /tmp && GOTOOLCHAIN="$(cd "$ROOT/backend" && go env GOVERSION)" GOBIN="$gobin" \
        go install github.com/golangci/golangci-lint/v2/cmd/golangci-lint@latest)
    fi
  fi
  echo "$bin"
}

check_lint() {
  say "backend: golangci-lint (upstream config)"
  local bin; bin=$(golangci)
  (cd backend && "$bin" run --timeout=6m ./...)
  ok+=(lint)
}

check_seam() { say "seam guard"; "$ROOT/.fork/seam-guard.sh"; ok+=(seam); }
check_manifest() { say "manifest"; "$ROOT/.fork/manifest-check.py"; ok+=(manifest); }

targets=("$@"); [ ${#targets[@]} -gt 0 ] || targets=(all)
for t in "${targets[@]}"; do
  case "$t" in
    be) check_be ;;
    be-pg) check_be_pg ;;
    fe) check_fe ;;
    lint) check_lint ;;
    seam) check_seam ;;
    manifest) check_manifest ;;
    all) check_seam; check_manifest; check_be; check_lint; check_be_pg; check_fe ;;
    -h|--help) sed -n '2,17p' "$0"; exit 0 ;;
    *) echo "unknown target: $t (be|be-pg|lint|fe|seam|manifest|all)"; exit 2 ;;
  esac
done
say "passed: ${ok[*]}"
