# salthepal/homebox — agent instructions

A personal Homebox that **split from sysadminsmedia/homebox** on 2026-12-05 and no longer rebases onto it.
**Read `.fork/AGENTS.md` first.** It is the short, tool-neutral guide: where everything is, the non-negotiables, and
environment notes.

Then, as needed:
- `.fork/PLAN.md`: branch model, the **rules (D1–D10, binding)**, upstream files the fork changed (§4), as-built notes.
- `.fork/TASKS.md`: task history. For new work, add a task there first, then do **one task per PR**.
- `.fork/manifest.json` / `.fork/API.md`: what the fork adds, machine-readable / route spec.
- `.fork/UPSTREAM` / `.fork/UPSTREAM-PORTS.md`: the split point, the last upstream review, and what was ported.
- `.github/README.md`: the repo's landing page (short). `.fork/README.md`: user-facing reference, configuration, deploying. `.fork/REPO-SETUP.md`: GitHub settings (human-run).

Skills (in `.claude/skills/`): `fork-new-feature`, `fork-add-migration`, `fork-port-upstream` (review and port upstream
fixes), `fork-deploy`. Use them for those tasks.

Non-negotiables:
- Work on a branch from `custom` (or the branch your harness assigns) and PR into `custom`. **Never push to `main`**,
  which is a read-only mirror of upstream for porting fixes, and never force-push `custom`.
- Upstream files may be edited; list each one you change in `.fork/PLAN.md` §4. Fork features stay in the custom paths.
- Ask before adding Go/npm deps, changing upstream DB tables, or running code generators
  (`task setup|generate|db:generate|pr|swag|typescript-types`); generated code goes in its own commit. Upstream's
  `.github/AGENTS.md` says to run some of these before every commit; that doesn't apply here.
- Code works on Postgres and SQLite, with tests for both.
- Before pushing: `.fork/check.sh all`. It runs the manifest check, backend tests on SQLite and Postgres, and frontend
  lint/typecheck/tests. Use a subset (`be`, `fe`, ...) while iterating.
- Upstream's code-style conventions (`.github/instructions/*`) still apply.
