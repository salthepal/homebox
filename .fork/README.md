# salthepal/homebox — fork guide

A personal fork of [sysadminsmedia/homebox](https://github.com/sysadminsmedia/homebox) with two extra features,
built so that the fork can keep tracking upstream with a clean rebase.

| Branch | What it is |
|--------|-----------|
| `main` | Exact mirror of upstream `main`. Never commit here. |
| `custom` | `main` + our features. Default branch, deployed. |

Docs in this folder: [`AGENTS.md`](AGENTS.md) (start here as an agent), [`API.md`](API.md), [`manifest.json`](manifest.json), [`PLAN.md`](PLAN.md) (design and the rebase rules R1–R11, with an "as built" section),
[`TASKS.md`](TASKS.md) (task history and status notes), [`REPO-SETUP.md`](REPO-SETUP.md) (GitHub and Google setup),
[`SEAMS.txt`](SEAMS.txt) (the only upstream files we edit). Agent instructions: [`../.claude/CLAUDE.md`](../.claude/CLAUDE.md).

## What the fork adds

### Projects (multi-step upgrades)
A project ("Upgrade NAS to 10GbE") is an ordered checklist of steps with a status, a budget, estimated and actual costs, and
linked items.

- **UI:** *Projects* in the nav (`/x/projects`, board by status with search, status filters and sort, all kept in the URL;
  `/x/projects/<id>`, detail with reorder, edit and complete
  dialogs) and a *Projects* tab on every item page (`/item/<id>/projects`) with "New project for this item".
- **Steps** are `todo`, `doing`, `blocked`, `done` or `skipped`. A step becomes done **only** through *Complete*
  (`POST .../complete`), never through a plain edit. Completing a step with "log as maintenance" and a linked item creates a
  real maintenance entry on that item ("From project: …") with the actual cost. Completing twice returns 409.
- A project moves from idea or planning to in progress when a step first moves to `doing`. It is never closed automatically;
  when every step is done or skipped the UI asks whether to mark it done.
- Costs: at most 2 decimals, 0 ≤ value < 1e12 (rejected, not rounded). Names and titles: at most 255 bytes.

### Google Calendar sync for maintenance
Maintenance entries (scheduled and completed) are mirrored to **one existing shared Google calendar** chosen on `/x/calendar`.

- Scheduled entry: all-day `🔧 <item>: <task>` on the scheduled date with a popup reminder (default 1 day before).
  Completed: `✅ …` on the completion date, no reminder. Project steps with a due date become `📋 <project>: <step>` (✅ when done).
  Options: include completed, include project steps, reminder minutes.
- **Shared-calendar safety:** Homebox only patches or deletes events that are in its link table **and** carry its private
  marker. It never clears or deletes the calendar. Disconnect can optionally remove only Homebox's own events.
- Connecting, choosing the calendar, changing options and disconnecting are **owner-only**; any member can press *Sync now*.
- Sync triggers: a change hook on maintenance entries and project writes (debounced about 10 s), a periodic sync (default 15 min),
  and *Sync now*. A group deleted in Homebox has its Google credentials swept daily.
- Refresh tokens are encrypted at rest (AES-GCM). The OAuth callback revalidates group membership.

### Private ICS feed (optional)
A read-only `.ics` URL of the group's maintenance schedule and dated project steps for any calendar app, independent of
Google (mapped like the Google sync, honouring its options when a connection exists). The group **owner**
creates, rotates or revokes it on `/x/calendar`; the token is stored hashed and shown once. At most 5000 events
(completed within 365 days, scheduled within 2 years), `ETag`/304 support, rate-limited per IP.

### Recurring maintenance
"Replace the furnace filter every 3 months." A schedule keeps exactly one upcoming entry in an item's normal maintenance
log; mark it done there and the next one appears (counted from the completion date, or on a fixed series such as the 1st
of every month). Skip, pause, edit or delete from the *Recurring* tab on an item or the *Recurring* page (`/x/recurring`).
Google Calendar and the ICS feed show the entries like any other maintenance.

### House page and the "Gibson" theme
`/x/house` (nav: *House*) is a front page for the house: a drawing of the front, the house item's custom fields as facts
(it picks the first item named "Whole House"; the pencil changes it), countdowns to open projects with a target date,
recurring maintenance due in the next 90 days, and floors (top-level locations with their rooms and item counts).
Its *House style* card switches the whole app to **Gibson** (brick, slate, limestone) or **Gibson Night** (soot and
gaslight), styled on the house; *Off* restores the previous theme. The choice is per browser, like every theme.

## Configuration (environment variables)

All custom settings use the `HBOX_X_` prefix. Everything is optional; with nothing set Projects and the ICS feed work and
Google Calendar shows which variables are missing.

| Variable | Purpose |
|----------|---------|
| `HBOX_X_PUBLIC_BASE_URL` | External URL, e.g. `https://homebox.<tailnet>.ts.net` (the Tailscale Serve name). Used for the OAuth redirect and event deep links. |
| `HBOX_X_GOOGLE_CLIENT_ID` / `HBOX_X_GOOGLE_CLIENT_SECRET` | Your own Google OAuth web client. |
| `HBOX_X_SECRET_KEY` | 32 bytes, base64 (`openssl rand -base64 32`). Encrypts refresh tokens and signs OAuth state. Losing it means reconnecting Google. |
| `HBOX_X_GCAL_SYNC_INTERVAL` | Periodic sync, default `15m`, minimum `1m`. |

Upstream also needs `HBOX_AUTH_API_KEY_PEPPER` (at least 32 bytes) or the server refuses to start.

## Deploying (Unraid, Postgres)

1. **Back up Postgres.** Custom migrations are forward-only. `00002` (projects), `00003` (Google Calendar), `00004`
   (ICS feed) and `00005` (recurring maintenance) are new relative to the first fork deploy. They live in their own version table (`x_goose_db_version`) and
   never touch upstream tables.
2. Pull `ghcr.io/salthepal/homebox:custom` (pin `:custom-<sha>` to hold a version) and add the variables above to the template.
3. Google (once): follow [`REPO-SETUP.md`](REPO-SETUP.md) §7. The consent screen must be **In production**, or refresh tokens
   expire after 7 days. Redirect URI: `<PUBLIC_BASE_URL>/api/v1/x/gcal/callback`.
4. Reachability is **Tailscale only**: Tailscale Serve terminates TLS on `homebox.<tailnet>.ts.net` and proxies to the
   container's port (e.g. `tailscale serve --bg http://127.0.0.1:7745` on the Unraid host). Everything, including the Google
   OAuth callback (a normal logged-in browser request), works from tailnet devices.
   - **ICS feed:** tailnet devices can subscribe as is. A calendar *service* that fetches from the internet (Google Calendar's
     "From URL", iCloud) can't reach the tailnet; for that, expose **only** the feed path with Tailscale Funnel, on a port
     of its own so the rest of the site stays private, for example
     `tailscale funnel --bg --https=8443 --set-path=/api/v1/x/calendar http://127.0.0.1:7745/api/v1/x/calendar`
     (check `tailscale funnel --help` for your version). The subscription URL is then the one shown on `/x/calendar` with
     `:8443` added to the host. The feed is protected by its unguessable token, rate limiting and revocation.
   - The rate limiter keys on the client address that Tailscale Serve/Funnel appends to `X-Forwarded-For` (trusted only
     from loopback/private peers, i.e. the local proxy).
5. Check: open `/x/calendar`, connect Google, pick the household calendar, press *Sync now*, and create a maintenance entry.

## Where things live

```
backend/app/api/x_*.go              wiring into upstream's app (registerCustom, sweepers); one seam in main.go
backend/internal/custom/
  config/ migrations/ ent/          HBOX_X_* config, own goose table, own ent client (separate from upstream's)
  projects/ gcal/ ics/              feature code (repo + service, OAuth + REST client + reconciler, feed)
  upstream/                         the only code that calls upstream packages (one adapter file per package)
  api/                              /api/v1/x/* handlers (not in upstream's swagger)
frontend/layers/custom/             Nuxt layer: pages/x/*, components, composables, locales/en.json, nav.ts, item-tabs.ts
.github/workflows/x-*.yml           fork CI, image build, upstream sync and rebase canary
```

API surface (all under `/api/v1/x`, snake_case JSON, authenticated like upstream unless noted):
`GET /ping`; projects: `GET|POST /projects`, `GET|PUT|DELETE /projects/{id}`, `POST /projects/{id}/steps`,
`PUT|DELETE /projects/{id}/steps/{stepId}`, `PATCH /projects/{id}/steps/order`, `POST /projects/{id}/steps/{stepId}/complete`,
`PUT /projects/{id}/entities`, `GET /entities/{entityId}/projects` (project create/update also accept optional `entity_ids`); Google: `GET /gcal/status`, `POST /gcal/connect`,
`GET /gcal/calendars`, `PUT /gcal/settings`, `POST /gcal/disconnect`, `POST /gcal/sync`, `GET /gcal/callback` (no bearer, signed state);
ICS: `GET|POST|DELETE /calendar/feed`, `GET /calendar/{token}.ics` (no auth, token only).

## Working on the fork

The rules are in [`PLAN.md`](PLAN.md) §2. In short: add new files, do not edit upstream files (the only exceptions are the
three seams in `SEAMS.txt`: an import plus one call or spread each), no new dependencies, nothing in upstream's ent schema, migrations, swagger or
locales, and everything must work on Postgres **and** SQLite. `.fork/seam-guard.sh` enforces this and runs in CI.

```bash
.fork/check.sh all        # seam guard, manifest, backend on SQLite + Postgres, golangci-lint, frontend lint/typecheck/tests
.fork/check.sh be fe      # or any subset: be | be-pg | lint | fe | seam | manifest
.fork/upstream-status.sh  # how far behind upstream, and what incoming changes touch
```

Agents: start with [`AGENTS.md`](AGENTS.md). The API spec is [`API.md`](API.md); everything the fork adds is listed in
[`manifest.json`](manifest.json) (checked against the code in CI).

Workflow for a change: branch `x/<slug>` from `custom`, open a draft PR into `custom`, squash-merge with an `x(<area>): …`
title. Branches are deleted after merge. Keeping up with upstream: see "Rebase procedure" in `TASKS.md` and §8 of `REPO-SETUP.md`.

## Known limitations

- The ICS feed token is part of the URL, and upstream's request logger writes request paths. Anyone with log access can read
  it. Rotate the token if that matters. A log-redaction seam would fix it but needs an extra upstream edit.
- Rate limiting for the ICS feed trusts the rightmost `X-Forwarded-For` entry (Tailscale Serve/Funnel) and `CF-Connecting-IP`
  (a Cloudflare tunnel) only from loopback/private peers. Behind another proxy on a private network, make sure it appends
  the client to `X-Forwarded-For` and strips client-supplied `CF-Connecting-IP`.
- Without Funnel the ICS feed is reachable only from tailnet devices.
- Reconnecting a group with a **different** Google account drops the links but cannot remove the old account's events
  (the old credentials are gone). They stay on that calendar.
- Project money is formatted in the group's currency; project step dates are date-only (no time zone).
- The real Google flow has only been tested against an in-memory fake. Verify once after the first deploy.
