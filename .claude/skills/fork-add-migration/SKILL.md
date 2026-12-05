---
name: fork-add-migration
description: Add a database table or column for salthepal/homebox's custom features (goose SQL migration in both dialects, ent schema, regenerate the custom ent client safely, test on SQLite and Postgres). Use whenever custom code needs a schema change.
---

# Add a custom migration

Custom migrations use their **own** goose table `x_goose_db_version` and their own embedded FS (D3).
This skill is for custom tables. Changing an **upstream** table (its ent schema and a migration in
`backend/internal/data/migrations`) is allowed since the split, but as its own task: ask the owner first and log it
in `.fork/UPSTREAM-PORTS.md`, because a later ported upstream migration may collide with it.

1. **Number:** the next `0000N` after the highest file in `backend/internal/custom/migrations/postgres/`.
   Write **two** files with the same name, `0000N_x_<name>.sql`, one in `postgres/` and one in `sqlite3/`.
   Use SQL only; no Go migrations.
   ```sql
   -- +goose Up
   CREATE TABLE IF NOT EXISTS x_<name> (...);
   -- +goose Down
   DROP TABLE IF EXISTS x_<name>;
   ```
   - Postgres: `UUID`, `TIMESTAMPTZ`, `NUMERIC`, `BOOLEAN`, `BYTEA`.
   - SQLite: `uuid`/`text`, `datetime`, `real`, `bool`, `blob` (copy the style of `00002_x_projects.sql`).
   - Upstream IDs (`group_id`, `entity_id`, …) are plain UUID columns with **no FK**. FKs between our
     own `x_` tables are fine.
   - Never `ALTER` an upstream table.
2. **ent schema:** add or adjust `backend/internal/custom/ent/schema/<name>.go`, matching the SQL
   (`entsql.Annotation{Table: "x_<name>"}`).
   - Tables with a composite key and no ent edge may skip ent and use plain SQL, like `x_project_entities`.
3. **Regenerate the custom client** (from `backend/`):
   ```bash
   go generate ./internal/custom/ent && git checkout -- go.mod go.sum
   ```
   The generator touches `go.mod`/`go.sum`, and those changes must not be committed. The guard test
   `internal/custom/ent/guard` fails if generated code imports upstream's ent.
4. **Test both dialects:** `.fork/check.sh be be-pg`. `migrations_test` checks that the migrations apply
   twice and coexist with upstream's.
5. `.fork/manifest-check.py --write` (records the migration and table). Update PLAN §9 "As built".
6. In the PR body: **"Back up Postgres before deploying: migration 0000N is forward-only."**
