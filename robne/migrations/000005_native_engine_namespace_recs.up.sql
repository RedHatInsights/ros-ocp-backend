-- Live + historical namespace recommendation tables under native_engine.
-- End-state shape: no schedule_type (000193 / #516). Full composite PKs (no partial uniques).

CREATE TABLE IF NOT EXISTS native_engine.namespace_recommendation_sets (
    org_id                           TEXT NOT NULL,
    cluster_uuid                     UUID NOT NULL,
    namespace_name                   TEXT NOT NULL,
    term                             TEXT NOT NULL DEFAULT 'short',
    engine                           TEXT NOT NULL DEFAULT 'cost',

    namespace_id                     TEXT,

    rec_cpu_request_millicores       BIGINT,
    rec_cpu_limit_millicores         BIGINT,
    rec_memory_request_kib           BIGINT,
    rec_memory_limit_kib             BIGINT,

    current_cpu_request_millicores   BIGINT,
    current_cpu_limit_millicores     BIGINT,
    current_memory_request_kib       BIGINT,
    current_memory_limit_kib         BIGINT,

    variation_cpu_request_pct        INTEGER,
    variation_cpu_limit_pct          INTEGER,
    variation_memory_request_pct     INTEGER,
    variation_memory_limit_pct       INTEGER,

    notification_codes               SMALLINT[],
    confidence_level                 REAL,
    stale                            BOOLEAN NOT NULL DEFAULT false,

    estimated_savings_cents          BIGINT,
    estimated_cpu_savings_cents      BIGINT,
    estimated_memory_savings_cents   BIGINT,

    idle_state                       TEXT NOT NULL DEFAULT 'active',
    idle_since                       TIMESTAMPTZ,
    idle_duration_days               INTEGER,
    estimated_waste_cents            BIGINT NOT NULL DEFAULT 0,

    monitoring_start_time            TIMESTAMPTZ NOT NULL,
    monitoring_end_time              TIMESTAMPTZ NOT NULL,

    category                         TEXT,
    category_cpu                     TEXT,
    category_memory                  TEXT,

    expl_data_days                   INTEGER,
    expl_decay_half_life_hours       REAL,
    expl_cpu_cost_pct_mc             BIGINT,
    expl_cpu_perf_pct_mc             BIGINT,
    expl_cpu_usage_p95_mc            BIGINT,
    expl_cpu_usage_p50_mc            BIGINT,
    expl_cpu_usage_mean_mc           BIGINT,
    expl_cpu_adaptive_margin_bp      INTEGER,
    expl_cpu_trend_slope             REAL,
    expl_mem_cost_pct_kib            BIGINT,
    expl_mem_perf_pct_kib            BIGINT,
    expl_mem_usage_p95_kib           BIGINT,
    expl_mem_usage_p50_kib           BIGINT,
    expl_mem_usage_mean_kib          BIGINT,
    expl_mem_adaptive_margin_bp      INTEGER,
    expl_mem_trend_slope             REAL,
    expl_oom_count_sum               BIGINT,
    expl_oom_bump_applied            BOOLEAN,
    expl_cpu_floor_applied           BOOLEAN,
    expl_mem_floor_applied           BOOLEAN,
    expl_is_idle                     BOOLEAN,

    created_at                       TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at                       TIMESTAMPTZ NOT NULL,

    PRIMARY KEY (org_id, cluster_uuid, namespace_name, term, engine)
);

CREATE INDEX IF NOT EXISTS idx_ns_recs_namespace_id
    ON native_engine.namespace_recommendation_sets (namespace_id)
    WHERE namespace_id IS NOT NULL;

CREATE INDEX IF NOT EXISTS idx_ros_ns_org_cluster_stale_updated_at
    ON native_engine.namespace_recommendation_sets (org_id, cluster_uuid, stale, updated_at DESC);

CREATE INDEX IF NOT EXISTS idx_ns_org_updated
    ON native_engine.namespace_recommendation_sets (org_id, updated_at DESC)
    WHERE stale = false;

CREATE INDEX IF NOT EXISTS idx_namespace_recommendation_sets_idle_state
    ON native_engine.namespace_recommendation_sets (org_id, idle_state)
    WHERE idle_state <> 'active';

CREATE INDEX IF NOT EXISTS idx_ns_rec_sets_category
    ON native_engine.namespace_recommendation_sets (org_id, category)
    WHERE category IS NOT NULL;

-- Historical snapshots: no stale / savings columns (writer omits them).
CREATE TABLE IF NOT EXISTS native_engine.historical_namespace_recommendation_sets (
    org_id                           TEXT NOT NULL,
    cluster_uuid                     UUID NOT NULL,
    namespace_name                   TEXT NOT NULL,
    term                             TEXT NOT NULL,
    engine                           TEXT NOT NULL,
    created_at                       TIMESTAMPTZ NOT NULL,

    namespace_id                     TEXT,

    rec_cpu_request_millicores       BIGINT,
    rec_cpu_limit_millicores         BIGINT,
    rec_memory_request_kib           BIGINT,
    rec_memory_limit_kib             BIGINT,

    current_cpu_request_millicores   BIGINT,
    current_cpu_limit_millicores     BIGINT,
    current_memory_request_kib       BIGINT,
    current_memory_limit_kib         BIGINT,

    variation_cpu_request_pct        INTEGER,
    variation_cpu_limit_pct          INTEGER,
    variation_memory_request_pct     INTEGER,
    variation_memory_limit_pct       INTEGER,

    notification_codes               SMALLINT[],
    confidence_level                 REAL,

    monitoring_start_time            TIMESTAMPTZ,
    monitoring_end_time              TIMESTAMPTZ NOT NULL,

    expl_data_days                   INTEGER,
    expl_decay_half_life_hours       REAL,
    expl_cpu_cost_pct_mc             BIGINT,
    expl_cpu_perf_pct_mc             BIGINT,
    expl_cpu_usage_p95_mc            BIGINT,
    expl_cpu_usage_p50_mc            BIGINT,
    expl_cpu_usage_mean_mc           BIGINT,
    expl_cpu_adaptive_margin_bp      INTEGER,
    expl_cpu_trend_slope             REAL,
    expl_mem_cost_pct_kib            BIGINT,
    expl_mem_perf_pct_kib            BIGINT,
    expl_mem_usage_p95_kib           BIGINT,
    expl_mem_usage_p50_kib           BIGINT,
    expl_mem_usage_mean_kib          BIGINT,
    expl_mem_adaptive_margin_bp      INTEGER,
    expl_mem_trend_slope             REAL,
    expl_oom_count_sum               BIGINT,
    expl_oom_bump_applied            BOOLEAN,
    expl_cpu_floor_applied           BOOLEAN,
    expl_mem_floor_applied           BOOLEAN,
    expl_is_idle                     BOOLEAN,

    updated_at                       TIMESTAMPTZ NOT NULL,

    PRIMARY KEY (org_id, cluster_uuid, namespace_name, term, engine, created_at)
);
