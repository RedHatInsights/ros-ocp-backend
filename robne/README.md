# robne

Nested ROBNE module inside `ros-ocp-backend` (parallel development on `robne-mvp`).

This directory owns ROBNE-only artifacts so they do not collide with mainline / Kruize paths.

| Path | Purpose |
|------|---------|
| [`migrations/`](migrations/) | golang-migrate SQL for the ROBNE schema (container + namespace MVP) |
| [`Makefile`](Makefile) | Local ROBNE migrate up/down (separate from root `make db-migrate`) |
| `deploy/` | Lab-only compose / Dockerfile / ClowdApp (added in later PRs) |

Schema **name** (`native_engine` today) is still TBD for final rename; DDL objects live in a dedicated PostgreSQL schema and do not alter `public` / Kruize tables.

### Local migrate (ROBNE only)

From `robne/`:

```bash
make migrate-up
make migrate-down          # one step
make migrate-down-all
make migrate-version
```

Defaults target the same local DB as legacy ROS (`db-ros` on `localhost:15432`, database `postgres`). ROBNE creates schema `native_engine` there and tracks versions in `robne_schema_migrations`; it does **not** run root `./migrations`. Override `DB_HOST` / `DB_PORT` / `DB_NAME` / etc. as needed. Install the CLI via root `make install-golang-migrate-cli-tool` if `migrate` is missing.

Root `go run rosocp.go db migrate up` / `make db-migrate` remain mainline-only until dual wiring is decided.

See [`migrations/README.md`](migrations/README.md) for apply/rollback and migration conflict guidelines.
