# Fork API (`/api/v1/x`)

The fork's own routes. They are deliberately **not** in upstream's swagger (PLAN R7). This file is the
spec; `.fork/manifest.json` is the machine-readable route list, and `.fork/manifest-check.py` fails CI
if a route is registered in code but has no `### METHOD /path` section here (or the reverse).

## Conventions

- **Auth:** `user` routes take upstream's normal auth: `Authorization: Bearer <token>` (or the session
  cookie) plus an optional `X-Tenant: <group id>`. Every query is scoped to the caller's group. A row
  in another group answers **404**, as if it didn't exist. `owner` routes are `user` routes that
  answer **403** unless the caller owns the group.
- **JSON:** snake_case. Dates are `"YYYY-MM-DD"` (date-only, no time zone). Timestamps are RFC 3339.
  Money is a JSON number with at most 2 decimals, `0 <= x < 1e12`. More decimals or a negative value
  is a 400; values are never rounded.
- **Bodies:** exactly one JSON value, at most 1 MiB. Unknown fields are a 400 (every route with a body).
- **Errors:** upstream's error shape, `{"error": "<message>"}`, from one mapper shared by all features
  (`internal/custom/api/httpx.go`), with these statuses:
  - 400: validation
  - 401: not logged in
  - 403: not the owner
  - 404: missing or another group's
  - 409: conflict or not possible right now
  - 502: Google failed
- **Names/titles:** at most 255 bytes.

## Ping

### GET /api/v1/x/ping
Proves routing, auth, tenant and the custom DB. Response:
```json
{"ok": true, "group_id": "<uuid>", "schema": "<x_meta schema value>"}
```

## Projects

**Project object:**
```json
{"id","name","description","status","priority","target_date","budget","started_at","completed_at",
 "created_at","updated_at","steps":[Step],"entity_ids":["<uuid>"],"entities":[{"id","name"}],
 "progress":{"done":0,"total":0},"est_cost_total":0,"actual_cost_total":0,"all_steps_complete":false}
```
- `status` is one of `idea|planning|in_progress|on_hold|done|cancelled`.
- `priority` is `0..3`.
- `entities` lists only linked items that still exist.
- `progress.done` counts both done and skipped steps.

**Step object:**
```json
{"id","project_id","position","title","notes","status","due_date","est_cost","actual_cost","url",
 "entity_id","log_as_maintenance","maintenance_entry_id","completed_at","created_at","updated_at"}
```
`status` is one of `todo|doing|blocked|done|skipped`.

### GET /api/v1/x/projects
Lists the group's projects. Every query parameter is optional:
- `q`: name or description contains it, ignoring case (at most 255 bytes; `%` and `_` are literal).
- `status`: repeatable (`status=idea&status=planning`) or comma-separated (`status=idea,planning`); any of them.
- `entity_id`: only projects linked to this item.
- `sort`: `created` (default, newest first), `updated` (most recently changed first), `name` (A–Z, ignoring case),
  `priority` (urgent first) or `target_date` (soonest first, none last). Ties are newest first.
- `include_steps=false`: `steps` is `[]`, but `progress` and the cost totals still count every step (the board uses this).

An unknown status or sort, a bad `entity_id` or `include_steps` value is a 400. Response: `[Project]`.

### POST /api/v1/x/projects
Creates a project. Body:
```json
{"name","description","status","priority","target_date","budget","entity_ids"}
```
- `name` is required.
- `status` defaults to `idea`.
- `entity_ids` is optional. Every ID must be an item in the caller's group, or the request is a 400 and
  nothing is created.

Response: **201** `Project`.

### GET /api/v1/x/projects/{id}
Response: `Project`.

### PUT /api/v1/x/projects/{id}
Replaces the project's fields. Same body as create, except:
- Omitted `description`, `priority`, `target_date` and `budget` are **cleared**.
- Omitted or `""` `status` keeps the current status.
- Omitted or `null` `entity_ids` keeps the current links; a list replaces them; `[]` clears them.

Response: `Project`.

### DELETE /api/v1/x/projects/{id}
Deletes the project with its steps and links, in one transaction. Maintenance entries it created stay. Response: **204**.

### POST /api/v1/x/projects/{id}/steps
Adds a step at the end. Body:
```json
{"title","notes","status","due_date","est_cost","actual_cost","url","entity_id","log_as_maintenance"}
```
- `status` may not be `done` (use `/complete`).
- `entity_id` must be an item in the group.
- `url` must be an absolute `http(s)` link of at most 2048 bytes.
- `notes` (and a project's `description`) are capped at 64 KiB.
- The first step that moves to `doing` moves an `idea`/`planning` project to `in_progress`.

Response: **201** `Step`.

### PUT /api/v1/x/projects/{id}/steps/{stepId}
Replaces a step's fields (same body as add; omitted optional fields are cleared). Moving a step into
`done` is a 400. Moving one out of `done` (reopening it) is allowed: it clears `completed_at` and
`maintenance_entry_id`. The logged maintenance entry stays on the item as history, and completing the
step again logs a new one. Response: `Step`.

### DELETE /api/v1/x/projects/{id}/steps/{stepId}
Response: **204**.

### PATCH /api/v1/x/projects/{id}/steps/order
Reorders the steps. Body: `{"step_ids": ["<uuid>", ...]}`, which must hold every step of the project
exactly once. Response: `Project`.

### POST /api/v1/x/projects/{id}/steps/{stepId}/complete
Marks a step done. Body (all fields optional): `{"actual_cost": 12.5, "log_as_maintenance": true, "date": "2026-12-04"}`.
- `date` is the day the work was done, in the user's calendar, and it dates the maintenance entry. Without it, the server's
  current date is used, which can be a day off in the evening. It may be at most a day ahead of the server.
- `log_as_maintenance` defaults to the step's own flag.
- With it set, the step's item gets a completed maintenance entry: name = step title, description =
  notes plus "From project: …", cost = actual cost.
- Completing an already-done step is a **409**. Logging without an item is a 400.

Response: `Step`.

### PUT /api/v1/x/projects/{id}/entities
Replaces the linked items. Body: `{"entity_ids": ["<uuid>"]}`. Response: `Project`.

### GET /api/v1/x/entities/{entityId}/projects
Projects linked to an item. Response: `[Project]`.

## Google Calendar

**Status object:**
```json
{"enabled","missing":["HBOX_X_..."],"redirect_uri","connected","broken","google_email","calendar_id",
 "calendar_summary","include_completed","include_project_steps","reminder_minutes","last_sync_at","last_error",
 "can_manage"}
```
`can_manage` is true when the caller owns the group. Connecting, picking a calendar, changing settings and
disconnecting are **owner-only**; any member can see the status and press "Sync now".

### GET /api/v1/x/gcal/status
Response: `Status`. Works when Google isn't configured; `missing` then lists the variables to set.

### POST /api/v1/x/gcal/connect
**Owner.** Response: `{"url": "<Google consent URL>"}`. The browser goes there. **409** if Google isn't configured.

### GET /api/v1/x/gcal/callback
Auth: **signed state** (no bearer). This is the OAuth redirect target. It validates the state and the
caller's group membership, stores the encrypted refresh token, then redirects to
`/x/calendar?connected=1` or `/x/calendar?error=denied|state|membership|failed`.

### GET /api/v1/x/gcal/calendars
**Owner.** Response: `{"calendars": [{"id","summary","accessRole","primary"}]}`. Only calendars the account can
write to are listed.

### PUT /api/v1/x/gcal/settings
**Owner.** Partial update, body:
```json
{"calendar_id","include_completed","include_project_steps","reminder_minutes"}
```
- Every field is optional.
- `reminder_minutes` is `0..40320`.
- Changing the calendar first removes Homebox's events from the old calendar.

Queues a sync. Response: `Status`.

### POST /api/v1/x/gcal/disconnect
**Owner.** Body (optional): `{"remove_events": true}`. Removes only Homebox-owned events, never the calendar.
Response: `{"removed_events": 0, "remove_skipped": false}`.

### POST /api/v1/x/gcal/sync
Any member. Syncs now. Response:
```json
{"result":{"inserted","patched","deleted","relinked","unchanged"},"status":Status}
```
- When some entries failed, the same body comes back with `"error"` and status **502** (Google) or
  **500**.
- When the sync can't start (not connected, broken, no calendar), the response is `{"error"}` with
  404/409.

## ICS feed

### GET /api/v1/x/calendar/feed
Any member. Response: `{"exists", "created_at", "rotated_at"}`. Never includes the token.

### POST /api/v1/x/calendar/feed
**Owner.** Creates the feed token, or rotates it if one exists. Response: **201**
`{"url", "exists", "created_at", "rotated_at"}`. This is the only time the token is visible.
`url` is absolute when `HBOX_X_PUBLIC_BASE_URL` is set.

### DELETE /api/v1/x/calendar/feed
**Owner.** Revokes the feed. Response: **204**.

### GET /api/v1/x/calendar/{token}.ics
Auth: **token in the path** (no bearer). Response: `text/calendar` with the group's maintenance and
project steps, mapped exactly like Google Calendar sync:
- Maintenance: 🔧 scheduled (up to 2 years ahead), ✅ completed (within 365 days).
- Project steps with a due date: 📋 open (overdue ones stay, up to 2 years ahead), ✅ done (within 365 days).
  Skipped steps, open steps of cancelled projects, and done steps that logged a maintenance entry (that
  entry is already ✅) are left out. UID `project_step-<id>@homebox`.
- The Google Calendar options `include_completed` and `include_project_steps` apply when the group has a
  connection; otherwise both are on. Open events carry a 1-day reminder.
- At most 5000 events: maintenance first, then the steps nearest to today.
- Supports `ETag`/`If-None-Match` (304). Every response carries `Cache-Control: no-store`.
- Rate limit: 60/min per client IP, then 429.
- An unknown, revoked or orphaned token is a bare 404.

## Recurring maintenance

A schedule keeps **exactly one open upstream scheduled maintenance entry** on an item. When that entry is
completed (on the item's maintenance page, the API, or anywhere else), the next one is created: the ent hook
queues the group (2 s debounce) and the hourly `x-recurring` pass catches anything missed. Google Calendar
sync and the ICS feed show these entries like any other maintenance. Completed entries are never touched.

- `anchor: "completion"` (default): next due = completion date + interval.
- `anchor: "fixed"`: next due = the next date of the series (from the first due date) after both the due
  date and the completion. Month and year steps clamp to the month's end without drifting (Jan 31 → Feb 28 → Mar 31).
- An open entry deleted by hand counts as a skip. A deleted item removes its schedules (hourly pass).
- The open entry's description is the schedule's notes plus a `Recurring: every N units` line.

Schedule JSON: `{"id", "entity_id", "entity_name", "name", "description", "est_cost", "interval_n",
"interval_unit", "anchor", "summary", "next_date", "current_entry_id", "last_completed_date", "active",
"created_at", "updated_at"}`. `entity_name` is `""` once the item is gone; `summary` is English ("every 3 months").

Body (create and full-replace update), strict:
`{"entity_id", "name", "description", "est_cost", "interval_n", "interval_unit", "anchor", "next_date", "active"}`.
- Required: `entity_id` (an item of the caller's group), `name` (≤ 255 bytes), `interval_n` (1–999),
  `interval_unit` (`day|week|month|year`), `next_date` (`YYYY-MM-DD`, the first/next due date).
- `description` ≤ 2000 bytes; `est_cost` like project money; `anchor` defaults to `completion`.
- `active` omitted = `true` on create, unchanged on update. `false` pauses: the open entry is removed.

### GET /api/v1/x/recurring
Any member. Query `entity_id` (UUID) for one item's schedules. Ordered by `next_date`, then name.

### POST /api/v1/x/recurring
Any member. Response: **201** with the schedule; its first entry already exists (`current_entry_id`).

### GET /api/v1/x/recurring/{id}
Any member. Another group's schedule is 404.

### PUT /api/v1/x/recurring/{id}
Any member. A pending completion is processed first, then the open entry is replaced with one carrying the
new values (or removed when paused). Response: the schedule.

### DELETE /api/v1/x/recurring/{id}
Any member. Removes the schedule and its open entry; `?keep_entry=true` keeps the entry. Response: **204**.

### POST /api/v1/x/recurring/{id}/skip
Any member. Removes the open entry and moves `next_date` on by one interval (fixed: the next date of the
series). Response: the schedule.

