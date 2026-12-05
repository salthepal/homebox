# salthepal/homebox — fork plan (overview)

> **Agents: start with `.fork/AGENTS.md`; the rules below (§2) are binding. Work is tracked in `.fork/TASKS.md`, one task per PR.**
> Repo/GitHub settings that a human must click through are in `.fork/REPO-SETUP.md`.

## 0. What this fork is

- `sysadminsmedia/homebox` (**upstream**) → `salthepal/homebox:main` (**mirror**) → `salthepal/homebox:custom` (**our features**).
- Personal features only: **Projects** (multi-step upgrades), **Google Calendar sync** and a private **ICS feed** for maintenance,
  and **recurring maintenance** schedules.
- Deployed on Unraid from `ghcr.io/salthepal/homebox:custom`, with Postgres. Reachable over Tailscale only (Tailscale Serve, `https://homebox.<tailnet>.ts.net`).

## 1. Branch model and flow

```
upstream/main ──sync (x-sync-main.yml, daily)──▶ main  (pure mirror, never commit here)
                                                  │
                                    rebase (.fork/rebase.sh or x-rebase.yml)
                                                  ▼
x/<feature> ──draft PR, squash-merge──▶ custom  (default branch, deployed)
                                                  │
                                          x-docker.yml ──▶ ghcr.io/salthepal/homebox:custom
```

| Branch | Purpose | Who writes |
|--------|---------|-----------|
| `main` | Exact mirror of upstream `main`. Fast-forward only. | Only the sync workflow (or the GitHub "Sync fork" button). |
| `custom` | `main` + our commits on top. **Default branch.** Deploy source. | Squash merges from `x/*` PRs, plus force-push after a rebase. |
| `x/<feature>` | One task from TASKS.md = one branch = one PR into `custom`. | Agents/you. Deleted on merge. |

- **Rebasing custom onto main:** run periodically (after a sync brings new upstream commits, at least monthly). A weekly scheduled run of `x-rebase` does a trial run (no push) and opens a `rebase-break` issue if it breaks. Use `git rebase main`, never `git merge main`. That keeps our delta as a clean stack of feature commits on top of upstream.
- After a rebase, `custom` is force-pushed (`--force-with-lease`). Any open `x/*` branch must then be re-based: `git rebase --onto origin/custom <old-custom-sha> x/<feature>`.
- Squash-merge every PR with a conventional prefix (`x(projects): …`, `x(gcal): …`, `x(fork): …`). One commit per feature step makes rebase conflicts small and attributable.

## 2. The rebase contract (rules every change must follow)

The rule behind all of these: **add new files, don't edit upstream files.** Edits to upstream files conflict on rebase. New files almost never do.

| # | Rule | Why (what in this repo forces it) |
|---|------|-----------------------------------|
| R1 | All custom code lives in **custom-owned paths** (§3). Upstream files are edited only at the **seams** in `.fork/SEAMS.txt`, one line each. | Keeps rebase conflicts to a known handful of lines. `x-seam-guard` enforces it. |
| R2 | **Never add or change ent schemas in `backend/internal/data/ent/schema`**, and never regenerate upstream ent. Custom tables use their **own ent client** in `backend/internal/custom/ent`. | Regenerating upstream ent rewrites ~128 generated files, and they'd conflict on every rebase. |
| R3 | **Custom migrations use their own goose version table `x_goose_db_version`** and their own embedded FS. Never add files to `backend/internal/data/migrations/*`. SQL migrations only (no Go migrations: goose's Go registry is global). | goose refuses to start on out-of-order ("missing") versions. An upstream migration dated before ours would brick startup. |
| R4 | **No `ALTER` of upstream tables, and no DB foreign keys pointing at upstream tables.** Store upstream IDs (`group_id`, `entity_id`, `maintenance_entry_id`) as plain UUID columns. Clean up orphans in app code. FKs *between our own tables* are fine. | Upstream drops and recreates tables (`recreate_item_templates`, `merge_entities`, the items→entities rename). An FK to them can block upstream migrations or, with cascades, silently wipe our rows. |
| R5 | Tables are prefixed `x_`. API routes go under `/api/v1/x/...`. Env vars are prefixed `HBOX_X_`. Frontend routes go under `/x/...`. | No collisions with future upstream names. |
| R6 | **No new Go or npm dependencies** unless already in `backend/go.mod` / `frontend/package.json`. `golang.org/x/oauth2` and `ardanlabs/conf` are already there. Write the Calendar REST calls and ICS output by hand. | Upstream bumps deps constantly, so `go.sum` and `pnpm-lock.yaml` would conflict on every rebase. **Amended (X1):** version bumps, `pnpm.overrides` and lockfile changes for security fixes are allowed (seam-guard warns); adding a new dependency is still rejected. On rebase, take upstream's side of those files and re-check Dependabot. |
| R7 | Custom handlers are **not** in upstream swagger (they live in `backend/internal/custom/api`, outside the swag scan dirs). Don't run `task swag` / `task typescript-types` on custom changes. Custom TS types are hand-written in the layer. | `backend/app/api/static/docs/*` and `frontend/lib/api/types/*` are committed generated files. |
| R8 | UI strings live in `frontend/layers/custom/locales/en.json`, merged at runtime. **Never edit `frontend/locales/*.json`.** | Weblate rewrites those files constantly. |
| R9 | **Never edit upstream workflows.** Custom CI = `.github/workflows/x-*.yml`. Unwanted upstream workflows are disabled in the Actions UI. | Same conflict reason. |
| R10 | Calls into upstream Go code go through **adapters in `backend/internal/custom/upstream/`**, one file per upstream package. | When upstream changes a signature, the break is confined to one file, and CI catches it at compile time. |
| R11 | Custom code must work on **Postgres (primary) and SQLite**. Every custom migration exists in both `postgres/` and `sqlite3/`. Tests run on both. | Production is Postgres. Upstream supports both, and its tests default to SQLite. |

## 3. Layout (custom-owned paths)

```
.claude/CLAUDE.md  .claude/skills/  .claude/hooks/  .claude/settings.json   # Claude Code entry point, playbooks, session hook
.fork/AGENTS.md  .fork/API.md  .fork/manifest.json  .fork/check.sh  .fork/upstream-status.sh   # tool-neutral agent tooling
.fork/                                 # PLAN.md, TASKS.md, REPO-SETUP.md, SEAMS.txt, rebase.sh, seam-guard.sh
.github/README.md                      # the fork's GitHub landing page (shown before the root README.md, which stays upstream's)
.github/workflows/x-*.yml              # custom CI
backend/app/api/x_register.go          # package main: registerCustom(...), the entry point (+ x_gcal_register.go for the gcal wiring)
backend/app/api/x_*_test.go            # tests that need package main
backend/internal/custom/
  config/                              # HBOX_X_* env parsing (ardanlabs/conf)
  migrations/{postgres,sqlite3}/*.sql  # own goose FS, table x_goose_db_version
  migrations/migrations.go             # embed + Run(ctx, db, driver)
  ent/schema/*.go  ent/generate.go     # own ent client (generated code committed under ent/)
  upstream/                            # adapters onto upstream repos/services (R10)
  projects/                            # Feature 1: repo + service
  gcal/  gcal/gcaltest/                 # Feature 2: oauth, REST client, reconciler; in-memory fake Google for tests
  ics/                                 # ICS feed: writer, token store, rate limiter
  xtest/                               # shared test DB helpers (SQLite / Postgres)
  api/                                 # chi handlers for /api/v1/x
frontend/layers/custom/                # Nuxt layer (Nuxt 4.x auto-registers ~~/layers/*, no nuxt.config edit)
  nuxt.config.ts  pages/x/**  pages/item/[id]/index/projects.vue
  components/  composables/  lib/api/  locales/en.json  plugins/x-i18n.ts  nav.ts  item-tabs.ts
```

## 4. Seams (the only upstream edits). Source of truth: `.fork/SEAMS.txt`

| File | Exact change |
|------|--------------|
| `backend/app/api/main.go` | One line after `app.mountRoutes(router, chain, app.repos)` and `runner := graceful.NewRunner()`: `registerCustom(app, cfg, router, chain, runner)`. It runs custom migrations, opens the custom ent client on the same `*sql.DB`, mounts `/api/v1/x`, registers ent hooks, and adds background tasks. |
| `frontend/layouts/default.vue` | Spread `...customNavItems(t, route)` into the nav array (around the `/maintenance` entry), plus its import. |
| `frontend/pages/item/[id]/index.vue` | Spread `...customItemTabs(itemId)` into the tabs array (next to the `global.maintenance` tab), plus its import. |

Imports count as part of the seam. If upstream rewrites one of these areas, re-apply the single spread line. `git rerere` remembers the resolution.

**Build-time overrides (no upstream edit).** `frontend/layers/custom/nuxt.config.ts` swaps what a few upstream
imports and routes resolve to, leaving the upstream files untouched (so they never conflict on rebase):

| Upstream | Replaced by | How |
|---|---|---|
| `frontend/components/App/Logo.vue` (box logo) | `layers/custom/components/overrides/AppLogo.vue` (house mark) | Vite `resolveId` plugin, only for imports that resolve to upstream's file |
| `frontend/components/App/HeaderText.vue` (wordmark) | `layers/custom/components/overrides/AppHeaderText.vue` | same |
| route `/home` (`frontend/pages/home/index.vue`) | `layers/custom/components/overrides/HomePage.vue` | `pages:extend` hook sets the route's `file` |

On rebase, check these upstream paths still exist (if one moves, the override silently stops applying and upstream's
version shows again). `HomePage.vue` imports upstream's `pages/home/statistics.ts` and `table.ts`, so changes there
surface at typecheck.

## 5. Facts about upstream that the implementation relies on (verified 2026-11-27)

- **Migrations:** `backend/app/api/setup.go` `runMigrations` calls global `goose.Up` with the default table `goose_db_version`. Our runner must use a goose **Provider** with a custom store (`database.NewStore(<dialect>, "x_goose_db_version")`, `goose.WithStore`). Don't call the global `goose.SetTableName`, because it would affect upstream's runs.
- **Routes:** `backend/app/api/routes.go` uses `r.Route(prefix+"/v1", …)`, with `prefix="/api"`. The auth middleware stack is `a.mwAuthToken, a.mwTenant, a.mwRoles(RoleModeOr, authroles.RoleUser.String())` (+ `a.mwGroupOwner` for owner-only). These are methods on `*app` in package main, which is why `x_register.go` lives in package main. Mount ours with `router.Route("/api/v1/x", …)`, and add a test that proves both `/api/v1/status` and `/api/v1/x/ping` resolve (chi sub-router precedence).
- **Auth context:** `services.UseUserCtx(ctx)` gives the user, and the group/tenant ID comes from the `services.Context` (`GID`). Scope every query by group ID.
- **Background tasks:** `backend/app/api/recurring.go` uses `runner.AddPlugin(NewTask(name, interval, fn))`.
- **Maintenance:** `MaintenanceEntry` has `entity_id`, `date` (completed), `scheduled_date` (planned), `name`, `description`, `cost`. The repo publishes **no event-bus events** for it. Change detection = runtime ent hook (`<upstream ent client>.MaintenanceEntry.Use(...)`, no codegen needed) + periodic reconciliation.
- **Frontend:** Nuxt 4 (4.6.4 since X1), `ssr: false`, `components.dirs: []` (no component auto-import, so import explicitly). i18n is a plain `vue-i18n` plugin (`frontend/plugins/i18n.ts`), not `@nuxtjs/i18n`. The layer adds its messages with `setLocaleMessage(locale, {...existing, ...ours})` (`mergeLocaleMessage` throws on upstream's read-only module namespaces).
- **Docker:** the stock `Dockerfile` copies all of `frontend/` and builds the whole backend module, so layers and custom packages are included automatically.

## 6. Feature 1: Projects (multi-step upgrades)

A project ("Upgrade NAS to 10GbE") is an ordered checklist of steps, linked to one or more items, with a status lifecycle and cost tracking.

**Tables**
- `x_projects`: id uuid pk, group_id uuid, name varchar(255), description text, status (`idea|planning|in_progress|on_hold|done|cancelled`), priority int (0–3), target_date date null, budget numeric null, started_at / completed_at timestamptz null, created_at / updated_at.
- `x_project_steps`: id, project_id → `x_projects` ON DELETE CASCADE, position int, title varchar(255), notes text, status (`todo|doing|blocked|done|skipped`), due_date date null, est_cost / actual_cost numeric null, url text null, entity_id uuid null, log_as_maintenance bool default false, maintenance_entry_id uuid null, completed_at null, timestamps.
- `x_project_entities`: (project_id → `x_projects` CASCADE, entity_id uuid) PK both; index on entity_id.
- Index `x_projects(group_id, status)`.

**API** (`/api/v1/x`, userMW)
- `GET/POST /projects`, `GET/PUT/DELETE /projects/{id}` (create/update take optional `entity_ids`: omitted keeps links, a list replaces them; P5)
- `POST /projects/{id}/steps`, `PUT/DELETE /projects/{id}/steps/{stepId}`, `PATCH /projects/{id}/steps/order` (body: ordered step IDs)
- `POST /projects/{id}/steps/{stepId}/complete` (body: `{actual_cost?, log_as_maintenance?}`)
- `PUT /projects/{id}/entities` (replace links), `GET /entities/{entityId}/projects`

**Behavior**
- Project status auto-suggest: the first step moving to `doing` sets `in_progress`/`started_at` if the project is in idea/planning. All steps done or skipped → prompt (UI) to mark it `done`. Never auto-close silently.
- Completing a step with `log_as_maintenance` + `entity_id` creates an upstream maintenance entry via `upstream/maintenance.go` (name = step title, description = notes + "From project: …", cost = actual_cost, date = now) and stores `maintenance_entry_id`.
- Validate that every `entity_id` belongs to the caller's group (via adapter) before linking.
- Orphan sweeper (daily task): delete `x_project_entities` rows, and null `entity_id`/`maintenance_entry_id`, where the upstream row is gone.

**UI** (layer)
- Nav "Projects" → `/x/projects`: grouped by status (columns on desktop, sections on mobile). Card = name, progress `done/total`, cost actual-vs-budget, target date, linked item chips.
- `/x/projects/[id]`: header (status select, dates, budget), linked items picker, step checklist with inline edit, up/down reorder (no dnd lib, R6), complete dialog with "log as maintenance" toggle.
- Item page tab "Projects" → `/item/[id]/projects`: linked projects + "New project for this item".

## 7. Feature 2: Google Calendar sync for maintenance

**Decisions:** one **existing** shared household calendar, chosen from a picker. Completed maintenance **stays on the calendar with ✅**. Homebox is publicly reachable, so OAuth redirects work.

**Config (env, `HBOX_X_` prefix)**
- `HBOX_X_PUBLIC_BASE_URL`, e.g. `https://homebox.example.org`. Used for the OAuth redirect and event deep links.
- `HBOX_X_GOOGLE_CLIENT_ID`, `HBOX_X_GOOGLE_CLIENT_SECRET`
- `HBOX_X_SECRET_KEY`: 32-byte base64 key, AES-GCM for refresh tokens at rest. If unset, the feature is disabled and the UI says why.
- `HBOX_X_GCAL_SYNC_INTERVAL`, default `15m`.

**OAuth**
- Web-app client. Scopes `https://www.googleapis.com/auth/calendar.events` + `https://www.googleapis.com/auth/calendar.calendarlist.readonly`. `access_type=offline`, `prompt=consent`. State param = signed, short-lived, bound to user + group.
- Redirect URI: `{PUBLIC_BASE_URL}/api/v1/x/gcal/callback`. This endpoint can't use the Bearer middleware (it's a browser redirect), so it authenticates via the signed state.
- Consent screen must be **"In production"**. In Testing mode, refresh tokens die after 7 days.

**Tables**
- `x_gcal_connections`: group_id pk, connected_by uuid, google_email, calendar_id, calendar_summary, enc_refresh_token bytea/blob, include_completed bool default true, include_project_steps bool default true, reminder_minutes int default 1440, last_sync_at, last_error text, created_at/updated_at.
- `x_gcal_links`: id, group_id, source_type (`maintenance|project_step`), source_id uuid, event_id text, content_hash text, synced_at. Unique (group_id, source_type, source_id).

**Sync engine: reconciliation**
1. Desired set per group = maintenance entries in the group with `scheduled_date` or `date` set, plus (if enabled) project steps with `due_date`.
2. Each source maps to an event and a `content_hash`. Diff against `x_gcal_links`: no link → insert; hash changed → patch; link without a source → delete the event (only ours).
3. Triggers: (a) recurring task every `GCAL_SYNC_INTERVAL`; (b) a runtime ent hook on upstream `MaintenanceEntry` create/update/delete, plus our project-step writes, which enqueue a debounced (~10 s) reconcile for that group; (c) a "Sync now" button. Cascade deletes from item deletion bypass hooks, and (a) covers them.
4. Rebuild: if links are lost, list events with `privateExtendedProperty=homebox_source=homebox` and re-link by `homebox_id`.

**Shared-calendar safety (hard requirement):** Homebox only ever patches or deletes events whose ID is in `x_gcal_links` **and** which carry `extendedProperties.private.homebox_source=homebox`. Disconnect offers "remove Homebox events" (deletes only those). It never deletes or clears the calendar.

**Event mapping**
- Scheduled, not completed: all-day on `scheduled_date`. Title `🔧 {item name}: {task}`. Description = task description, est. cost, deep link `{PUBLIC_BASE_URL}/item/{entity_id}/maintenance`. Popup reminder `reminder_minutes`.
- Completed: all-day on `date`. Title `✅ {item name}: {task}`. Description adds actual cost. No reminders. (Entries logged as completed without a schedule also get a ✅ event, if `include_completed`.)
- Project step with due date: `📋 {project}: {step}` (✅ when done), linking to `/x/projects/{id}`.
- Errors: 401 / `invalid_grant` → mark the connection broken and show "Reconnect". 429 / 5xx → exponential backoff. 404/410 on patch → re-insert. Store `last_error`.

**UI:** `/x/calendar` settings page (link from the Projects page header and from nav). Includes Connect Google, connected account, calendar picker (calendarList filtered to `accessRole` writer/owner), options, last sync and last error, Sync now, and Disconnect (with optional "remove Homebox events").

**Later / optional:** read-only ICS feed (`/api/v1/x/calendar/{token}.ics`); two-way sync via `events.watch`; recurring maintenance.

## 8. Deployment (Unraid)

- Image: `ghcr.io/salthepal/homebox:custom` (pin to `:custom-<sha>` when you want to hold a version).
- Add the env vars from §7 to the Unraid template, alongside the existing Homebox/Postgres vars.
- Tailscale Serve in front of the container (TLS on the ts.net name). The OAuth callback is a normal browser request from the logged-in user, so it works from any tailnet device. Only the optional ICS feed, when it must be fetched by an internet calendar service, needs Tailscale Funnel for `/api/v1/x/calendar/` (README → Deploying).
- **Back up Postgres before the first deploy of each task that adds migrations.** Custom migrations are forward-only.

## 9. As built (2026-11-28, updated 2026-12-04)

All of §6 and §7, plus the optional ICS feed, are implemented and merged into `custom`. The design above stands. These are the places where
the implementation is more specific than, or differs from, the plan. See [`README.md`](README.md) for the user-facing summary.

- **Seams:** exactly the three in §4, unchanged (`main.go` call, nav spread, item-tabs spread). R6: no new dependencies; `go.mod`, `go.sum`, `package.json` untouched.
- **Migrations** (own table `x_goose_db_version`, both dialects): `00001` meta, `00002` projects, `00003` Google Calendar, `00004` ICS feed, `00005` recurring maintenance schedules (X8).
- **`x_project_entities`** has no ent schema (its composite key has no upstream edge to model); the repo reads and writes it with plain SQL on the same `*sql.DB`. Deleting a project also deletes its steps and links explicitly, so cleanup does not depend on SQLite's foreign-key pragma.
- **`x_gcal_connections`** gained a `broken` boolean (a revoked or expired token), used by the Reconnect state.
- **`x_ics_feeds`** (new): one row per group, only the SHA-256 of the token is stored.
- **Projects behaviour:**
  - A step is completed only through `POST .../complete`; create and plain edit reject `done` (400). Leaving `done` through an edit is allowed.
  - Completion claims the step atomically (conditional update) before the maintenance entry is created, so concurrent requests cannot create duplicates; the loser gets 409. A failed entry creation reverts the claim.
  - Auto-start (`idea`/`planning` to `in_progress`) is a narrow conditional update that fires only when a step transitions into `doing`, and runs in the same transaction as the step write.
  - Validation lives in the repo layer so every caller gets it: names/titles at most 255 bytes, money finite, 0 to <1e12, at most 2 decimals, request bodies exactly one JSON value.
  - Sweepers (daily): `x-projects-sweep` (links and step references to deleted items or maintenance entries), `x-gcal-sweep` (Google credentials of deleted groups), `x-ics-sweep` (ICS tokens of deleted groups).
- **Google Calendar behaviour beyond §7:**
  - OAuth callback revalidates group membership (the signed state alone is not enough). Disconnect revokes the Google grant only when no other group uses the same Google account.
  - Switching the target calendar first removes Homebox's events from the old calendar (a deleted old calendar counts as cleaned) and drops the links. Reconnecting with a different Google account drops the links; the old events cannot be removed.
  - Event inserts are never retried on 5xx (a retry could duplicate); 429 is retried. PATCH sends description and reminder overrides explicitly so they can be cleared. Owned duplicates of one source are deleted. The change hook defers to commit for transactional writes.
  - `POST /gcal/sync` returns the partial result together with the error (502) when some events fail.
  - Step events: `📋` on the due date; none for `skipped` steps; done steps follow `include_completed`; a done step that logged a maintenance entry has no step event of its own (the maintenance event covers it); cancelled projects keep their done steps' events and drop the rest.
- **ICS feed (§7 "Later / optional", built):** owner-only create/rotate/revoke, any member can read status (never the token); feed limited to 5000 events (completed within 365 days, scheduled within 2 years), `ETag`/304, `Cache-Control: no-store` on every response, per-IP rate limit with a capped bucket map. A token whose group no longer exists answers 404.
- **Recurring maintenance (X8):** package `internal/custom/recurring`, table `x_maintenance_schedules` (no FKs to upstream, R4). Each
  active schedule owns one open upstream scheduled entry (`current_entry_id`); compare-and-swap updates on that column plus a per-group
  lock make concurrent passes (ent hook queue, hourly `x-recurring`, API writes) create the next entry exactly once. Wiring is in
  `backend/app/api/x_recurring_register.go`. UI: item tab "Recurring" and `/x/recurring` (nav entry), both through the existing seams.
- **Not built:** two-way sync via `events.watch`.
- **Audit round X2–X10 (2026-12):**
  - X2: agent tooling: `.fork/check.sh` (the one check command, also run by CI), `upstream-status.sh`, `manifest.json` +
    `manifest-check.py`, `API.md`, `.fork/AGENTS.md`, `.claude/` skills and session hook, `x-fork-health` workflow.
  - X3: correctness: gcal writes under the reconciler's group lock, step completion dated by the user's local day, reopening a
    step forgets its maintenance entry, race-free step positions, http(s)-only step URLs, size caps, sweep of deleted groups' projects.
  - X4: one strict decoder and one error mapper for every feature (`api/httpx.go`); gcal management is owner-only.
  - X5: frontend `useAction`/`useConfirm`/`fmtDate` everywhere, server-side progress and totals, a11y fixes.
  - X6: project steps in the ICS feed. X7: project list search, status filter, item filter, sort, `include_steps=false`.
  - X8: recurring maintenance (above). X9: Tailscale-only deploy; the ICS limiter reads `X-Forwarded-For` from the local proxy.
- **CI note:** `x-ci` and `x-seam-guard` trigger only for PRs whose base is `custom`. A stacked PR (base = another feature branch) gets no checks until it is retargeted; if retargeting does not start them, run `x-ci` via *Run workflow* on the branch.

