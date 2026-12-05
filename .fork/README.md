# Fork reference

salthepal's fork of [sysadminsmedia/homebox](https://github.com/sysadminsmedia/homebox). The landing page is
[`../.github/README.md`](../.github/README.md); this file covers the features in detail, settings, deploying and limits.

`main` mirrors upstream (never commit there); `custom` is `main` plus the fork, the default branch and what is deployed.
Other docs here: [`AGENTS.md`](AGENTS.md) (start here as an agent), [`PLAN.md`](PLAN.md) (design, rebase rules R1–R11),
[`TASKS.md`](TASKS.md) (history), [`API.md`](API.md) (routes), [`manifest.json`](manifest.json) (everything the fork adds,
checked in CI), [`REPO-SETUP.md`](REPO-SETUP.md) (GitHub and Google setup), [`SEAMS.txt`](SEAMS.txt) (the only upstream
files edited).

## Features

**Home page and Gibson themes** (`/home`, which replaces upstream's dashboard; `/x/house` redirects there). A drawing
of the house front; the house item's custom fields as facts (the first item named "Whole House" by default; the pencil
changes it); upstream's quick statistics; countdowns to active (planning or in-progress) projects with a target date;
recurring maintenance due in the next 90 days; floors (top-level locations, their rooms and item counts); upstream's
recently added items and tags. The *Day / Night / Off* switch next to the house name sets the whole app to **Gibson**
or **Gibson Night**; *Off* restores the previous theme. Per browser, like every theme. The house silhouette replaces
upstream's box logo in the sidebar, header and login pages. The fork's pages sit in one *Upkeep* group in the sidebar.

**Projects** (`/x/projects`, and a *Projects* tab on items). An ordered checklist of steps (`todo`, `doing`, `blocked`,
`done`, `skipped`) with budget, estimated and actual costs, and linked items. A step is done only through *Complete*;
with "log as maintenance" and a linked item that creates a real maintenance entry. A project starts when a step first
moves to `doing` and is never closed automatically. Costs: up to 2 decimals, 0 ≤ value < 1e12.

**Recurring maintenance** (`/x/recurring`, and a *Recurring* tab on items). A schedule keeps exactly one upcoming entry
in the item's maintenance log; completing it creates the next, counted from completion or on a fixed series. Skip,
pause, edit or delete.

**Google Calendar sync** (`/x/calendar`). Maintenance becomes all-day events on one existing shared calendar: `🔧` when
scheduled (with a reminder), `✅` when done; dated project steps become `📋`. Homebox only edits or deletes events it made
and marked, never the calendar. Connecting and settings are owner-only; anyone can *Sync now*. Syncs on changes
(debounced ~10 s), every 15 min, and on demand. Refresh tokens are encrypted at rest.

**Private ICS feed** (`/x/calendar`). A read-only `.ics` URL of the same events for any calendar app. The owner creates,
rotates or revokes it; the token is stored hashed and shown once. Up to 5000 events, `ETag`/304, rate-limited per IP.

## Settings

All optional, prefixed `HBOX_X_`. Without them everything but Google Calendar works, and `/x/calendar` lists what is missing.

| Variable | Purpose |
|---|---|
| `HBOX_X_PUBLIC_BASE_URL` | External URL (`https://homebox.<tailnet>.ts.net`), for the OAuth redirect and event links. |
| `HBOX_X_GOOGLE_CLIENT_ID`, `HBOX_X_GOOGLE_CLIENT_SECRET` | Your Google OAuth web client. |
| `HBOX_X_SECRET_KEY` | `openssl rand -base64 32`. Encrypts tokens, signs OAuth state; losing it means reconnecting Google. |
| `HBOX_X_GCAL_SYNC_INTERVAL` | Periodic sync, default `15m`, minimum `1m`. |

Upstream also requires `HBOX_AUTH_API_KEY_PEPPER` (32+ bytes).

## Deploying (Unraid, Postgres, Tailscale)

1. **Back up Postgres.** Custom migrations (`00001`–`00005`) are forward-only and kept in their own table,
   `x_goose_db_version`; they never touch upstream tables.
2. Pull `ghcr.io/salthepal/homebox:custom` (or pin `:custom-<sha>`) and set the variables above.
3. Google, once: [`REPO-SETUP.md`](REPO-SETUP.md) §7. Set the consent screen to **In production** (refresh tokens die
   after 7 days in Testing). Redirect URI: `<PUBLIC_BASE_URL>/api/v1/x/gcal/callback`.
4. Serve it over Tailscale (`tailscale serve --bg http://127.0.0.1:7745`). Only internet calendar services that fetch
   the ICS feed need more: expose just that path with Funnel on its own port, e.g.
   `tailscale funnel --bg --https=8443 --set-path=/api/v1/x/calendar http://127.0.0.1:7745/api/v1/x/calendar`.
5. Check: on `/x/calendar` connect Google, pick the calendar, *Sync now*, then add a maintenance entry.

## Where things live

```
backend/app/api/x_*.go           wiring into upstream's app; one seam in main.go
backend/internal/custom/         config/ migrations/ ent/ (own client), projects/ gcal/ ics/, upstream/ (adapters), api/
frontend/layers/custom/          Nuxt layer: pages/x/*, components, composables, locales, nav.ts, item-tabs.ts, theme CSS
.github/workflows/x-*.yml        fork CI, image build, upstream sync, rebase canary
```

## Working on the fork

Add new files; edit upstream only at the seams in `SEAMS.txt`; no new dependencies; never regenerate upstream's ent,
swagger or types; support Postgres and SQLite (full rules: [`PLAN.md`](PLAN.md) §2, enforced by `seam-guard.sh` in CI).
Branch from `custom`, open a draft PR into `custom`, squash-merge as `x(<area>): …`.

```bash
.fork/check.sh all        # or a subset: be | be-pg | lint | fe | seam | manifest
.fork/upstream-status.sh  # how far behind upstream
```

Keeping up with upstream: "Rebase procedure" in [`TASKS.md`](TASKS.md) and `REPO-SETUP.md` §8.

## Known limitations

- The ICS token is in the URL, and upstream's request log records paths; rotate it if log access is a concern.
- ICS rate limiting trusts `X-Forwarded-For` (rightmost) and `CF-Connecting-IP` only from loopback or private peers.
- Without Funnel, the ICS feed reaches tailnet devices only.
- Reconnecting with a different Google account can't remove the old account's events.
- Under Gibson Night, upstream's date picker and invite dialog stay light (they use upstream's dark-theme list).
- The real Google flow has been tested only against a fake; verify once after the first deploy.
