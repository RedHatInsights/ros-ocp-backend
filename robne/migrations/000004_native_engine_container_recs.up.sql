-- Live container recommendation_sets under native_engine.
-- Full composite PK; no workload_id / JSONB recommendations; no FK to public.workloads.
-- GPU idle stubs (has_gpu, gpu_idle_state) kept for AggregateNamespaceIdleState.

CREATE TABLE IF NOT EXISTS native_engine.recommendation_sets (
    org_id                           TEXT NOT NULL,
    cluster_uuid                     UUID NOT NULL,
    namespace                        TEXT NOT NULL,
    workload                         TEXT NOT NULL,
    workload_type                    TEXT NOT NULL,
    container_name                   TEXT NOT NULL,
    term                             TEXT NOT NULL DEFAULT 'short',
    engine                           TEXT NOT NULL DEFAULT 'cost',

    container_id                     TEXT,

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

    pod_count_min                    INTEGER,
    pod_count_max                    INTEGER,
    pod_count_avg                    INTEGER,
    desired_replicas                 INTEGER,
    available_replicas               INTEGER,
    recommended_replicas             INTEGER,
    replica_confidence               TEXT,
    replica_explanation              TEXT,

    estimated_savings_cents          BIGINT,
    estimated_cpu_savings_cents      BIGINT,
    estimated_memory_savings_cents   BIGINT,

    idle_state                       TEXT NOT NULL DEFAULT 'active',
    idle_since                       TIMESTAMPTZ,
    idle_duration_days               INTEGER,
    estimated_waste_cents            BIGINT,
    peak_cpu_millicores              INTEGER,
    peak_memory_bytes                BIGINT,

    has_gpu                          BOOLEAN NOT NULL DEFAULT FALSE,
    gpu_idle_state                   TEXT NOT NULL DEFAULT 'active',

    monitoring_start_time            TIMESTAMPTZ,
    monitoring_end_time              TIMESTAMPTZ,

    cpu_request_current              NUMERIC(10, 4),
    memory_request_current           NUMERIC(20, 4),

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

    updated_at                       TIMESTAMPTZ NOT NULL,

    PRIMARY KEY (
        org_id, cluster_uuid, namespace, workload, workload_type,
        container_name, term, engine
    )
);

CREATE INDEX IF NOT EXISTS idx_recommendation_sets_container_id
    ON native_engine.recommendation_sets (container_id);

CREATE INDEX IF NOT EXISTS idx_ros_rs_org_cluster_stale_updated_at
    ON native_engine.recommendation_sets (org_id, cluster_uuid, stale, updated_at DESC);

CREATE INDEX IF NOT EXISTS idx_ros_rs_org_workload_type_namespace
    ON native_engine.recommendation_sets (org_id, workload_type, namespace);

CREATE INDEX IF NOT EXISTS idx_recommendation_sets_idle_state
    ON native_engine.recommendation_sets (org_id, idle_state)
    WHERE idle_state <> 'active';

CREATE INDEX IF NOT EXISTS idx_rs_savings_agg
    ON native_engine.recommendation_sets (org_id, cluster_uuid)
    INCLUDE (estimated_savings_cents)
    WHERE stale = false AND term = 'medium' AND engine = 'cost';

CREATE INDEX IF NOT EXISTS idx_rec_sets_category
    ON native_engine.recommendation_sets (org_id, category)
    WHERE category IS NOT NULL;
