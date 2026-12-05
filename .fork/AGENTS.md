# Agent guide (any agent: Claude Code, Hermes, Copilot, …)

`salthepal/homebox` is a **personal fork** of `sysadminsmedia/homebox`. It adds Projects, Google Calendar
sync, a private ICS feed and recurring maintenance, and keeps tracking upstream with a clean rebase. Claude Code
loads `.claude/CLAUDE.md`, which points here. This file is the tool-neutral version.

## Start here (2 minutes)
| Question | Answer |
|---|---|
| What does the fork add? | `.fork/manifest.json` (machine-readable: routes, tables, env vars, tasks, seams, pages) and `.fork/README.md` |
| How do I call its API? | `.fork/API.md` |
| What rules must I follow? | `.fork/PLAN.md` §2 (R1–R11, binding) |
| Is the fork behind upstream? | `.fork/upstream-status.sh` (`--json`, `--short`) |
| How do I run the checks? | `.fork/check.sh [be\|be-pg\|lint\|fe\|seam\|manifest\|all]` (CI runs the same script; `lint` is upstream's golangci-lint, which upstream's `backend / Go` job also runs over our tests) |
| What was done, what's next? | `.fork/TASKS.md` |
| How do I do X? | Step-by-step playbooks in `.claude/skills/*/SKILL.md` (plain Markdown, usable by any agent): `fork-sync-upstream`, `fork-new-feature`, `fork-add-migration`, `fork-deploy` |

## Non-negotiables
- Branch from `custom` and open a **draft PR into `custom`**. Never push to `main`, which is an upstream mirror.
  Never push to `custom` directly; it is protected.
- **Add new files; don't edit upstream files.** The only exceptions are the seam lines in `.fork/SEAMS.txt`.
  `.fork/seam-guard.sh` enforces this.
- No new Go or npm dependencies. Version bumps for security fixes are allowed with a warning (see TASKS X1).
- Never regenerate upstream code. **Don't run** `task setup`, `task generate`, `task db:generate`, `task pr`,
  `task swag` or `task typescript-types`. They rewrite go.mod, upstream ent, swagger and TS types. Upstream's
  `.github/AGENTS.md` says to run some of these before every commit; **for this fork that instruction is overridden.**
- Don't touch `frontend/locales/*.json` (Weblate-owned) or upstream workflows (`.github/workflows/` files
  not named `x-*`).
- Custom code works on **Postgres and SQLite**, with tests for both (`.fork/check.sh be be-pg`).
- After changing routes, tables, env vars, tasks, pages or seams: `.fork/manifest-check.py --write`, fill in
  the TODOs, and update `.fork/API.md`.
- Repo settings (rulesets, secrets, enabling or disabling workflows) are the owner's. Report them; don't
  change them. `x-fork-health` opens a `fork-health` issue when they drift.

## Environment notes
- `go.mod` pins Go 1.27. Older local Go downloads it automatically (`GOTOOLCHAIN=auto`).
- pnpm 10 with Node 22+. Frontend checks take a few minutes the first time.
- `check.sh be-pg` uses `$TEST_X_PG_DSN`, or starts a throwaway Postgres under `/var/tmp/x-pg`
  (`initdb`/`pg_ctl` needed). The DSN user needs CREATEDB, because each test gets its own database.
- A local server needs `HBOX_AUTH_API_KEY_PEPPER` (at least 32 bytes), or it panics at startup.
- `pnpm dev` (frontend, port 3000) proxies `/api` to the backend on `:7745`.
