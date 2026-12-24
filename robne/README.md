# robne

ROBNE-only code and ops beside mainline/Kruize (`ros-ocp-backend` repo). PostgreSQL DDL lives in schema `native_engine` (name TBD) — not `public`.

| Path | Purpose |
|------|---------|
| [`migrations/`](migrations/) | golang-migrate SQL |
| [`Makefile`](Makefile) | `migrate-up` / `migrate-down` / `stream-happy-path` / `unleash-query` (not root `make db-migrate`) |
| [`testdata/`](testdata/) | Sample container/namespace CSVs for `make stream-happy-path` |
| [`internal/plugin/`](internal/plugin/) | Plugin registry and CSV dispatch |
| [`internal/core-plugins/`](internal/core-plugins/) | Container + namespace CSV ingestors (T2) |
| [`featureflags/`](featureflags/) | Unleash: `rosocp.robne-enabled` per `orgId` |
| [`bootstrap.json`](bootstrap.json) | Local toggle definitions |
| [`scripts/docker-compose.yml`](scripts/docker-compose.yml) | Offline `unleash-edge` on `:3063` |
| `deploy/` | Lab-only compose / Dockerfile / ClowdApp (added in later PRs) |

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

## Streaming happy path (T2 parse only)

From `robne/`:

```bash
make stream-happy-path
```

Streams [`testdata/ros-openshift-container-sample.csv`](testdata/ros-openshift-container-sample.csv) and [`testdata/ros-openshift-namespace-sample.csv`](testdata/ros-openshift-namespace-sample.csv) through the ROBNE parsers (no Kafka, no DB). Override paths with `CONTAINER_CSV=` / `NAMESPACE_CSV=` if needed.

## CSV download (T2 report processor)

`ProcessReport` fetches each upload URL via `utils.ReadCSVBodyFromUrl`. Configure these before running against real or `httptest` URLs:

| Variable | Required | Default | Purpose |
|----------|----------|---------|---------|
| `ROS_CSV_ALLOWED_HOSTS` | **Yes** | _(empty = all fetches blocked)_ | Comma-separated allowlist. Entries are `host` (ports 80/443 only) or `host:port` (exact port, e.g. lab MinIO). |
| `ROS_CSV_ALLOW_HTTP` | No | off (HTTPS only) | Set `true` / `1` / `yes` / `on` for trusted plaintext endpoints (local MinIO, tests). |
| `ROS_CSV_MAX_BODY_BYTES` | No | `104857600` (100 MiB) | Cap on downloaded body size. |
| `ROS_CSV_DOWNLOAD_TIMEOUT_SECS` | No | `120` | Per-request HTTP client timeout. |
| `ROS_MANIFEST_DOWNLOAD_WORKERS` | No | `2` | Max concurrent file fetches per upload message. |
| `ROS_ENABLED_PLUGINS` | No | _(all enabled)_ | If set, only these plugin names run (comma-separated allowlist). |
| `ROS_DISABLED_PLUGINS` | No | _(none)_ | Comma-separated deny list (ignored when `ROS_ENABLED_PLUGINS` is set). |

Security notes for downloads: no env HTTP proxy, redirects disabled, URL userinfo rejected, dial-time block of link-local/metadata addresses. Request cancel/deadline aborts the fetch. One file failure does not stop other files in the same message; failures are joined into the returned error (safe host/basename only in messages — no query tokens).
