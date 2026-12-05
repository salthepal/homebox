# Homebox: salthepal's fork

A personal fork of [Homebox](https://github.com/sysadminsmedia/homebox), the home inventory app, extended for running
a house: multi-step projects, recurring maintenance, calendar sync and a house dashboard. It rebases cleanly onto
upstream, so upstream releases keep flowing in.

Upstream's own README is [`README.md`](../README.md); its docs are at [homebox.software](https://homebox.software/en/).

## What the fork adds

| Feature | Where | In short |
|---|---|---|
| **House page** | *House* in the nav | A drawing of the house front, its facts, project countdowns, what's due this season, floors and rooms. |
| **Gibson themes** | House page → *House style* | Brick, slate and limestone (light) or soot and gaslight (night), drawn from the house itself. |
| **Projects** | *Projects*, and a tab on each item | Upgrades as ordered checklists with status, budget and costs. A finished step can log a maintenance entry. |
| **Recurring maintenance** | *Recurring*, and a tab on each item | "Every 3 months": always one upcoming entry; completing it schedules the next. |
| **Google Calendar sync** | *Calendar* | Maintenance and project steps mirrored to one shared calendar, without touching anyone else's events. |
| **Private ICS feed** | *Calendar* | A revocable, read-only `.ics` link for any calendar app. |

All of it is optional: with no extra settings, everything but Google Calendar works.

## Running it

Image: `ghcr.io/salthepal/homebox:custom` (pin `:custom-<sha>` to hold a version). Deployed on Unraid with Postgres and
reached over Tailscale. Settings, deploy steps and known limits: [`.fork/README.md`](../.fork/README.md).

## Branches

| Branch | What it is |
|---|---|
| `custom` | Default branch: upstream plus the fork. What gets deployed. |
| `main` | An exact mirror of upstream. Never committed to. |

## Working on it

Fork code lives in its own paths (`backend/internal/custom/`, `frontend/layers/custom/`, `.fork/`); upstream files
change only at three one-line seams, so rebases stay small. Start with [`.fork/AGENTS.md`](../.fork/AGENTS.md); run
`.fork/check.sh all` before pushing.

## License

[AGPL-3.0](../LICENSE), like upstream. Homebox is by [sysadminsmedia](https://github.com/sysadminsmedia/homebox) and
its contributors.
