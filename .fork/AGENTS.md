# Agent guide (any agent: Claude Code, Hermes, Copilot, …)

`salthepal/homebox` is a personal Homebox that **split from `sysadminsmedia/homebox`** on 2026-12-05 (at upstream
`4d19c9e`, just after v0.27.1). It adds Projects, Google Calendar sync, a private ICS feed, recurring maintenance and a
house dashboard. It no longer rebases onto upstream; upstream fixes are reviewed and ported by hand. Claude Code loads
`.claude/CLAUDE.md`, which points here. This file is the tool-neutral version.

## Start here (2 minutes)
| Question | Answer |
|---|---|
| What does it add over upstream? | `.fork/manifest.json` (machine-readable: routes, tables, env vars, tasks, pages) and `.fork/README.md` |
| How do I call its API? | `.fork/API.md` |
| What rules must I follow? | `.fork/PLAN.md` §2 (D1–D10, binding) |
| Which upstream files were changed? | `.fork/PLAN.md` §4 |
| Anything new upstream to port? | `.fork/upstream-status.sh` (`--json`, `--short`); log in `.fork/UPSTREAM-PORTS.md` |
| How do I run the checks? | `.fork/check.sh [be\|be-pg\|lint\|fe\|manifest\|all]` (CI runs the same script) |
| What was done, what's next? | `.fork/TASKS.md` |
| How do I do X? | Playbooks in `.claude/skills/*/SKILL.md` (plain Markdown, usable by any agent): `fork-new-feature`, `fork-add-migration`, `fork-port-upstream`, `fork-deploy` |

## Non-negotiables
- Branch from `custom` and open a **draft PR into `custom`**. Never push to `main` (a read-only mirror of upstream,
  kept for porting fixes) and never push or force-push `custom` directly; it is what gets deployed.
- Upstream files may be edited (D2), but fork features stay in `backend/internal/custom/` and `frontend/layers/custom/`,
  and every upstream file you change goes in PLAN §4.
- **Ask first** before adding a Go or npm dependency (D5), changing an upstream database table (D3), or running a
  code generator (`task generate|db:generate|swag|typescript-types|setup|pr`, D6). Generated code goes in its own commit.
- Custom tables keep the `x_` prefix and the separate `x_goose_db_version` table; migrations in both dialects.
- Code works on **Postgres and SQLite**, with tests for both (`.fork/check.sh be be-pg`).
- After changing routes, tables, env vars, tasks or pages: `.fork/manifest-check.py --write`, fill in the TODOs, and
  update `.fork/API.md`.
- Repo settings (rulesets, secrets, enabling or disabling workflows) are the owner's. Report them; don't change them.
  Upstream's publishing workflows must stay disabled in the Actions UI (the `main` mirror still has them).

## Environment notes
- `go.mod` pins Go 1.27. Older local Go downloads it automatically (`GOTOOLCHAIN=auto`).
- pnpm 10 with Node 22+. Frontend checks take a few minutes the first time.
- `check.sh be-pg` uses `$TEST_X_PG_DSN`, or starts a throwaway Postgres under `/var/tmp/x-pg`
  (`initdb`/`pg_ctl` needed). The DSN user needs CREATEDB, because each test gets its own database.
- A local server needs `HBOX_AUTH_API_KEY_PEPPER` (at least 32 bytes), or it panics at startup.
- `pnpm dev` (frontend, port 3000) proxies `/api` to the backend on `:7745`.
