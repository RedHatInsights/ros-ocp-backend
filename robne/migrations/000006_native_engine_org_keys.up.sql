-- Org key tables for list pagination / tag filter (container + namespace).

CREATE TABLE IF NOT EXISTS native_engine.org_container_keys (
    org_id         TEXT NOT NULL,
    cluster_uuid   UUID NOT NULL,
    namespace      TEXT NOT NULL,
    workload       TEXT NOT NULL,
    workload_type  TEXT NOT NULL DEFAULT '',
    container_name TEXT NOT NULL,
    last_reported  TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    resolved_tags  JSONB NOT NULL DEFAULT '{}',
    is_stale       BOOLEAN NOT NULL DEFAULT false,
    -- PK excludes cluster_uuid (000081 end-state).
    PRIMARY KEY (org_id, namespace, workload, container_name)
);

CREATE INDEX IF NOT EXISTS idx_ock_org_sorted
    ON native_engine.org_container_keys (org_id, namespace, workload, container_name);

CREATE INDEX IF NOT EXISTS idx_ock_tags
    ON native_engine.org_container_keys USING GIN (resolved_tags);

CREATE INDEX IF NOT EXISTS idx_ock_org_cluster
    ON native_engine.org_container_keys (org_id, cluster_uuid);

CREATE INDEX IF NOT EXISTS idx_ock_org_stale
    ON native_engine.org_container_keys (org_id)
    WHERE is_stale = true;

CREATE TABLE IF NOT EXISTS native_engine.org_namespace_keys (
    org_id         TEXT NOT NULL,
    cluster_uuid   UUID NOT NULL,
    namespace_name TEXT NOT NULL,
    last_reported  TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    resolved_tags  JSONB NOT NULL DEFAULT '{}',
    PRIMARY KEY (org_id, cluster_uuid, namespace_name)
);

CREATE INDEX IF NOT EXISTS idx_onk_org_sorted
    ON native_engine.org_namespace_keys (org_id, cluster_uuid, namespace_name);

CREATE INDEX IF NOT EXISTS idx_onk_tags
    ON native_engine.org_namespace_keys USING GIN (resolved_tags);

CREATE INDEX IF NOT EXISTS idx_onk_org_cluster
    ON native_engine.org_namespace_keys (org_id, cluster_uuid);
