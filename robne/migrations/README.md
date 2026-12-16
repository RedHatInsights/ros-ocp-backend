# ROBNE migrations (container + namespace MVP)

Numbered **golang-migrate** SQL for ROBNE digest + recommendation tables.

**Source:** RHINENG-30189 schema reference / design (Pau DDL = reference only; not Pau’s ~193 chain).  
**Scope:** container + namespace only. No GPU/node/PVC/VM/samples. No FKs to `public.workloads`.

## Files

| Migration | Creates |
|-----------|---------|
| `000001_native_engine_schema` | Schema + `digest_schedule_type` enum |
| `000002_native_engine_container_digests` | `daily_container_digests` + indexes + 3-month partitions |
| `000003_native_engine_namespace_digests` | `daily_namespace_digests` + indexes + 3-month partitions |
| `000004_native_engine_container_recs` | `recommendation_sets` + indexes |
| `000005_native_engine_namespace_recs` | `namespace_recommendation_sets`, `historical_namespace_recommendation_sets` + indexes |
| `000006_native_engine_org_container_keys` | `org_container_keys` + indexes |
| `000007_native_engine_org_namespace_keys` | `org_namespace_keys` + indexes |
| `000008_native_engine_partition_registry` | Digest-only registry + `ensure_range_partition` / `drop_ros_partition` (commented SRE grants) |

## Business hours (Decision A)

Digests keep `schedule_type` + enum (`all_hours` \| `business_hours`). **MVP writers emit `all_hours` only.** Dual-write of `business_hours` waits until customer BH config exists. Rec/history tables have no `schedule_type`.

## Apply / rollback (local)

Use a **separate** migrate path and version table from mainline so heads never collide.

Preferred (from `robne/`):

```bash
make migrate-up
make migrate-down          # one step
make migrate-down-all
make migrate-version
# Defaults = legacy db-ros (localhost:15432 / postgres). Override if needed:
# DB_PORT=5432 DB_NAME=rosocp make migrate-up
```

Or raw CLI:

```bash
# Same local DB as legacy ROS (db-ros). x-migrations-table keeps ROBNE history
# out of public.schema_migrations.
export DATABASE_URL='postgres://postgres:postgres@localhost:15432/postgres?sslmode=disable&x-migrations-table=robne_schema_migrations'

migrate -path ./migrations -database "$DATABASE_URL" up
migrate -path ./migrations -database "$DATABASE_URL" down 1   # or down -all for full rollback
migrate -path ./migrations -database "$DATABASE_URL" version
```

Mainline remains:

```bash
migrate -path ./migrations -database "$DATABASE_URL_MAIN" up
# uses default table: schema_migrations
```

`public.rh_accounts` / `public.clusters` stay shared (read-only for ROBNE). Do **not** recreate them here.

## Migration sync / conflict-resolution guidelines

These rules exist because `robne-mvp` develops in parallel with `main`.

1. **Two trees, two version tables**
   - `migrations/` → mainline / Kruize (`schema_migrations`)
   - `robne/migrations/` → ROBNE only (`robne_schema_migrations` via `x-migrations-table`)
   - ⚠️ **Never put ROBNE DDL into root `migrations/`.**

2. **Numbering**
   - ROBNE sequence starts at `000001` inside `robne/migrations/` and is independent of mainline `000001`–`000025+`.
   - Do not renumber ROBNE files to “continue” mainline versions.

3. **No edits to applied migrations**
   - Once a ROBNE migration is merged and may have been applied in shared envs, do not edit it. Add a new numbered file.

4. **Merge-back / rebase with `main`**
   - Root `migrations/` conflicts are resolved like any mainline change (prefer main’s history; append new mainline migrations only for Kruize/`public`).
   - `robne/migrations/` should not conflict with main unless main also grows a `robne/` tree — if that happens, keep ROBNE files under `robne/migrations/` and reconcile by filename + content review, not by merging into root `migrations/`.

5. **Shared DB safety**
   - All ROBNE objects are schema-qualified (`native_engine.*` until rename).
   - Downs drop only ROBNE objects created by this pack.
   - Never run Pau’s full fork migration chain against stage/prod RDS.

6. **Schema rename later**
   - If the team finalizes a name other than `native_engine`, add a dedicated migration (or coordinated replace before first shared-env apply). Document the rename in the PR that does it.

## Partition helpers (`000008`)

- **`native_engine.ensure_range_partition(parent_name, month_start)`** — create `parent_YYYYMM` if missing. Digest writers must call this when the insert month is outside the bootstrap window (current + 2 months). Wiring lands with ROBNE ingest (not this pack).
- **`native_engine.drop_ros_partition(tableDate)`** — drops only native_engine digest children whose range **end** (`max_rangeval`) is `<=` cutoff. Bound literals are quote-stripped before cast.
- **Grants:** commented stub in `000008` for SRE / AppSRE before stage/prod (role name TBD). Not applied yet.

## Explicitly out of scope (this pack)

- `recommendation_history` / `recommendation_quality`
- Any `public` DDL
- AutoMigrate runner / ClowdApp wiring / `robne/deploy` (later PRs)
- Housekeeper / cron wiring for `drop_ros_partition`
- Changing `org_container_keys` PK to include `cluster_uuid` (left as in 30189)
