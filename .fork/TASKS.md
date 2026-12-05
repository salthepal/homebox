# Task list and history

> **Status (2026-12-05):** the repo **split from upstream** (Phase S, below): no more rebasing, the seam rules R1–R11 are
> replaced by D1–D10 (`PLAN.md` §2). Earlier phases are history; their R-numbers refer to the old rules.
> See `README.md` for the overview and `PLAN.md` §9 for what was built.

**How to work a task (agents):**
1. Read `.fork/AGENTS.md`, then `.fork/PLAN.md` (rules D1–D10 are binding) and the task below. Do **one** task per PR.
   For new work, first add a task to the end of this file (next free id), with a spec and a "Done when".
2. Branch from latest `custom`: `x/<task-id>-<slug>` (e.g. `x/x3-backend-fixes`). **`custom` requires a PR (ruleset), so a
   direct push to it is rejected.** If your harness assigns a branch, use it and open the PR from there.
3. Implement → `.fork/check.sh all` → open a **draft PR into `custom`** titled `x(<area>): <summary> [<task-id>]`.
4. Tick the task's box in this file in the same PR, with a short **Status** note. Add anything surprising to "Notes for later tasks".
5. Never push to `main`. Upstream files may be edited; list each one in `PLAN.md` §4. Ask before new dependencies,
   upstream schema changes or running code generators.

Checks (all in `.fork/check.sh`, which CI also runs; the per-task notes below still use these names):
- **BE:** `.fork/check.sh be` (build, vet, **all** `internal/custom` tests, plus `TestCustom*` in `app/api`)
- **BE-PG:** `.fork/check.sh be-pg` (same on Postgres; `$TEST_X_PG_DSN` or an auto-started local Postgres)
- **FE:** `.fork/check.sh fe` (install, `lint:ci`, typecheck, layer unit tests)
- **LINT:** `.fork/check.sh lint` (upstream's golangci-lint config over the whole backend, as upstream's `backend / Go` job does)
- **MANIFEST:** `.fork/check.sh manifest` (the old **SEAM** check was removed in S1)

---

## Phase F — fork foundation

### [x] F1 · Guardrail scripts + CI
Create:
- `.fork/seam-guard.sh`: computes `git diff --name-only $(git merge-base origin/main HEAD)..HEAD`. Fails if any path is not custom-owned (PLAN §3 globs) and not listed in `.fork/SEAMS.txt`. **Always** fails on `backend/go.mod`, `backend/go.sum`, `frontend/package.json`, `frontend/pnpm-lock.yaml`, `frontend/locales/**`, `backend/internal/data/ent/**`, `backend/internal/data/migrations/**`, `backend/app/api/static/docs/**`, `frontend/lib/api/types/**`, `.github/workflows/<non x->*`. For seam files, warns if the diff for that file is more than 6 changed lines.
- `.github/workflows/x-seam-guard.yml`: on PR → custom and push → custom. `fetch-depth: 0`, fetch `main`, run the script. Job id `guard`.
- `.github/workflows/x-ci.yml`: on PR → custom and push → custom. Jobs: `backend` = `uses: ./.github/workflows/partial-backend.yaml`; `frontend` = `uses: ./.github/workflows/partial-frontend.yaml`; `custom-go` = setup-go 1.27, Postgres 17 service, runs `go test ./internal/custom/... ./app/api/ -run '^TestCustom'` twice (SQLite, then `TEST_X_DB=postgres`). Copy pinned action SHAs from upstream workflows. If a partial workflow needs secrets or inputs, pass them through. Don't edit the partials.
- `.github/workflows/x-sync-main.yml`: daily cron (`17 9 * * *`) + `workflow_dispatch`. Uses `SYNC_TOKEN`. `POST /repos/salthepal/homebox/merge-upstream {"branch":"main"}` (via `gh api`). On HTTP 409 (diverged), open a `rebase-break` issue: "main diverged from upstream".
- `.github/workflows/x-rebase.yml` (canary and rebase in one workflow): the weekly cron (`43 10 * * 1`) runs a trial rebase onto `main` + seam guard + backend build/custom tests (SQLite + Postgres) + frontend typecheck, and never pushes. On failure it opens or updates one `rebase-break` issue with the failing step and conflicting files, and on success it closes that issue. `workflow_dispatch` with `push: true` does the same, then `git push --force-with-lease=custom:<old>` using `SYNC_TOKEN`.
- `.fork/rebase.sh`: the local equivalent (fetch upstream → ff `main` → `git rebase main` on custom → checks → prints `git push --force-with-lease` for you to run). Uses rerere.
- Every `x-*` workflow job: `if: github.repository == 'salthepal/homebox'`, plus minimal `permissions:`.

**Done when:** workflows pass on the PR. The seam guard fails a throwaway commit that touches `frontend/locales/en.json` (show this in the PR description, then revert). `x-sync-main` dispatch succeeds once.

**Status (2026-11-27):** built and pushed directly to `custom` (the rulesets weren't applied yet). Seam guard verified locally: it passes on `custom`, and a throwaway commit touching `frontend/locales/`, `README.md` and `pull-requests.yaml` failed while an `[id]` seam path passed. `x-ci` / `x-seam-guard` run on push. **Pending owner setup:** `x-sync-main` and `x-rebase` dispatch need the default branch switched to `custom` (dispatch and schedules use the default branch), and pushing needs `SYNC_TOKEN`. Verify both after running `apply-repo-settings.sh`.

### [x] F2 · Backend scaffolding
- `backend/internal/custom/config`: `Load() (Config, error)` with ardanlabs/conf, prefix `HBOX_X`. Fields: PublicBaseURL, GoogleClientID, GoogleClientSecret, SecretKey (base64 → 32 bytes, validated), GcalSyncInterval (default 15m). Add `GcalEnabled()`.
- `backend/internal/custom/migrations`: `//go:embed` for `postgres/*.sql` and `sqlite3/*.sql`, and `Run(ctx, db *sql.DB, driver string) error` using `goose.NewProvider` with a store on table **`x_goose_db_version`** (see PLAN §5; check the goose v3.29 API for how `WithStore` interacts with the dialect argument). First migration `00001_x_init.sql` (both dialects): `CREATE TABLE x_meta (key text primary key, value text)`. Use sequential numbering (`00001_…`), not timestamps. Our table is independent, so order only matters among our own files.
- `backend/internal/custom/ent`: `generate.go` (`go run -mod=mod entgo.io/ent/cmd/ent generate ./schema`), schema dir with an `XMeta` schema matching the migration. Commit the generated code. `Open(driver, db *sql.DB) *ent.Client` using `entsql.OpenDB`.
- `backend/internal/custom/api`: `Mount(r chi.Router, deps Deps)` with `GET /ping` → `{"ok":true,"group_id":…}`.
- `backend/app/api/x_register.go` (package main): `func registerCustom(a *app, cfg *config.Config, router *chi.Mux, chain *errchain.ErrChain, runner *graceful.Runner)`. It loads custom config, gets the `*sql.DB` the same way `setup.go` does (`<ent client>.Sql()`), runs custom migrations (fatal on error, like upstream), opens the custom ent client, and mounts `router.Route("/api/v1/x", …)` with the same `userMW` stack as routes.go.
- **Seam:** add the one call in `backend/app/api/main.go` (PLAN §4). Create `.fork/SEAMS.txt` listing `backend/app/api/main.go` (if F1 didn't already).
- Tests: migrations apply twice idempotently on SQLite **and** Postgres, and coexist with upstream migrations (run upstream `goose.Up` first, then ours). A router test shows `/api/v1/status` and authed `/api/v1/x/ping` both route correctly.

**Done when:** BE + BE-PG + SEAM pass. The container starts against Postgres, and the log shows custom migrations applied.

**Status (2026-11-27):** done. Tests pass on SQLite and Postgres 16. A real server binary against Postgres served `/api/v1/status` 200, `/api/v1/x/ping` 401 without a token and 200 with one, and `x_goose_db_version` held version 1. The seam is 3 lines (an `if err := registerCustom(...); err != nil { return err }`) because upstream lint forbids `log.Fatal`.

### [x] F3 · Frontend layer scaffolding
- `frontend/layers/custom/nuxt.config.ts` (minimal `defineNuxtConfig({})`). Confirm Nuxt picks the layer up automatically; if it doesn't, stop and report rather than editing `frontend/nuxt.config.ts`.
- `plugins/x-i18n.ts`: merges `locales/en.json` (and any other present locale files) into the app's vue-i18n instance. Keys are namespaced under `x.*`.
- `lib/api/client.ts`: a thin wrapper reusing the app's existing authenticated request helper (find how `frontend/composables` builds `useUserApi`, and reuse its base requests/auth/tenant header). Typed methods are added per feature.
- `nav.ts`: `customNavItems(t, route)` returns nav entries in the exact shape `layouts/default.vue` uses. Initially one entry, "Projects" → `/x/projects`.
- `item-tabs.ts`: `customItemTabs(itemId)` returns `[]` for now.
- `pages/x/projects/index.vue`: placeholder page that calls `/api/v1/x/ping` and shows the result.
- **Seams:** the nav spread in `frontend/layouts/default.vue` and the tabs spread in `frontend/pages/item/[id]/index.vue` (PLAN §4). Add both to SEAMS.txt.

**Done when:** FE + SEAM pass. In the browser, the nav shows "Projects" and the page shows ping OK. `frontend/locales/*` is untouched.

**Status (2026-11-27):** done. Lint and typecheck pass. Checked in Playwright (Nuxt dev + backend on Postgres): after login, the nav shows Projects after Maintenance, `/x/projects` renders translated `x.*` strings and "Custom backend connected", and all upstream nav entries are intact. Each seam is one import + one spread line, marked `// fork seam`.

---

## Phase P — Projects

### [x] P1 · Schema, migrations, repo
Tables from PLAN §6 as `00002_x_projects.sql` (postgres + sqlite3), ent schemas, generated code, and a repo in `internal/custom/projects` (CRUD, steps CRUD, reorder in a transaction, entity-link replace, list by entity). Every method takes a group ID and filters by it.
**Done when:** repo tests on SQLite and Postgres cover CRUD, cross-group isolation (group B can't read or modify group A), reorder, and cascade of steps on project delete.

**Status (2026-11-28):** done. Repo tests pass on SQLite and Postgres 16 (CRUD, status timestamps, cross-group isolation on every method, reorder validation, cascade at repo and DB level). `x_project_entities` has no ent schema (composite key with no upstream edge), so the repo reads and writes it with plain SQL on the same `*sql.DB` (`$n` vs `?` placeholders by dialect). `Repo.CompleteStep` stores the completion details, and the P2 service creates the maintenance entry first and passes its ID in.

### [x] P2 · Service, API, adapters, sweeper
- `internal/custom/upstream/entities.go` (exists-in-group checks, names for display) and `upstream/maintenance.go` (create entry, exists check), wrapping upstream repos.
- Service rules from PLAN §6 (status suggestions, complete-step → maintenance entry).
- Handlers in `internal/custom/api/projects.go` for every route in PLAN §6. Input validation, 404 for other groups' IDs.
- Daily sweeper task registered in `registerCustom`.
**Done when:** API tests (httptest through the real middleware) cover happy paths, a cross-group 404, and complete-step creating a real upstream maintenance entry. BE + BE-PG pass.

**Status (2026-11-28):** done (stacked on P1). Adapters in `upstream/entities.go` (names, exists-in-group; bulk reads via upstream's ent client) and `upstream/maintenance.go` (create completed entry via upstream's repo, delete, exists-in-group). Service rules and the daily sweeper (`x-projects-sweep`, registered in `registerCustom`) are in `internal/custom/projects` (`service.go`, `sweep.go`). Handlers: `internal/custom/api/projects.go` (JSON is snake_case, dates `YYYY-MM-DD`; step/project bodies are full replaces; unknown fields are rejected). API tests are in `backend/app/api/x_projects_test.go` (`TestCustomProjects*`) and pass on SQLite and Postgres 16. Error mapping: other group's or missing ID → 404; validation, unknown item, bad IDs → 400; completing a done step → 409.

**Review follow-up (x/p2-review-fixes):**
- Completion claims the step atomically (`Repo.ClaimStep`, conditional `status <> done` update) before the maintenance entry is created; losers get 409. A failed entry/record step deletes the entry and reverts the claim (`ReleaseStep`).
- Ordinary step create/update can't set `done` (400, points at `/complete`); editing a done step or leaving done still works.
- Request bodies must be exactly one JSON value (trailing data → 400).
- Auto-start uses `Repo.StartProject` (updates only status + started_at, only from idea/planning), inside the same transaction as the step insert/update, and only when a step moves INTO doing.
- Project names and step titles are limited to 255 bytes (ent's `MaxLen` counts bytes; stricter than VARCHAR(255) characters) so users get 400 instead of 500. Costs and budget must be finite, >= 0, < 1e12, at most 2 decimals (rejected, not rounded), and are stored normalised. Both checks live in the repo (`validate.go`) so every caller is covered.

### [x] P3 · Projects UI
Pages `/x/projects` and `/x/projects/[id]` per PLAN §6. Use existing shadcn components from `frontend/components/ui` (import them explicitly). Strings in the layer locale. Responsive.
**Done when:** FE passes. Manual check: create a project, add, reorder and complete steps, link two items, and confirm progress and cost totals update. Screenshots in the PR.

**Status (2026-11-28):** done (stacked on P2). Pages `/x/projects` (status board: grid of sections, terminal statuses hidden while empty) and `/x/projects/[id]` (status select, edit/delete, linked-item picker, step list with up/down reorder, per-step status, complete dialog, "all steps done, mark project done?" prompt). Verified in Playwright against a real backend on Postgres: created a project, linked two items, added three steps, reordered, completed steps (with "log as maintenance" on), and the progress, estimated and spent totals updated. The NAS item then had two new maintenance entries (cost 75.25 and 0, "From project: ..."). Screenshots are in `.fork/screenshots/p3/`. UI pieces P4 can reuse: `components/ProjectCard.vue`, `ProjectFormDialog.vue`, `StepCompleteDialog.vue`, `ItemPicker.vue`, `composables/useItemNames.ts`, `lib/projects.ts` helpers, and the project methods on `CustomApi` (`projectsForEntity` is already there).

### [x] P4 · Item tab + maintenance logging UX
`customItemTabs` returns the "Projects" tab. `pages/item/[id]/index/projects.vue` lists linked projects with "New project for this item" (pre-linked). The complete-step dialog has a "log as maintenance" toggle (default on when the step has an item).
**Done when:** completing a step from the UI shows a new entry on the item's Maintenance tab.

**Status (2026-11-28):** done (stacked on P3). `customItemTabs` returns one "Projects" tab (`x.projects.item_tab.title`) after Maintenance; the seam spread already existed, so no new seam. The tab page lists linked projects with `ProjectCard` and has "New project for this item", which creates the project and then links the item with `setProjectEntities` (if linking fails the user gets a toast and still lands on the project page). The complete dialog already defaulted the toggle on when the step has an item (P3's `StepCompleteDialog`), so no change was needed there. Verified in Playwright against a real backend on Postgres: the tab shows the linked project, a new project from the tab opens already linked to the item, the toggle is checked by default, and completing the step created "Install 10GbE NIC" (cost 80, "From project: …") on the item's Maintenance tab. Note that upstream's Maintenance tab defaults to the "Scheduled" filter, so a completed entry appears under "Completed" or "Both". Screenshots are in `.fork/screenshots/p4/`.

### [x] P5 · `entity_ids` on project create/update (issue #14)
API clients (Gibson sync, agents) couldn't link a project to an item: `ProjectBody` had no `entity_ids` and the decoder rejects unknown fields, so only the separate `PUT /projects/{id}/entities` call (which the UI uses) could link.

**Status (2026-12-01):** done. `POST /projects` and `PUT /projects/{id}` take optional `entity_ids` (`ProjectInput.EntityIDs *[]uuid.UUID`, handled in the service; the repo ignores it). Omitted or `null`: no links on create, links unchanged on update. A list replaces the links with exactly that set; `[]` clears them. Every ID is checked against the caller's group **before** anything is written, so an unknown or other-group item is a 400 with no project created and no fields changed; another group's project is still a 404. If writing the links fails after a create, the new project is deleted again (detached context, like `release`). The calendar notifier fires once per successful write. `XProjectInput` in the TS client gained `entity_ids?`. Tests: `backend/app/api/x_projects_links_test.go` (`TestCustomProjectsEntityIDs*`). No migration.
- Checks: written without a local Go toolchain (SAL-DESKTOP has none); BE, BE-PG, FE and SEAM run in x-ci on the PR.

---

## Phase G — Google Calendar

### [x] G1 · OAuth connect + calendar picker
- Tables `x_gcal_connections`, `x_gcal_links` (`00003_x_gcal.sql`, both dialects).
- `internal/custom/gcal/crypto.go`: AES-GCM encrypt/decrypt with `SecretKey`.
- `internal/custom/gcal/oauth.go`: `golang.org/x/oauth2` config, signed state (HMAC with SecretKey, 10-min expiry, includes user + group). Endpoints: `GET /gcal/status`, `POST /gcal/connect` (returns the auth URL), `GET /gcal/callback` (**outside** the Bearer middleware, validated via state; redirects to `/x/calendar`), `GET /gcal/calendars` (calendarList filtered to writer/owner), `PUT /gcal/settings` (calendar_id + options), `POST /gcal/disconnect` (`{remove_events: bool}`).
- `internal/custom/gcal/client.go`: hand-written REST client (R6) for calendarList.list and events insert/patch/delete/list (with `privateExtendedProperty`). Retry and backoff for 429/5xx.
- UI `/x/calendar` per PLAN §7. If `GcalEnabled()` is false, show which env vars are missing.
**Done when:** unit tests run against an `httptest` fake Google (token + calendar endpoints). The real connect flow works on the Unraid deploy, and the household calendar appears in the picker.

**Status (2026-11-28):** code done, real-Google check **pending the Unraid deploy**.
- Backend: `gcal/{crypto,state,client,store,service}.go` (the signed-state and OAuth config code is in `state.go` and `service.go`, not a separate `oauth.go`), ent schemas + `00003_x_gcal.sql`, handlers in `internal/custom/api/gcal.go` (`mountGcal`; callback is the only route without `userMW`). Tests run against an in-memory fake Google (`gcal/gcaltest`, reusable by G2): crypto, state forgery/expiry, client retry/backoff, connect flow, picker (read-only calendars excluded), broken-token handling, disconnect safety (only events that are in `x_gcal_links` AND carry the Homebox marker are deleted), plus HTTP tests through the real middleware in `app/api/x_gcal_test.go`. BE, BE-PG, FE (lint, typecheck) and SEAM pass.
- UI: `/x/calendar` (not-configured view lists the missing env vars and the redirect URI, connect, broken/Reconnect, calendar picker, options, sync status, disconnect with "also remove events") and a "Calendar" nav entry. Browser-checked against a local backend: missing-vars view, Connect → Google consent URL with the right client_id, redirect_uri, `access_type=offline`, `prompt=consent`, scopes and state, and the declined-consent toast.
- Reconnect semantics: reconnecting with the same Google account keeps the calendar choice and links. A different account clears the calendar and drops the group's links (the old events stay on the old account's calendar, since the old credentials can't remove them). The Google token is revoked only when no other group's connection uses the same account (Google revokes per account and client). Switching away from a deleted/inaccessible calendar (404/410) just drops the links.
- Deviations: `x_gcal_connections.broken` boolean added (PLAN's table has no column for the "mark connection broken" state). "Sync now" and `/gcal/sync` are G2's. The Projects-page link to `/x/calendar` is left to P3 (it owns those pages).
- **Owner must do before the real-flow check:** (1) in Google Cloud Console enable the Google Calendar API, create an OAuth client of type *Web application*, and add the authorized redirect URI `{HBOX_X_PUBLIC_BASE_URL}/api/v1/x/gcal/callback` (the `/x/calendar` page shows the exact value once the base URL is set); (2) set the OAuth consent screen's publishing status to **In production**, since in Testing mode refresh tokens die after 7 days (an unverified app shows a warning screen; for a personal app, continue past it); (3) set `HBOX_X_PUBLIC_BASE_URL`, `HBOX_X_GOOGLE_CLIENT_ID`, `HBOX_X_GOOGLE_CLIENT_SECRET` and `HBOX_X_SECRET_KEY` (`openssl rand -base64 32`) on the Unraid container; (4) back up Postgres first (migration 00003); (5) open `/x/calendar`, Connect, and check the household calendar appears in the picker.

### [x] G2 · Reconciler + triggers
- `internal/custom/gcal/reconcile.go`: desired-set builder (via `upstream/maintenance.go` + entity names), mapping and hash, and the diff → insert/patch/delete. Includes the shared-calendar safety checks (PLAN §7) and rebuild-from-calendar.
- Recurring task every `GcalSyncInterval`. A runtime ent hook on the upstream client's `MaintenanceEntry` enqueues a debounced per-group reconcile (a single goroutine and channel owned by registerCustom, stopped on shutdown). Project-step writes enqueue too. `POST /gcal/sync` = Sync now.
**Done when:** tests against the fake Google cover create → event inserted; edit → patched; complete → ✅ title on the completion date with no reminder; delete → event deleted; a foreign event on the calendar is never touched; and a lost links table is rebuilt without duplicates. Manual check on the real calendar.

**Status (2026-11-28):** code done, real-calendar check **pending the Unraid deploy**.
- Backend: `gcal/mapping.go` (`Desired`, `SourceProvider`, `MaintenanceDesired`, `EventHash`), `gcal/reconcile.go` (`Reconciler`: `Reconcile`, `ReconcileAll`, `Enqueue`, `Run`, `MaintenanceProvider`), `upstream/maintenance_read.go` (`MaintenanceReader.ListForGroup`, `OnMaintenanceChange` ent hook; the read side lives in its own file so it doesn't collide with the P2 write adapter in `upstream/maintenance.go`), `app/api/x_gcal_register.go` (queue goroutine + periodic task, registered only when Google is configured), `POST /gcal/sync` in `api/gcal.go`, and a "Sync now" button on `/x/calendar`. `x_register.go` gains 3 lines.
- Algorithm: every reconcile lists the calendar's own events once (`privateExtendedProperty=homebox_source=homebox`), then diffs desired sources against `x_gcal_links` and that list. Events carry `homebox_source`, `homebox_id` and `homebox_type`, so links are rebuilt from the calendar when `x_gcal_links` is lost (re-linked with an empty hash, which forces one verifying patch). Patch and delete only ever touch an event that is in the links table AND was returned by the owned-events listing (marker present); a link pointing at a non-owned event is just dropped. A single failing event doesn't stop the others: the first error is returned and recorded as `last_error`, the rest still sync. `invalid_grant`/401 marks the connection broken and stops the run.
- Triggers: the ent hook resolves the entry's group with the mutation's own client (same transaction, so no second connection) and calls `Reconciler.Enqueue`; the single `Run` goroutine reconciles a group once 10 s (`ReconcilerOptions.Debounce`) have passed since its last request. Item deletion cascades in the DB and bypasses hooks, so the periodic `ReconcileAll` (every `GcalSyncInterval`) catches it. A full sync is idle-cheap (one list call, no writes).
- Tests: `gcal/reconcile_test.go` (fake Google: create, edit, complete, include_completed off, delete, foreign events untouched, lost links rebuilt without duplicates, event deleted on the calendar is re-inserted, 404 on patch falls back to insert, 429 backoff, invalid_grant marks broken, per-event failure keeps going, not connected / no calendar, calendar change, debounce collapses a burst, no-op when not configured) and `app/api/x_gcal_sync_test.go` (real upstream tables and repos: create/edit/complete/delete through `MaintEntry` reach the calendar via the hook; item delete is caught by the periodic sync; other groups ignored; Sync now over HTTP). BE, BE-PG, `-race` on the new code, FE (lint, typecheck) and SEAM pass.
- Review fixes: PATCH now sends `description` and reminder `overrides` explicitly (Google's PATCH leaves omitted fields alone, so an emptied description or a completed event's popup reminder used to stay); `gcaltest.Fake` PATCH has real merge semantics so tests can catch that. Owned events that no link points at (duplicates, or leftovers of a deleted source) are deleted in a new `applyDuplicates` step, marker + managed source type only. `OnMaintenanceChange` defers `notify` to `tx.OnCommit` when the mutation is transactional (nothing on rollback). `POST /gcal/sync` returns the partial `{result, status, error}` with a 502/500 when some entries synced and others failed, and the page shows a "partly synced" warning.
- Known limits: editing an event by hand in Google isn't reverted until its source changes; deleting one is (re-inserted on the next sync). Switching the target calendar is handled by G1's `switchCalendar` (old events are cleaned up); the content hash includes the calendar ID so the new calendar gets its own copies.
- Real-calendar check (owner, after deploying with the G1 env vars): connect and pick the household calendar; schedule a maintenance entry on an item and within ~10 s a 🔧 all-day event with the deep link and a 1-day popup reminder appears; edit its name and date and the same event updates; mark it complete and it becomes ✅ on the completion date with no reminder; delete it and the event disappears; add an unrelated event by hand and confirm it is never touched; press Sync now and confirm "up to date".

### [x] G3 · Project-step events + polish
`📋` step events (PLAN §7), wired to `include_project_steps`. Settings UI shows last sync and last error, plus Reconnect when the token is broken.
**Done when:** a due step appears on the calendar and turns ✅ when completed.

**Status (2026-11-28):** done. `gcal.StepProvider` (`gcal/steps.go`, reads `x_projects`/`x_project_steps` through the custom ent client) is registered next to the maintenance provider in `newGcalReconciler`. It yields nothing while `include_project_steps` is off, so the reconciler deletes the step events it made. `projects.Service` has an optional `Notifier` (`SetNotifier`); `registerCustomGcal` sets the reconciler as the notifier. Every successful write calls `s.changed(gid)` (create, update, delete, link items, add/update/delete/reorder step). `CompleteStep` notifies after the claim when it isn't logging maintenance, and after `RecordStepMaintenance` when it is; never from the release/revert path. `PUT /gcal/settings` also enqueues a reconcile, so toggling an option takes effect without "Sync now". Tests: fake-Google tests for the provider, app-level tests through the real wiring (service writes and the settings toggle reach the calendar), and service tests that a notification fires once per successful write and not for failed writes, conflicts or reverted claims. BE and BE-PG pass.
- Steps with status `skipped`, and the not-done steps of `cancelled` projects, get no event (they would sit on the calendar forever); a step moved into either state loses its event. Done steps of cancelled projects keep their ✅ as history.
- Done steps follow `include_completed` like maintenance ✅ events. A done step that logged a maintenance entry (`maintenance_entry_id` set) gets no step event of its own, because the entry already shows a ✅ on the completion date.
- Step events stay on the due date, also once done (the completion date is only used for maintenance entries).
- The settings UI already had last sync, last error, Reconnect and the steps option from G1/G2, so G3 made no frontend change.
- `gcalReconcilerOptions` in `x_gcal_register.go` is a package var so tests can shorten the 10 s debounce.
- Real-calendar check (owner, after deploying): give a project step a due date and within ~10 s a 📋 all-day event linking to the project appears; complete the step without logging maintenance and it becomes ✅ on the due date; turn "include project steps" off in `/x/calendar` and the step events disappear.

### [x] G4 · (optional) ICS feed
Per-group revocable token (stored hashed), `GET /api/v1/x/calendar/{token}.ics`, outside the auth middleware, rate-limited. Needs a Cloudflare Access bypass for that path only (superseded by X9: Tailscale Serve, plus Funnel for that path if an internet calendar service must fetch it).

**Status (2026-11-28):** done. Migration `00004_x_ics.sql` (table `x_ics_feeds`, one row per group, only the SHA-256 of the token is stored). `internal/custom/ics`: RFC 5545 writer (CRLF, 75-octet folding that never splits a UTF-8 sequence, TEXT escaping, stable `UID`s, all-day `DTSTART;VALUE=DATE`, `X-WR-CALNAME`, display `VALARM` for scheduled work), token store (256-bit base64url, issue/rotate/revoke/lookup with constant-time compare), and a per-IP fixed-window limiter (60 requests/min). Events reuse G2's `MaintenanceDesired` mapping (🔧/✅ titles, deep links), so the feed matches the Google calendar. Routes: `GET/POST/DELETE /api/v1/x/calendar/feed` (authenticated: status, create-or-rotate returning the URL once, revoke) and `GET /api/v1/x/calendar/{token}.ics` (no auth middleware). Unknown, malformed, huge and revoked tokens all get the same bare 404. UI: an "ICS feed" card on `/x/calendar` (shown whether or not Google is configured; copy, rotate, revoke). Project steps are not in the feed (G3 adds them to the Google provider; add them here too if wanted).
- Checks run locally: BE + BE-PG (custom + `TestCustom*`), FE lint and typecheck, SEAM. Not in a real browser.
- **Owner step:** add a Cloudflare Access **bypass** policy for the path `/api/v1/x/calendar/*` **only**. Calendar apps can't log in, so without it the subscription URL is blocked. The rest of the site stays behind Access. The feed is protected by the unguessable token, rate limiting and revocation instead.
- **Rate limiting behind the tunnel (assumption):** upstream omits RealIP, so the limiter keys on the socket peer, and trusts `CF-Connecting-IP` **only** when that peer is loopback/private, which is the deployed setup (cloudflared on the Docker/LAN network). A public peer can't choose its own bucket. If cloudflared ever connects from a public address, every caller shares one bucket. Client IPs are normalised (IPv4-mapped IPv6 unmapped, IPv6 keyed by /64) and the limiter tracks at most 10,000 keys: when full it reclaims expired buckets, otherwise new keys get 429.
- **Review hardening:**
  - **Ownership:** only group **owners** can create, rotate or revoke the feed (403 otherwise, and fail-closed if the group adapter isn't wired). Any member can read `GET /calendar/feed` status, which never contains the token.
  - **Bounds:** the feed holds at most 5,000 events, newest first; completed entries only from the last 365 days, scheduled (not completed) ones up to 2 years ahead, with overdue ones kept. The bounds run in SQL (`upstream/maintenance_feed.go`). The response carries a content `ETag` and honours `If-None-Match` with 304.
  - **Orphans:** a token whose group no longer exists is a 404, and its row is deleted on first use. The daily `x-ics-sweep` task (`ics.Store.SweepOrphans`, next to `x-gcal-sweep` in `x_register.go`) removes the rest.
  - **Headers:** `Cache-Control: no-store`, `X-Content-Type-Options: nosniff` and `Referrer-Policy: no-referrer` are set on every response of the feed route (200, 304, 404, 429, 500) and on the create/rotate response, which contains the secret URL.
- **Known and accepted:** the token is in the URL path, so upstream's request logger (`internal/web/mid/logger.go` logs `r.URL.Path`) writes it to the logs. The remedy is to rotate the token; a future seam could redact it.
- Migration `00004` is new: back up Postgres before deploying.

---

## Porting upstream fixes (since the split)
Playbook: `.claude/skills/fork-port-upstream/SKILL.md`. Report: `.fork/upstream-status.sh`. Log: `.fork/UPSTREAM-PORTS.md`.
(The old "Rebase procedure", `rebase.sh` and `x-rebase` were removed in S1.)

## Notes for later tasks
- **Test naming:** tests in `backend/app/api` must be named `TestCustom*` (CI runs `-run '^TestCustom'` there). Everything under `internal/custom/...` runs in full.
- **Test DBs:** use `xtest.Open(t)` + `xtest.UpstreamMigrate(t, d)` + `migrations.Run`. On Postgres each test gets its own database, because upstream migrations hard-code `public.`. The DSN user needs CREATEDB.
- **goose:** our provider uses `WithDisableGlobalRegistry(true)`, because `app/api/main.go` imports upstream's Go migrations, which register globally. Custom migrations are SQL only, numbered `0000N_x_<name>.sql`, in both `postgres/` and `sqlite3/`.
- **ent:** `go generate ./internal/custom/ent` modifies `backend/go.sum` (the generator's own deps). Always `git checkout -- backend/go.sum backend/go.mod` afterwards. The generated code builds without them.
- **Lint:** upstream golangci-lint (run by x-ci's `backend` job) covers our code too: no `log.Fatal`, no `init()`, testifylint rules apply.
- **Local server run:** needs `HBOX_AUTH_API_KEY_PEPPER` (≥32 bytes) or it panics at startup.
- **Layer i18n:** upstream loads locale JSON as read-only ES module namespaces, so `mergeLocaleMessage` throws ("Cannot assign to property 'x' of [object Module]"). `plugins/x-i18n.ts` uses `setLocaleMessage(locale, {...existing, ...ours})`. Keep custom keys under `x.*`.
- **Layer imports:** inside the layer, `~`/`@` resolve to the upstream app (`@/components/...`). Import layer files relatively, or from upstream seams via `~~/layers/custom/...`. No component auto-import.
- **Frontend API:** add methods to `CustomApi` in `layers/custom/lib/api/client.ts` and use `useCustomApi()`. It shares upstream's auth, X-Tenant and 401 handling.
- **Browser check:** `pnpm dev --port 3000` in `frontend/` proxies `/api` to `localhost:7745`. Run the backend binary on 7745. The first page load takes ~1–3 min while Vite pre-bundles.
- **Local Postgres in a cloud session:** `.fork/check.sh be-pg` starts one automatically (`initdb` + `pg_ctl` as the `postgres` user, data dir `/var/tmp/x-pg`, DSN `postgres://postgres@localhost:5432/postgres?sslmode=disable`).
- **Custom dialogs:** upstream's `Dialog` is bound to a fixed `DialogID` enum in `dialog-provider`, so layer dialogs use reka-ui's `DialogRoot` with `v-model:open` and the `ui/dialog` content parts instead.
- **Custom JSON is snake_case:** `CustomApi` types mirror the Go handlers (`target_date`, `entity_ids`, ...), not upstream's camelCase.

---

## Phase X — maintenance

### [x] X1 · Dependabot security bumps (owner-approved exception to R6)
Bumped `go-jose/v4` to 4.1.6 (`backend/go.mod`, `go.sum`); `nuxt` 4.6.4, `vitest` 4.1.x, `vue-i18n`, `dompurify`, `markdown-it`, `vite`, `typescript` 5.9.3, `vue-tsc` 3.x plus `pnpm.overrides` for transitives (`frontend/package.json`, lockfile); `astro` 7.4.7 plus overrides in `docs/`. `.fork/seam-guard.sh` was loosened (owner-approved): dependency manifests/lockfiles now pass with a warning, new dependencies still fail. On the next upstream rebase, take upstream's side for these files and re-run `pnpm audit` / Dependabot.
**Notes:** `vue` is pinned to 3.5.46 (and `@vue/runtime-core` ^3.5.46) because the newer nuxt pulls 3.5.46, and two Vue copies in the lockfile broke typechecking. `typescript` / `vue-tsc` are unchanged (newer `vue-tsc` adds errors in upstream files).
**Notes (cont.):** `eslint-plugin-import-x` is overridden to ^4.18.1 so it can use `minimatch` 11; `readdir-glob` is overridden to `minimatch` ^11. Frontend `pnpm audit` is clean.
**Follow-up (2026-12-04):** new alerts (`tar` 8.x, `cross-spawn`, `ws`, `terser`) fixed with further overrides; the `glob` alert #130 is stale (lock already has 14.0.6).

### [x] X2 · Audit (2026-12-04) + AI-friendly tooling + doc refresh
**Audit findings** that drive X2–X10:
- **Upstream:** the mirror is current (v0.27.1, `4d19c9e`), and `custom` is 0 behind.
- **Workflows:** `x-sync-main` and `x-rebase` had never run, and upstream workflows (`docker-publish*`, `clear-stale-docker-images`,
  `update-currencies`, `issue-gatekeeper`, …) were still enabled on the fork.
- **Backend bugs:** gcal settings/disconnect race a running sync; the maintenance date from step completion uses the server's
  `now()`; reopening a done step keeps `maintenance_entry_id`; projects of deleted groups are never swept; there is a step-position race.
- **Frontend:** unhandled fetch rejections leave buttons stuck; there are duplicated upstream helpers (dates, money, confirm, item
  picker) and a11y gaps.
- **Tooling:** the documented BE check ran 0 of the `internal/custom` tests; `rebase.sh` pushed `main`; renames bypassed
  seam-guard; no single check command, setup hook, route spec or manifest; upstream `task` targets that regenerate code were not
  flagged.

**Scope:**
- `.fork/check.sh` (single source of checks; x-ci and x-rebase use it).
- `.fork/upstream-status.sh` (drift report).
- `.fork/manifest.json` + `.fork/manifest-check.py` (machine-readable surfaces, checked in CI).
- `.fork/API.md` (route spec).
- `.fork/AGENTS.md` (tool-neutral guide).
- `.claude/` `settings.json` (SessionStart hook, allow/deny lists) and skills `fork-sync-upstream`, `fork-new-feature`,
  `fork-add-migration`, `fork-deploy`.
- `layers/custom/vitest.config.ts`.
- seam-guard `--no-renames` and single-line `require` detection.
- `rebase.sh` `--push-main` opt-in.
- `x-rebase` without a persisted token.
- New `x-fork-health.yml` (weekly issue when upstream workflows are enabled or the sync is stale).
- Doc refresh.

**Owner actions** (repo settings, not agent work):
- Disable the upstream workflows that `x-fork-health` lists.
- Set `SYNC_TOKEN`.
- Dispatch `x-sync-main` and `x-rebase` once.

**Done when:** `.fork/check.sh all` passes locally and in x-ci, and a throwaway rename of an upstream file into
`internal/custom/` fails seam-guard.

**Status (2026-12-04):** done. Local runs passed: `check.sh seam manifest be be-pg fe` (Postgres 16 auto-started; 16 layer
unit tests). A throwaway `git mv` of an upstream repo file into `internal/custom/` now fails seam-guard ("NOT ALLOWED"),
where it passed before. `upstream-status.sh` reports 0 behind (v0.27.1). x-ci now runs the manifest check and calls
`check.sh be` / `be-pg`. x-rebase runs `check.sh manifest be be-pg fe` (it adds lint and Postgres app tests that it skipped
before).

### [x] X3 · Backend correctness fixes
- gcal: settings, disconnect and reconnect run under the reconciler's per-group lock; `DeleteConnection` runs in one tx.
- Step completion takes an optional `date` (the client's local day).
- Leaving `done` clears `maintenance_entry_id`.
- `AddStep` position is race-free.
- The link delete runs inside the `DeleteProject` tx.
- Step `url` must be http(s); `description`/`notes` are capped at 64 KiB.
- `x-projects-sweep` removes projects of deleted groups.

**Done when:** each fix has a test on SQLite and Postgres.

**Status (2026-12-04):** done.
- **gcal locking:** the per-group lock moved to package level (`gcal/lock.go`), because handlers, the reconciler and the
  sweeper each hold their own `*Service`. `Reconcile`, `UpdateSettings` (incl. the calendar switch), `Disconnect`, the
  callback's `SaveConnection` and the sweep's `DeleteConnection` all take it. `Store.DeleteConnection` is one tx.
- **Step positions:** the plan's unique index (migration `00005`) was dropped in favour of no migration at all. `AddStep`
  first updates the project row's `updated_at` in its tx; on Postgres that row lock serializes concurrent adds of one
  project, and SQLite serializes writers anyway. Existing data needs no renumbering.
- **Projects:**
  - `CompleteInput.Date` / body `date` dates the maintenance entry, at most 36 h ahead of the server clock.
  - Reopening clears `maintenance_entry_id`.
  - `DeleteProject` runs all three deletes in one SQL tx.
  - `validate.go` adds `checkURL` (absolute http(s), at most 2048 bytes) and `checkLongText` (64 KiB).
  - `Service.SetGroupsExist` (wired to `upstream.Groups.ExistingIDs`) lets the sweep delete deleted groups' projects
    (`Repo.GroupIDs`, `Repo.DeleteGroup`).
- **Tests:** `projects/fixes_test.go`, `gcal/lock_test.go` (`-race`). BE + BE-PG pass.
- The frontend sending `date` is X5.

### [x] X4 · Backend harmonization
- One strict decoder and error mapper for all features; ICS issue returns `ics.Status` + `url`; ping `group_id`.
- gcal manage (connect/disconnect/settings) becomes owner-only like the ICS feed (behaviour change); "Sync now" stays any-member.
- Structured log fields; shared test helpers.
- **Status:** done.
  - `internal/custom/api/httpx.go` holds `decode[T]` (strict, 1 MiB), `mapErr` (projects + gcal + `ErrForbidden`),
    the `Groups` interface and `requireOwner` (fails closed). `gcalError` and ICS's own owner check are gone.
  - gcal connect/calendars/settings/disconnect answer 403 to non-owners; status carries `can_manage`.
    `Deps.IcsGroups` is now `Deps.Groups`.
  - Ping returns `group_id`. Projects warnings log `group_id`/`project_id`/`step_id`.
  - `app/api/x_helpers_test.go` (`decodeBody`, `setGroupRole`); `x_harmonize_test.go`. The test app's user is an owner.
  - `XPing` uses `group_id`. Hiding owner-only controls in the UI (`can_manage`) is X5.

### [x] X5 · Frontend fixes + harmonization
- Every mutating call is wrapped (toast on network errors, flags reset); `useConfirm` for deletes.
- Use upstream `BaseCard`/`BaseSectionHeader`, `fmtDate`/currency helpers, and the server-computed progress/costs.
- The item tab creates with `entity_ids`; a11y fixes; locale cleanup; TS type fixes.
- **Status:** done.
  - `composables/useAction.ts` (busy flag that always resets, toast with the server's `{error}` message or a fallback)
    is used by the board, the detail page and the item tab. Loads and "Sync now" also survive rejected requests.
  - Project and step deletes use upstream's `useConfirm` (the hand-made AlertDialog is gone). ICS/disconnect keep
    their dialogs because they carry options.
  - Dates go through upstream `fmtDate` (`composables/useDates.ts`: `fmtDay`, `fmtInstant`), so the locale override applies.
    Money already used upstream's currency (`useMoney`).
  - `lib/projects.ts` reads `progress`, `est_cost_total`, `actual_cost_total` and `all_steps_complete` from the server;
    `formatDate`/`formatTimestamp` are gone; `localDay()` is new. Tests updated.
  - The complete dialog has a "Done on" date (local today, max today) sent as `date` (X3).
  - The item tab creates the project with `entity_ids` in one request.
  - Calendar page: `can_manage` hides connect/reconnect/settings/disconnect and the ICS create/rotate/revoke
    buttons for non-owners, with an "owner only" note.
  - a11y: ItemPicker is a labelled combobox with arrow-key/Escape handling; form labels point at their controls;
    progress bars are named; `FormCheckbox` replaces raw checkboxes; the step and project forms stack on phones.
  - Unused locale keys removed; `x.common.failed` added. `ping()`/`XPing` removed; `XGcalSyncResult` fields optional.
  - `BaseCard` was not adopted: the board's cards are links and the sections are tinted columns, which `BaseCard` doesn't fit.
  - Checked in Playwright against Postgres. Screenshots are in `.fork/screenshots/x5/`.

### [x] X6 · ICS feed: project steps
- 📋 step events in the ICS feed, sharing the mapping with Google Calendar and honouring the group's include options.
- **Status:** done. `api/ics.go` `feedEvents` builds maintenance events, then step events through
  `gcal.StepProvider` (same titles, icons and skip rules as Google), after filtering steps to the feed's windows.
  `Deps.IcsSteps` (`gcal.EntStepLister`) is wired in `x_gcal_register.go`. The group's gcal `include_*` options
  apply when a connection row exists. Steps share the 5000 cap (maintenance first, then nearest to today).
  Tests: `app/api/x_ics_steps_test.go` (SQLite + Postgres). The calendar page says the options apply to the feed too.

### [x] X7 · Projects board search/sort
- `GET /projects` takes `q`, repeatable `status`, `entity_id` and `sort`.
- Board UI: search, status filter and sort, all reflected in the URL.
- **Status:** done. `projects.ListFilter` has `Statuses`, `Q` (ent `ContainsFold`), `EntityID` and `Sort`.
  Sorting is done in Go, so both dialects agree on case and NULL ordering. `ListByEntity` now reuses `ListProjects`.
  `include_steps=false` drops step bodies but keeps the counts. On the board: a debounced search, status chips
  (`aria-pressed`, check icon), a sort select (default Priority), "Clear filters" and a no-match message, all in
  `?q=&status=a,b&sort=`. The board asks for `include_steps=false`. `groupByStatus` keeps the server's order.
  Tests: `projects/list_test.go` (both DBs), `app/api/x_projects_list_test.go`, vitest for the URL helpers.
  Checked in Playwright; screenshots in `.fork/screenshots/x7/`.

### [x] X8 · Recurring maintenance
- `x_maintenance_schedules` (migration `00005`): every N days/weeks/months/years, anchored on completion or fixed.
- Each active schedule keeps exactly one open upstream scheduled maintenance entry and creates the next one when it is completed.
- Triggers: ent hook (debounced queue) + hourly `x-recurring` pass, which also removes schedules of deleted items and groups.
- **Back up Postgres before deploying:** migration `00005` is forward-only.
- API `/recurring`, an item tab "Recurring", and a `/x/recurring` page.

### [x] X9 · Tailscale-only deploy alignment
- Deploy docs for Tailscale Serve (README → Deploying, PLAN §0/§8, REPO-SETUP §7): the ICS feed needs Funnel, on its own
  port and for `/api/v1/x/calendar/` only, for calendar services outside the tailnet.
- The ICS rate limiter trusts the **rightmost** `X-Forwarded-For` entry (what Tailscale Serve/Funnel saw) from a loopback or
  private peer; `CF-Connecting-IP` still wins when present. A direct tailnet peer (100.64/10) can't choose its bucket.
  Tests: `TestXIcsClientIPForwardedFor`.
- Owner: the Cloudflare Access bypass is no longer needed; enable Funnel only if an internet calendar service must fetch the feed.

### [x] X10 · Close-out
- manifest/API/PLAN §9 refresh for X3–X9, and the Hindsight memory of the new tooling.
- **Status:** manifest check passes with every route, table, env var, task, seam and page; PLAN §0/§9 and README describe
  X2–X9; this banner lists the owner steps. A Hindsight memory (tags `source:claude`, `project:homebox-fork`) records the
  tooling, the PR stack and the deploy facts.

---

## Phase H — "Gibson" house theme
Styled on the house: 1897 St. Louis red brick, slate mansard and dormer, angled bay and round-arched windows, a
brick-pier porch with white fascia and gaslight lanterns, limestone bands, iron stair rails. Everything lives in the
custom layer: no upstream file and no new seam. (The harness assigns a single branch, so H1–H5 ship as one PR with one
commit per task, instead of one PR per task.)

### [x] H1 · Theme colors
`layers/custom/assets/css/x-theme-gibson.css`: `.theme-gibson` (brick primary, slate secondary, limestone background,
mortar borders, soot-brick sidebar, gaslight accents) and `.theme-gibson-night` (soot background, gaslight primary, brick
secondary), registered through `layers/custom/nuxt.config.ts`.
**Done when:** a vitest fails if either theme misses a variable upstream's `:root` defines, or a text/background pair
falls below WCAG AA (4.5:1).

### [x] H2 · Choosing the theme
Upstream's picker only lists `lib/data/themes.ts` (not a seam), but `useTheme` and `public/set-theme.js` apply any
name. A "House style" card (Light / Night / Off) with live previews writes the preference; Off restores the theme that
was set before.
**Done when:** picking Light/Night/Off switches the page immediately and survives a reload.

### [x] H3 · Period details
Only under the Gibson themes: a faint running-bond brick texture on the sidebar, serif headings (system serif stack, no
font package), squarer corners, and a gaslight focus ring.

### [x] H4 · Facade drawing
`components/GibsonFacade.vue`: an SVG line drawing of the front (mansard + dormer, bay and arched windows, porch piers,
lanterns, door, steps with rails). Colors come from the theme variables, so it recolors with any theme; windows glow
under Gibson Night.

### [x] H5 · House page `/x/house`
Frontend only (upstream items/locations API + existing custom API, no new route or table):
- Profile: the house item (default: the first item named "Whole House", changeable) with its custom fields as fact tiles.
- Countdown: open projects with a target date, nearest first, with step progress.
- Floors: top-level locations with their sub-locations and item counts.
- Season: recurring schedules due in the next 90 days, grouped by month.
- The House style card (H2). Nav entry "House".
**Done when:** the page renders with data and with an empty database, and `.fork/check.sh fe seam manifest` passes.

**Status (2026-12-05):** H1–H5 done, frontend only (no Go change, no migration, no new seam).
- Theme CSS is emitted *before* upstream's `main.css` (Nuxt puts layer CSS first), so the theme blocks are
  `html.theme-gibson, .theme-gibson`: the `html.` form outranks upstream's `:root`, the bare class scopes a theme to a
  preview. The Off preview uses `.homebox` for the default theme (upstream has no `.theme-homebox` block) plus
  `.x-no-house-vars`.
- Plurals use ICU syntax (`{n, plural, one {# day} other {# days}}`): upstream compiles messages with IntlMessageFormat.
- Tests: `lib/theme-gibson.test.ts` (every upstream `:root` variable defined; 12 text/background pairs ≥ 4.5:1; primary
  ≥ 3:1 on the background, both themes) and `lib/house.test.ts` (style switching and restore, day counts across DST
  and year ends, countdown order, season grouping, field facts, floors).
- Browser-checked against a local backend with seeded data: Light/Night/Off switch the whole app at once and survive a
  reload; Off restores the earlier theme; the collection switcher stays readable in the dark light-theme sidebar.
- Known: upstream's date picker and invite dialog pick dark mode from upstream's `darkThemes` list, so under Gibson Night
  they render light. Fixing that needs a seam in `lib/data/themes.ts`; not done.

### [x] H6 · One Home, house logo, tidier nav
Feedback on H5: a Home *and* a House page was confusing, the style picker took a whole section, "Coming up" listed
on-hold projects, the header still showed upstream's box, and the sidebar had four loose fork entries.
- Home: upstream's `/home` route renders the house dashboard (first as a build-time override, replaced by a direct edit in S3): the house profile,
  upstream's quick statistics, active countdowns, season + floors, upstream's recently added and tags. `/x/house`
  redirects to `/home`; the "House" nav entry is gone.
- House style: a compact Day / Night / Off switch in the profile header (`HouseStyleSwitch.vue`); `HouseStyleCard.vue`
  removed.
- Countdown: only `planning` and `in_progress` projects (`ACTIVE_STATUSES` in `lib/house.ts`); idea, on hold, done and
  cancelled are left out.
- Logo: `HouseMark.vue`, a silhouette of the front on GibsonFacade's grid with lit windows, replaces upstream's box in
  the sidebar, the header wordmark and the login pages (first through a Vite override, a direct edit since S3).
- Nav: one collapsible "Upkeep" group after Maintenance (Projects, Recurring, Calendar sync), the same shape upstream
  uses for Profile and Collection. Same seam, no new one.
**Done when:** `.fork/check.sh fe seam manifest` passes and the merged Home renders in Playwright.

### [x] X11 · Fork README
`.github/README.md` is the repo's landing page (GitHub shows it before the root `README.md`, which stays upstream's, so
no upstream edit and no rebase conflict); it is added to the seam guard's owned paths and PLAN §3. `.fork/README.md` is
condensed into the detailed reference (features, settings, deploying, layout, limits); the API listing moved to `API.md`.
(Shipped on the Phase H branch, which is the only branch this harness can push.)

---

## Phase S — split from upstream
The owner decided (2026-12-05) to stop rebasing onto sysadminsmedia/homebox: the fork had grown enough that the
seam-only rules were costing more (build-time override tricks, a box logo and favicon that couldn't change, Gibson Night
missing from upstream's dark list) than the free upstream updates were worth. Upstream security and bug fixes are still
wanted, so `main` stays a mirror to port from. (Shipped on the H6 branch, which is the only branch this harness can push.)

### [x] S1 · Retire the sync machinery
- Removed `.fork/SEAMS.txt`, `seam-guard.sh`, `rebase.sh`, the `x-rebase` and `x-seam-guard` workflows, the
  `fork-sync-upstream` skill, and the `seam` target of `check.sh`; `manifest-check.py` no longer tracks seams.
- `.fork/UPSTREAM` records the fork point (`4d19c9e`) and the last reviewed upstream commit.
  `.fork/upstream-status.sh` now lists upstream commits since that review and flags likely fixes.
- `x-fork-health` became `x-upstream-watch` (weekly): likely fixes, published upstream advisories, and whether
  `x-sync-main` still runs, as one `upstream-watch` issue.
- Deleted upstream's publishing and PR workflows on `custom` (`docker-publish*`, `binaries-publish`,
  `clear-stale-docker-images`, `issue-gatekeeper`, `update-currencies`, `copilot-setup-steps`, `upgrade-test`,
  `pull-requests`). They stay disabled in the Actions UI because the `main` mirror still has them.
- `apply-repo-settings.sh`: `custom` now blocks force pushes; label `upstream-watch` instead of `rebase-break`.
**Done when:** `.fork/check.sh fe manifest` passes and `upstream-status.sh` reports against `.fork/UPSTREAM`.

### [x] S2 · New rules and docs
`PLAN.md` §0–§4 rewritten (branch model without rebase, rules D1–D10, upstream files changed), `AGENTS.md`,
`.claude/CLAUDE.md`, both READMEs, `REPO-SETUP.md`, the skills (`fork-new-feature`, `fork-add-migration`) and a new
`fork-port-upstream` skill. `.fork/UPSTREAM-PORTS.md` logs ports and any fork change to upstream tables.

### [x] S3 · Direct edits instead of overrides
- The H6 build-time overrides are gone: `frontend/pages/home/index.vue` is the house dashboard,
  `components/App/Logo.vue` and `HeaderText.vue` render the house mark.
- `public/favicon.svg` and `pwa-192x192.png` / `pwa-512x512.png` are the house icon; theme color is brick (`#9b3f30`).
- `gibson` and `gibson-night` are registered in `lib/data/themes.ts` (they now show in the profile theme picker), and
  `gibson-night` is in `darkThemes`, so the date picker and invite dialog go dark under Gibson Night.
- Fixed the one lint warning (`locales/zh-TW.test.ts`).
**Done when:** `.fork/check.sh fe manifest` passes and the production build has no box logo.

---

## Phase Y — optimization round (2026-12-05 audit)

### [x] Y1 · Audit: optimizations and improvements
A read-through of `internal/custom`, the `x_*` wiring in `app/api`, the custom layer, `pages/home/index.vue` and the
`x-*` workflows after the split. No code changed; the findings below are Y2–Y7, most important first.
- **Robustness:** Google Calendar calls have no timeout. Production never sets `gcal.Options.HTTPClient`, so oauth2 and
  the API client use `http.DefaultClient` (no timeout), and `ReconcileAll` / the queue run on the runner's context (no
  deadline). A stalled connection to Google would hang that run while it holds the group's `groupLock`, which blocks
  settings, calendar switch and disconnect for that group until a restart.
- **Frontend load:** Home runs four `await useAsyncData` calls one after another (a waterfall, five requests counting
  the "Whole House" lookup). It loads every project when it only shows `planning`/`in_progress` ones, and it calls
  `items.getTree({ withItems: true })`, which loads every item in the house just to count them per floor.
- **Backend queries:** `GET /projects?include_steps=false` (the board and Home) still loads every step row, notes
  included, and drops it in the handler. The recurring pass calls `maint.State` once per schedule (on every hourly pass,
  and again after every maintenance change through the hook). The ICS feed renders the calendar twice on each fetch
  (once with a fixed DTSTAMP for the ETag, once for the body).
- **Round trips:** the project page re-GETs the whole project after every write, even when the write already returns it
  (`PUT /projects/{id}`, reorder, entities).
- **Resilience:** `projects.Service.SweepOrphans` returns on the first group's error, so one bad group stops the
  sweep for every group after it (recurring's `EnsureAll` already joins per-group errors).
- **Dead code:** `projects.Repo.CompleteStep` is unused since completion became `ClaimStep` + `RecordStepMaintenance`;
  `Repo.StartProject` is used only by tests.
- **Considered, not proposed:** incremental Google sync with `syncToken` (Google doesn't allow it together with the
  `privateExtendedProperty` filter the reconciler relies on); text-search indexes for projects (`ContainsFold` over a
  personal-size table is cheap); chunking the `IN (...)` lists (SQLite allows 32766 variables, far above the fork's data).

### [x] Y2 · Timeouts for Google Calendar calls
- In `newGcalReconciler` (`app/api/x_gcal_register.go`), pass `gcal.Options{HTTPClient: &http.Client{Timeout: 30 * time.Second}}`.
- Give each reconcile run its own deadline (e.g. 5 min) in `Reconciler.runOne`, and the "Sync now" route as well, so
  nothing can hold `groupLock` indefinitely.
**Done when:** a test against `gcaltest` with a handler that never answers returns an error within the deadline, and a
settings update for that group succeeds afterwards (SQLite + Postgres).

**Status (2026-12-05):** done in the `gcal` package rather than in `x_gcal_register.go`, so every caller gets it.
`gcal.New` defaults `Options.HTTPClient` to a client with `DefaultHTTPTimeout` (30s), and `Service.Client` copies that
Timeout onto the authorized client (`oauth2.NewClient` keeps the transport but drops the Timeout). `ReconcilerOptions.RunTimeout`
(default `DefaultRunTimeout`, 5 min) bounds each run once the group lock is held; this covers the periodic sync, the
queue and "Sync now". Tests in `gcal/timeout_test.go` (SQLite + Postgres): the default timeout reaches the API client, a stalled
events call fails through the client timeout, and a stalled run ends at its deadline, records the error and frees the lock
for `UpdateSettings`. Without the fix, both stall tests hang until the test timeout.

### [ ] Y3 · Faster Home
- Start the Home fetches together (`Promise.all`, or `lazy: true` with per-section loading states) instead of one
  `await` after another.
- Ask for `status=planning&status=in_progress` (with `include_steps=false`) for the countdown.
- Floors: use the tree without items plus the locations list's `itemCount`, if that count matches what `countItems`
  shows today (check whether upstream's count includes sub-locations); otherwise keep the tree but say why.
**Done when:** Home makes its requests in parallel (checked in the browser's network panel or Playwright), the
countdown and floors show the same numbers as before, and `.fork/check.sh fe` passes.

### [ ] Y4 · Lighter project lists
- `ListFilter.WithSteps` (or a separate summary query): when false, skip `WithSteps` and compute the step counts and cost
  totals the DTO needs with one `GROUP BY project_id` query, so the board and Home don't read every step's notes.
**Done when:** `include_steps=false` returns the same progress and cost totals as `true` (test on both DBs), and the
step table is read once with aggregates rather than row by row.

### [ ] Y5 · Fewer queries in background passes and the ICS feed
- `upstream.Maintenance.States(ctx, gid, ids)`: one query for the open entries of every schedule in the group; use it in
  `recurring.ensureLocked`.
- ICS: render the body once and compute the ETag from the same events (e.g. hash the body with the DTSTAMP lines
  removed, or hash the event slice), instead of rendering twice.
**Done when:** the existing recurring and ICS tests pass unchanged on both DBs, and a test shows a group with N
schedules issues one state query per pass.

### [ ] Y6 · Use write responses on the project page
- `pages/x/projects/[id].vue`: when the write returns the project (update, reorder, entities), use it instead of
  calling `load()` again; for step writes, patch the step into the local project or reload, but not both. Keep the
  reload on errors (the current behavior that recovers from a stale page).
**Done when:** each successful write on the page makes one request (Playwright or network panel), and `.fork/check.sh fe`
passes.

### [ ] Y7 · Small cleanups
- `projects.Service.SweepOrphans`: carry on past a failing group and return `errors.Join` of the failures.
- Delete `projects.Repo.CompleteStep` (unused).
- `x-ci.yml`: `cache-dependency-path: backend/go.sum` (it keys on `go.mod`, which misses dependency-only changes).
**Done when:** `.fork/check.sh be be-pg lint` passes, with a test that a sweep failing on one group still sweeps the next.
