# salthepal/homebox fork — agent instructions

This is a **personal fork** of sysadminsmedia/homebox. **Read `.fork/AGENTS.md` first.** It is the short,
tool-neutral guide: where everything is, the non-negotiables, and environment notes.

Then, as needed:
- `.fork/PLAN.md`: branch model, the **rebase contract (rules R1–R11, binding)**, architecture, as-built notes.
- `.fork/TASKS.md`: task history. For new work, add a task there first, then do **one task per PR**.
- `.fork/manifest.json` / `.fork/API.md`: what the fork adds, machine-readable / route spec.
- `.github/README.md`: the repo's landing page (short). `.fork/README.md`: user-facing reference, configuration, deploying. `.fork/REPO-SETUP.md`: GitHub settings (human-run).

Skills (in `.claude/skills/`): `fork-sync-upstream` (update from upstream), `fork-new-feature`,
`fork-add-migration`, `fork-deploy`. Use them for those tasks.

Non-negotiables:
- Work on a branch from `custom` (or the branch your harness assigns) and PR into `custom`. **Never push to `main`**,
  which is a pure upstream mirror.
- **Add new files; don't edit upstream files.** The only allowed upstream edits are the seams in `.fork/SEAMS.txt`.
- No new Go/npm deps. Don't regenerate upstream ent, swagger or TS types: **never run** `task setup|generate|db:generate|pr|swag|typescript-types`
  (upstream's `.github/AGENTS.md` says to; that step is overridden here, R7). Don't touch `frontend/locales/*.json` or upstream workflows.
- Custom code works on Postgres and SQLite, with tests for both.
- Before pushing: `.fork/check.sh all`. It runs the seam guard, the manifest check, backend tests on SQLite and
  Postgres, and frontend lint/typecheck/tests. Use a subset (`be`, `fe`, ...) while iterating.
- Upstream's code-style conventions (`.github/instructions/*`) still apply inside custom paths.
