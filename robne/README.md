# robne

Nested ROBNE module inside `ros-ocp-backend` (parallel development on `robne-mvp`).

This directory owns ROBNE-only artifacts so they do not collide with mainline / Kruize paths.

| Path | Purpose |
|------|---------|
| [`migrations/`](migrations/) | golang-migrate SQL for the ROBNE schema (container + namespace MVP) |
| `deploy/` | Lab-only compose / Dockerfile / ClowdApp (added in later PRs) |

Schema **name** (`native_engine` today) is still TBD for final rename; DDL objects live in a dedicated PostgreSQL schema and do not alter `public` / Kruize tables.

See [`migrations/README.md`](migrations/README.md) for apply/rollback and migration conflict guidelines.
