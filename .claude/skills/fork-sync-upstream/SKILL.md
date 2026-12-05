---
name: fork-sync-upstream
description: Bring the salthepal/homebox fork up to date with upstream sysadminsmedia/homebox (check drift, rebase custom onto main, resolve seam conflicts, verify). Use when asked to update from upstream, sync the fork, fix a rebase-break issue, or check whether upstream has new releases.
---

# Sync the fork with upstream

The model: `upstream/main` → `origin/main` (a pure mirror, kept by the `x-sync-main` workflow) → `custom`
(main + fork commits, rebased, never merged). Rules: `.fork/PLAN.md` §1–2.

## 1. Measure the drift (read-only)
```bash
.fork/upstream-status.sh          # human report; --json for machines, --short for one line
```
It lists the incoming commits and flags the ones that touch seam files, upstream ent schema and
migrations, packages our adapters import, dependency manifests, and the frontend files the layer
hooks into. **0 behind → stop, nothing to do.**

## 2. Decide who rebases
- **Preferred: the `x-rebase` workflow.** Dispatch it with `push: true` (the owner, or `gh api` if the
  session may). It rebases, runs `.fork/check.sh`, and force-pushes with a lease only if everything
  passes. If it fails it opens or updates a `rebase-break` issue that names the failing step.
- **Locally** (when x-rebase fails, or for a conflict): continue with step 3.

## 3. Local rebase
```bash
.fork/rebase.sh            # fetches, fast-forwards local main, rebases custom, runs .fork/check.sh all
```
- It never pushes `custom`, and it pushes `main` only with `--push-main`. **Agents never push `main`**:
  if `origin/main` is behind, ask the owner to run x-sync-main.
- `custom` is protected. Push the rebased branch to `x/rebase-<date>` and open a PR. Or, if the owner
  asks, give them the `git push --force-with-lease=custom:<old> origin custom` line the script prints.

## 4. Conflict playbook
| Where | What to do |
|---|---|
| A file in `.fork/SEAMS.txt` | Take upstream's version, then re-add our single spread/call + import (marked `// fork seam`). `git rerere` remembers it. |
| `backend/go.mod`, `go.sum`, `frontend/package.json`, `pnpm-lock.yaml` | Take **upstream's** side (`git checkout --theirs` during rebase means *ours* = upstream). Re-run `pnpm audit` and redo only the still-needed security overrides (TASKS X1). |
| Compile error in `backend/internal/custom/upstream/*` | Upstream changed an API. Fix the adapter only (R10). |
| Custom test fails after an upstream table change | An adapter query is stale, or R4 was broken. Fix our side. |
| `frontend/plugins/i18n.ts` or the API client changed | Check `layers/custom/plugins/x-i18n.ts` and `layers/custom/lib/api/client.ts`. |

## 5. Verify and report
```bash
.fork/check.sh all
.fork/upstream-status.sh --short    # should say 0 behind
```
Then summarize for the owner: new upstream version/tag, conflicts and how they were resolved, adapter
changes, and whether a deploy needs a Postgres backup (only if a **custom** migration changed;
upstream migrations run on upstream's own goose table).
