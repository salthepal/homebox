---
name: fork-port-upstream
description: Review new upstream sysadminsmedia/homebox commits since the split and port the ones salthepal/homebox needs (security and bug fixes first) by hand, then log the port and move the review marker. Use when x-upstream-watch opens an issue, when upstream publishes a release or advisory, or when asked to "pull in upstream fixes".
---

# Port upstream fixes

The repo split from upstream at `fork_point` in `.fork/UPSTREAM` (TASKS S1). There is no rebase: upstream changes
arrive only as reviewed, hand-ported commits (PLAN §2 D9). `main` is a read-only mirror of upstream to port from.

## 1. See what's new
```bash
.fork/upstream-status.sh            # commits since `reviewed`, * = looks like a fix; latest release
git fetch origin main               # the mirror (x-sync-main keeps it current)
```
Also check published advisories: `gh api repos/sysadminsmedia/homebox/security-advisories --jq '.[] | "\(.ghsa_id) \(.severity) \(.published_at) \(.summary)"'`.

## 2. Decide per commit
| Kind | Default |
|---|---|
| Security fix, advisory, auth/session/upload/path handling | **Port.** |
| Bug fix in an area the fork uses unchanged | Port if it affects you (Postgres, the features you use). |
| Dependency bump with a CVE | Port the bump (not upstream's whole lockfile): `go get pkg@ver` / `pnpm up pkg@ver`. |
| Feature, refactor, UI change, translation | Skip unless the owner asks. |
| Upstream migration | Port only with its code, after checking `.fork/UPSTREAM-PORTS.md` for fork changes to the same tables. Keep upstream's filename/version: goose needs it in order with upstream's other migrations. |

Files the fork changed (PLAN §4) are where a cherry-pick may conflict; resolve by hand, keeping the fork's version
of the screen and taking upstream's fix.

## 3. Port
Branch from `origin/custom` (`x/port-<slug>` or the branch your harness assigns), then for each commit:
```bash
git cherry-pick -x <upstream-sha>    # -x records the upstream SHA in the message
```
If it doesn't apply, apply the fix by hand and note the upstream SHA in the commit message.
Never regenerate code in the same commit (D6); if the upstream commit includes regenerated files, re-run the generator
in a separate commit instead of cherry-picking generated output that doesn't match the tree.

## 4. Verify and record
```bash
.fork/check.sh all
```
- Add a row per port to `.fork/UPSTREAM-PORTS.md` (date, upstream SHA(s), what, PR, notes).
- Set `reviewed=` in `.fork/UPSTREAM` to the newest upstream commit you reviewed (ported or deliberately skipped).
- Draft PR into `custom` titled `x(port): <summary>`; say what was skipped and why. If the port touches a migration,
  say so: the owner backs up Postgres before deploying.
