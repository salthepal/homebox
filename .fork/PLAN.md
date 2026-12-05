# salthepal/homebox — plan (overview)

> **Agents: start with `.fork/AGENTS.md`; the rules below (§2) are binding. Work is tracked in `.fork/TASKS.md`, one task per PR.**
> Repo/GitHub settings that a human must click through are in `.fork/REPO-SETUP.md`.

## 0. What this is

- A **split** of `sysadminsmedia/homebox` (**upstream**), made on 2026-12-05 at upstream `4d19c9e` (just after v0.27.1),
  recorded in `.fork/UPSTREAM` (TASKS S1). Before that it was a rebase-on-top fork with rules R1–R11; §6–§9 were written then,
  and their R-numbers refer to those pre-split rules (kept as history, not binding).
- What it adds on top of upstream Homebox: **Projects** (multi-step upgrades), **Google Calendar sync** and a private
  **ICS feed** for maintenance, **recurring maintenance**, and a house dashboard with the **Gibson** themes and logo.
- Deployed on Unraid from `ghcr.io/salthepal/homebox:custom`, with Postgres. Reachable over Tailscale only (Tailscale Serve,
  `https://homebox.<tailnet>.ts.net`).

## 1. Branch model and flow

```
upstream/main ──sync (x-sync-main.yml, daily)──▶ main  (read-only mirror: where upstream fixes are ported from)
                                                  ┆  review + cherry-pick by hand (skill fork-port-upstream)
                                                  ▼
x/<feature> ──draft PR, squash-merge──▶ custom  (default branch, deployed)
                                                  │
                                          x-docker.yml ──▶ ghcr.io/salthepal/homebox:custom
```

| Branch | Purpose | Who writes |
|--------|---------|-----------|
| `main` | Exact mirror of upstream `main`. Never built or deployed; only read when porting a fix. | Only the sync workflow. |
| `custom` | The app. **Default branch.** Deploy source. Never force-pushed. | Squash merges from `x/*` PRs. |
| `x/<feature>` | One task from TASKS.md = one branch = one PR into `custom`. | Agents/you. Deleted on merge. |

- `custom` is **not** rebased onto `main` any more, and never merged with it. Upstream changes arrive only as reviewed,
  hand-ported commits (§2 D9).
- Squash-merge every PR with a conventional prefix (`x(projects): …`, `x(port): …`, `x(fork): …`).

## 2. Rules

Since the split, every file in the repo is ours to change, upstream's included. The rules that remain protect the
running database, the two supported databases, and the ability to keep taking upstream's security fixes.

| # | Rule | Why |
|---|------|-----|
| D1 | Work on a branch, open a **draft PR into `custom`**. **Never push to `main`** (mirror) and never force-push `custom`. | `custom` is what gets deployed; `main` must stay identical to upstream so fixes can be diffed and cherry-picked. |
| D2 | Upstream files may be edited directly. Still put new fork features where the existing ones live (`backend/internal/custom/`, `frontend/layers/custom/`) unless the change *is* an upstream screen or behavior (logo, home page, nav, themes). | Keeps the fork's own code easy to find, and keeps upstream areas recognizable when porting a fix into them. |
| D3 | **Database:** custom tables keep their `x_` prefix and their own goose table `x_goose_db_version`; add new tables as custom migrations, SQL only, in both `postgres/` and `sqlite3/`. Changing an **upstream** table (ent schema in `backend/internal/data/ent/schema` + a migration in `backend/internal/data/migrations`) is allowed, but as its own task, and the task must note it in `.fork/UPSTREAM-PORTS.md` (ported upstream migrations then need checking against it). No DB foreign keys from custom tables to upstream tables. | The live database already has both version tables. goose refuses out-of-order versions, so a later ported upstream migration can collide with one of ours. Upstream drops and recreates tables, so cross FKs can block migrations or cascade-delete our rows. |
| D4 | Code works on **Postgres (primary) and SQLite**, with tests for both (`.fork/check.sh be be-pg`). | Production is Postgres; upstream's tests and many users run SQLite. |
| D5 | **Dependencies:** a new Go or npm dependency needs a reason in the PR and goes in its own commit. Prefer the standard library and what is already there. | Smaller attack surface; every dependency is now ours to keep patched (Dependabot alerts stay on). |
| D6 | **Generated code** (`task generate`, `task swag`, `task typescript-types`, `task db:generate`) may be regenerated, deliberately, in its own commit with nothing else in it. Agents ask before running them (they stay in `.claude/settings.json`'s deny list). Custom handlers stay outside the swagger scan; their TS types are hand-written in the layer. | Regeneration rewrites hundreds of files; isolated commits keep reviews and later ports readable. |
| D7 | UI strings for fork features go in `frontend/layers/custom/locales/en.json`. `frontend/locales/*.json` may be edited now (Weblate no longer feeds this repo). | One place for the fork's own strings. |
| D8 | Workflows are ours. Fork workflows are `x-*.yml`; upstream's publishing workflows are deleted on `custom` and stay **disabled** in the Actions UI (the `main` mirror still has them, and a push to `main` would run them). | `docker-publish*` would push to the same ghcr package as `:custom`; `clear-stale-docker-images` deletes images. |
| D9 | **Upstream fixes:** `x-upstream-watch` (weekly) and `.fork/upstream-status.sh` list upstream commits since `reviewed` in `.fork/UPSTREAM`, flagging likely fixes and published advisories. Port what matters with the `fork-port-upstream` skill (one `x(port): …` PR, log it in `.fork/UPSTREAM-PORTS.md`), then move `reviewed` forward. | Without a rebase, security fixes only arrive if someone ports them. |
| D10 | Calls from custom Go code into upstream packages keep going through **adapters in `backend/internal/custom/upstream/`** where they exist today; new code may call upstream packages directly. | The adapters still isolate the custom features from upstream-area refactors. |

## 3. Layout

```
.claude/CLAUDE.md  .claude/skills/  .claude/hooks/  .claude/settings.json   # Claude Code entry point, playbooks, session hook
.fork/AGENTS.md  .fork/API.md  .fork/manifest.json  .fork/check.sh  .fork/upstream-status.sh   # tool-neutral agent tooling
.fork/                                 # PLAN.md, TASKS.md, REPO-SETUP.md, UPSTREAM (fork point + review marker), UPSTREAM-PORTS.md
.github/README.md                      # the GitHub landing page (shown before the root README.md, which is upstream's)
.github/workflows/x-*.yml              # fork CI; partial-*.yaml and e2e-partial.yaml are upstream's reusable pieces x-ci uses
backend/app/api/x_register.go          # package main: registerCustom(...), the entry point (+ x_gcal_register.go for the gcal wiring)
backend/app/api/x_*_test.go            # tests that need package main
backend/internal/custom/
  config/                              # HBOX_X_* env parsing (ardanlabs/conf)
  migrations/{postgres,sqlite3}/*.sql  # own goose FS, table x_goose_db_version
  migrations/migrations.go             # embed + Run(ctx, db, driver)
  ent/schema/*.go  ent/generate.go     # own ent client (generated code committed under ent/)
  upstream/                            # adapters onto upstream repos/services (D10)
  projects/                            # Feature 1: repo + service
  gcal/  gcal/gcaltest/                 # Feature 2: oauth, REST client, reconciler; in-memory fake Google for tests
  ics/                                 # ICS feed: writer, token store, rate limiter
  xtest/                               # shared test DB helpers (SQLite / Postgres)
  api/                                 # chi handlers for /api/v1/x
frontend/layers/custom/                # Nuxt layer (Nuxt 4.x auto-registers ~~/layers/*)
  nuxt.config.ts  pages/x/**  pages/item/[id]/index/projects.vue
  components/  composables/  lib/api/  locales/en.json  plugins/x-i18n.ts  nav.ts  item-tabs.ts
```

## 4. Upstream files the fork has changed

Since the split this list is informational (D2): it tells a porter where an upstream fix may not apply cleanly.

| File | Change |
|------|--------|
| `backend/app/api/main.go` | `registerCustom(app, cfg, router, chain, runner)` after `mountRoutes`/`NewRunner`: custom migrations, custom ent client, `/api/v1/x`, ent hooks, background tasks. |
| `frontend/layouts/default.vue` | `...customNavItems(t, route)` in the nav array (the "Upkeep" group). |
| `frontend/pages/item/[id]/index.vue` | `...customItemTabs(itemId)` in the item tabs. |
| `frontend/pages/home/index.vue` | Replaced by the house dashboard (TASKS H6, S3). Still uses upstream's `statistics.ts` / `table.ts` next to it. |
| `frontend/components/App/Logo.vue`, `HeaderText.vue` | The house mark instead of the box (S3). |
| `frontend/public/favicon.svg`, `pwa-*.png`, `app.vue` / `nuxt.config.ts` theme color | House icon, brick theme color (S3). |
| `frontend/lib/data/themes.ts`, `composables/use-theme.ts` | `gibson` and `gibson-night` registered (picker, dark list for the date picker). |
| `.github/workflows/` | Upstream's publishing and PR workflows deleted (D8). |
| `frontend/locales/zh-TW.test.ts` | Prettier fix (was the one lint warning). |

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
- **CI note:** `x-ci` triggers only for PRs whose base is `custom`. A stacked PR (base = another feature branch) gets no checks until it is retargeted; if retargeting does not start them, run `x-ci` via *Run workflow* on the branch.

