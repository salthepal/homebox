# Homebox: salthepal's edition

A personal Homebox, split from [sysadminsmedia/homebox](https://github.com/sysadminsmedia/homebox) (the home inventory
app) at v0.27.1 and extended for running a house: multi-step projects, recurring maintenance, calendar sync and a house
dashboard. It no longer follows upstream releases; upstream security and bug fixes are reviewed weekly and ported by hand.

Upstream's own README is [`README.md`](../README.md); its docs are at [homebox.software](https://homebox.software/en/).

## What it adds

| Feature | Where | In short |
|---|---|---|
| **House dashboard** | *Home* | A drawing of the house front, its facts, upstream's stats, active project countdowns, what's due this season, floors and rooms. |
| **Gibson themes** | Home → *Day / Night / Off* | Brick, slate and limestone (light) or soot and gaslight (night), drawn from the house itself. |
| **Projects** | *Upkeep → Projects*, and a tab on each item | Upgrades as ordered checklists with status, budget and costs. A finished step can log a maintenance entry. |
| **Recurring maintenance** | *Upkeep → Recurring*, and a tab on each item | "Every 3 months": always one upcoming entry; completing it schedules the next. |
| **Google Calendar sync** | *Upkeep → Calendar sync* | Maintenance and project steps mirrored to one shared calendar, without touching anyone else's events. |
| **Private ICS feed** | *Upkeep → Calendar sync* | A revocable, read-only `.ics` link for any calendar app. |

All of it is optional: with no extra settings, everything but Google Calendar works.

## Running it

Image: `ghcr.io/salthepal/homebox:custom` (pin `:custom-<sha>` to hold a version). Deployed on Unraid with Postgres and
reached over Tailscale. Settings, deploy steps and known limits: [`.fork/README.md`](../.fork/README.md).

## Branches

| Branch | What it is |
|---|---|
| `custom` | Default branch: the app. What gets deployed. |
| `main` | An exact mirror of upstream, kept only to port fixes from. Never committed to. |

## Working on it

New features live in their own paths (`backend/internal/custom/`, `frontend/layers/custom/`, `.fork/`); upstream files
are changed where it makes sense and listed in [`.fork/PLAN.md`](../.fork/PLAN.md) §4. Start with
[`.fork/AGENTS.md`](../.fork/AGENTS.md); run `.fork/check.sh all` before pushing.

## License

[AGPL-3.0](../LICENSE), like upstream. Homebox is by [sysadminsmedia](https://github.com/sysadminsmedia/homebox) and
its contributors.
