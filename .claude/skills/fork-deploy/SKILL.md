---
name: fork-deploy
description: Ship a merged salthepal/homebox fork change to the Unraid server (image tags, Postgres backup for custom migrations, env vars, post-deploy checks over Tailscale). Use when asked to deploy, roll back, or verify the running Homebox.
---

# Deploy the fork

- **Image:** every push to `custom` builds `ghcr.io/salthepal/homebox:custom` and `:custom-<sha>`
  (workflow `x-docker.yml`). Deploy by pinning `:custom-<sha>`, so a rollback is just the previous tag.
- **Who deploys:** the owner's home-lab agent (Babu/Hermes) or the owner. This repo does not deploy.
- **Reachability:** Tailscale Serve (`https://homebox.<tailnet>.ts.net`). See `.fork/README.md` → Deploying.

## Checklist
1. **New custom migration since the running tag?**
   ```bash
   git diff --name-only <running-sha>..<new-sha> -- backend/internal/custom/migrations
   ```
   If anything is listed, **back up Postgres first**: custom migrations are forward-only.
2. **New or changed `HBOX_X_*` variables?** Compare `.fork/manifest.json` → `env` between the two
   SHAs. Upstream also requires `HBOX_AUTH_API_KEY_PEPPER` (at least 32 bytes).
3. Pull and recreate the container with the new tag, keeping the existing env.
4. **Verify:**
   - `GET /api/v1/status` reports health true and the new build.
   - `GET /api/v1/x/ping` returns 401 without a token.
   - The log shows custom migrations as up to date.
   - `/x/projects` and `/x/calendar` load.
   - If Google is connected, press *Sync now* and expect "up to date".
5. **Known gotcha:** Unraid can reuse a cached image for a moving tag. Always pin `:custom-<sha>`.
