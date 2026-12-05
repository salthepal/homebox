---
name: fork-new-feature
description: Add or change a feature in salthepal/homebox (where files go, which upstream areas it touches, tests on SQLite and Postgres, manifest/API docs, PR flow). Use for any new endpoint, page, table, background task or behavior change in the fork.
---

# Add a feature to the fork

## Before writing code
1. Read `.fork/PLAN.md` §2 (rules D1–D10; binding) and `.fork/manifest.json` (what already exists).
2. Add a task to `.fork/TASKS.md` (next free `X<n>` id, a short spec, and "Done when"). One task = one PR.
3. Branch from `origin/custom`, named `x/<id>-<slug>` (or the branch your harness assigns).

## Where code goes (D2)
| Need | Put it in |
|---|---|
| HTTP route | `backend/internal/custom/api/<feature>.go`, mounted from `api.go` `Mount`, under `/api/v1/x/...` with `userMW` |
| Business logic + DB | `backend/internal/custom/<feature>/` (repo + service). Scope every query by group ID. |
| Call into upstream Go code | an adapter in `backend/internal/custom/upstream/<pkg>.go` (existing pattern, D10; new code may call upstream directly) |
| Table | a migration (see the `fork-add-migration` skill), named `x_<name>`, no FKs to upstream tables (D3) |
| Background task / wiring | `backend/app/api/x_*.go` (`runner.AddPlugin(NewTask("x-<name>", …))`) |
| Env var | `backend/internal/custom/config/config.go`, `HBOX_X_` prefix |
| Page | `frontend/layers/custom/pages/x/<feature>/…` (route `/x/...`). Import components explicitly (no auto-import). |
| Nav entry / item tab | `layers/custom/nav.ts` / `layers/custom/item-tabs.ts` (already spread into the layout and item page) |
| UI strings | `layers/custom/locales/en.json` under `x.*` (D7) |
| API client | methods on `CustomApi` in `layers/custom/lib/api/client.ts`, snake_case types |

**Changing upstream screens or behavior** (home page, nav, logo, themes, an upstream handler): edit the upstream
file directly (D2) and add it to `.fork/PLAN.md` §4, so whoever ports an upstream fix knows it differs.
**Ask first** before adding a Go/npm dependency (D5) or running `task generate`, `task swag`,
`task typescript-types`, `task db:generate`, `task setup` or `task pr` (D6: regenerated code goes in its own commit).

## Reuse upstream UI
`BaseCard`, `BaseSectionHeader`, `components/ui/*` (shadcn), `useConfirm`, `toast` from `@/components/ui/sonner`,
`fmtDate`, `useFormatCurrency` (`@/composables/use-formatters`), `fmtCurrency` (`@/composables/utils`), and `useCustomApi()`. Check
`frontend/pages/maintenance.vue` and `components/Maintenance/*` for the house style.

## Tests (D4)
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
