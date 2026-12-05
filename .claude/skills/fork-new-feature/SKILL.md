---
name: fork-new-feature
description: Add or change a custom feature in the salthepal/homebox fork without breaking the rebase contract (where files go, seams, tests on SQLite and Postgres, manifest/API docs, PR flow). Use for any new endpoint, page, table, background task or behavior change in the fork.
---

# Add a feature to the fork

## Before writing code
1. Read `.fork/PLAN.md` §2 (rules R1–R11; binding) and `.fork/manifest.json` (what already exists).
2. Add a task to `.fork/TASKS.md` (next free `X<n>` id, a short spec, and "Done when"). One task = one PR.
3. Branch from `origin/custom`, named `x/<id>-<slug>` (or the branch your harness assigns).

## Where code goes (R1, R5)
| Need | Put it in |
|---|---|
| HTTP route | `backend/internal/custom/api/<feature>.go`, mounted from `api.go` `Mount`, under `/api/v1/x/...` with `userMW` |
| Business logic + DB | `backend/internal/custom/<feature>/` (repo + service). Scope every query by group ID. |
| Call into upstream Go code | an adapter in `backend/internal/custom/upstream/<pkg>.go` (R10) |
| Table | a migration (see the `fork-add-migration` skill), named `x_<name>`, no FKs to upstream tables (R4) |
| Background task / wiring | `backend/app/api/x_*.go` (`runner.AddPlugin(NewTask("x-<name>", …))`) |
| Env var | `backend/internal/custom/config/config.go`, `HBOX_X_` prefix |
| Page | `frontend/layers/custom/pages/x/<feature>/…` (route `/x/...`). Import components explicitly (no auto-import). |
| Nav entry / item tab | `layers/custom/nav.ts` / `layers/custom/item-tabs.ts` (the seams already spread these) |
| UI strings | `layers/custom/locales/en.json` under `x.*` (never `frontend/locales/*`, R8) |
| API client | methods on `CustomApi` in `layers/custom/lib/api/client.ts`, snake_case types |

**Never:** edit upstream files (only the lines listed in `.fork/SEAMS.txt`; a new seam needs the
owner's OK); add Go/npm dependencies (R6); run `task generate`, `task swag`, `task typescript-types`,
`task setup` or `task pr` (they regenerate upstream files).

## Reuse upstream UI
`BaseCard`, `BaseSectionHeader`, `components/ui/*` (shadcn), `useConfirm`, `toast` from `@/components/ui/sonner`,
`fmtDate`, `useFormatCurrency` (`@/composables/use-formatters`), `fmtCurrency` (`@/composables/utils`), and `useCustomApi()`. Check
`frontend/pages/maintenance.vue` and `components/Maintenance/*` for the house style.

## Tests (R11)
- `internal/custom/...` tests: any name. Use `xtest.Open(t)`, `xtest.UpstreamMigrate(t, d)`, and `migrations.Run`.
- Tests in `backend/app/api/x_*_test.go` **must** be named `TestCustom*`, or CI skips them.
- Cover cross-group isolation (another group's ID → 404) for every new route.

## Finish
```bash
.fork/manifest-check.py --write   # then replace every "TODO" in .fork/manifest.json
# add a "### METHOD /path" section per new route to .fork/API.md
.fork/check.sh all
```
Tick the task in `TASKS.md` with a short **Status** note, open a **draft PR into `custom`** titled
`x(<area>): <summary> [<id>]`, and mention any migration (the owner backs up Postgres before deploying).
