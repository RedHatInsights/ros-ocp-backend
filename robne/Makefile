# ROBNE-only migrations. Does not touch root ./migrations or schema_migrations.
# Usage (from this directory):
#   make migrate-up
#   make migrate-down
#   make migrate-down-all
#   make migrate-version
#
# Defaults match legacy local db-ros (scripts/docker-compose.yml + app config):
# same container/DB; ROBNE only adds schema native_engine + robne_schema_migrations.
# Override DB_* as needed. Requires golang-migrate CLI (`migrate` on PATH,
# or set MIGRATE=... / place binary at ../bin/migrate from repo root).

DB_HOST     ?= localhost
DB_PORT     ?= 15432
DB_NAME     ?= postgres
DB_USER     ?= postgres
DB_PASSWORD ?= postgres
DB_SSLMODE  ?= disable

MIGRATE     ?= $(shell command -v migrate 2>/dev/null || echo ../bin/migrate)
MIGRATIONS  := ./migrations
VERSION_TBL := robne_schema_migrations

DATABASE_URL ?= postgres://$(DB_USER):$(DB_PASSWORD)@$(DB_HOST):$(DB_PORT)/$(DB_NAME)?sslmode=$(DB_SSLMODE)&x-migrations-table=$(VERSION_TBL)

UNLEASH_URL     ?= http://localhost:3063
UNLEASH_TOKEN   ?= rosocp:dev.token
ROBNE_FLAG      ?= rosocp.robne-enabled
BOOTSTRAP_ORG   ?= 3340851

REPO_ROOT := ..

CONTAINER_CSV ?= robne/testdata/ros-openshift-container-sample.csv
NAMESPACE_CSV ?= robne/testdata/ros-openshift-namespace-sample.csv

.PHONY: migrate-up migrate-down migrate-down-all migrate-version migrate-force unleash-query stream-happy-path

# Requires jq; unleash-edge already running on UNLEASH_URL.
unleash-query:
	@curl -sf -H "Authorization: $(UNLEASH_TOKEN)" "$(UNLEASH_URL)/api/client/features" | \
		jq -e --arg n "$(ROBNE_FLAG)" '.features[] | select(.name == $$n and .enabled == true)' >/dev/null
	@curl -sf -H "Authorization: $(UNLEASH_TOKEN)" "$(UNLEASH_URL)/api/client/features" | \
		jq -e --arg n "$(ROBNE_FLAG)" --arg org "$(BOOTSTRAP_ORG)" \
		'([.features[] | select(.name == $$n) | .strategies[].constraints[]? | select(.contextName == "orgId") | .values[]] | index($$org)) != null' >/dev/null
	@printf 'OK: \033[1m%s\033[0m enabled; org \033[1m%s\033[0m in constraints\n' "$(ROBNE_FLAG)" "$(BOOTSTRAP_ORG)"

migrate-up:
	$(MIGRATE) -path $(MIGRATIONS) -database "$(DATABASE_URL)" up

migrate-down:
	$(MIGRATE) -path $(MIGRATIONS) -database "$(DATABASE_URL)" down 1

migrate-down-all:
	$(MIGRATE) -path $(MIGRATIONS) -database "$(DATABASE_URL)" down -all

migrate-version:
	$(MIGRATE) -path $(MIGRATIONS) -database "$(DATABASE_URL)" version

# Example: make migrate-force VERSION=7
migrate-force:
	@test -n "$(VERSION)" || (echo "VERSION required, e.g. make migrate-force VERSION=7" && exit 1)
	$(MIGRATE) -path $(MIGRATIONS) -database "$(DATABASE_URL)" force $(VERSION)

# Happy-path streaming parse of sample container + namespace CSVs (T2; no Kafka/DB).
# Run from robne/: make stream-happy-path
stream-happy-path:
	cd $(REPO_ROOT) && go run ./robne/cmd/stream-happy-path \
		-container $(CONTAINER_CSV) \
		-namespace $(NAMESPACE_CSV)
