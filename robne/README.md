# robne

ROBNE-only code and ops beside mainline/Kruize (`ros-ocp-backend` repo). PostgreSQL DDL lives in schema `native_engine` (name TBD) — not `public`.

| Path | Purpose |
|------|---------|
| [`migrations/`](migrations/) | golang-migrate SQL |
| [`Makefile`](Makefile) | `migrate-up` / `migrate-down` (not root `make db-migrate`) |
| [`featureflags/`](featureflags/) | Unleash: `rosocp.robne-enabled` per `orgId` |
| [`bootstrap.json`](bootstrap.json) | Local toggle definitions |
| [`scripts/docker-compose.yml`](scripts/docker-compose.yml) | Offline `unleash-edge` on `:3063` |

Details: [`migrations/README.md`](migrations/README.md). Architecture: [`docs/robne-arch-diagram.md`](docs/robne-arch-diagram.md).

## Database (from `robne/`)

```bash
make migrate-up
```

Targets `localhost:15432` / `postgres` by default (`DB_*` overrides). Version table: `robne_schema_migrations`. Needs `migrate` on PATH (root: `make install-golang-migrate-cli-tool`).

## Unleash (from `robne/`)

Start edge yourself: `docker compose -f scripts/docker-compose.yml up -d`

```bash
make unleash-query
```

`UNLEASH_URL`, `UNLEASH_TOKEN`, `ROBNE_FLAG`, `BOOTSTRAP_ORG` — see `Makefile`.

App: `featureflags.Init()` then `IsRobneIngestEnabled(orgID)` / `IsRobneAPIEnabled(orgID)`.