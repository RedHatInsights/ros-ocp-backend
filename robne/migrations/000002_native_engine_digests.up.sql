-- Daily digest parents for container + namespace (partitioned monthly).
-- Final MVP column shape from RHINENG-30189 schema reference (Pau DDL as reference only).
-- Bootstrap: current month + next 2 months. Runtime creates further months.
--
-- Decision A (BH): keep schedule_type on digests (PK + indexes) with DEFAULT 'all_hours'.
-- MVP writers emit all_hours rows only; do not dual-write business_hours until customer
-- BH collection exists. Adding BH later is then an app/ingest change, not a PK rewrite.

CREATE TABLE IF NOT EXISTS native_engine.daily_container_digests (
    bucket_date            DATE NOT NULL,
    org_id                 TEXT NOT NULL,
    cluster_uuid           UUID NOT NULL,
    namespace              TEXT NOT NULL,
    workload               TEXT NOT NULL,
    workload_type          TEXT NOT NULL,
    container_name         TEXT NOT NULL,
    schedule_type          native_engine.digest_schedule_type NOT NULL DEFAULT 'all_hours',

    cpu_request_p50_mc     BIGINT,
    cpu_request_p60_mc     BIGINT,
    cpu_request_p95_mc     BIGINT,
    cpu_request_p98_mc     BIGINT,
    cpu_request_p99_mc     BIGINT,

    cpu_usage_p50_mc       BIGINT,
    cpu_usage_p60_mc       BIGINT,
    cpu_usage_p95_mc       BIGINT,
    cpu_usage_p98_mc       BIGINT,
    cpu_usage_p99_mc       BIGINT,
    cpu_usage_max_mc       BIGINT,
    cpu_throttle_p95_mc    BIGINT,
    cpu_throttle_max_mc    BIGINT,

    memory_request_p50_kib BIGINT,
    memory_request_p60_kib BIGINT,
    memory_request_p95_kib BIGINT,
    memory_request_p98_kib BIGINT,
    memory_request_p99_kib BIGINT,

    memory_usage_p50_kib   BIGINT,
    memory_usage_p60_kib   BIGINT,
    memory_usage_p95_kib   BIGINT,
    memory_usage_p98_kib   BIGINT,
    memory_usage_p99_kib   BIGINT,
    memory_usage_max_kib   BIGINT,

    memory_rss_p95_kib     BIGINT,
    memory_rss_max_kib     BIGINT,

    oom_count_sum          BIGINT DEFAULT 0,
    cpu_usage_mean_mc      BIGINT,
    memory_usage_mean_kib  BIGINT,
    sample_count           BIGINT,

    pod_count_min          INTEGER,
    pod_count_max          INTEGER,
    pod_count_avg          INTEGER,
    desired_replicas       INTEGER,
    available_replicas     INTEGER,
    cpu_usage_cv_bp        INTEGER,

    PRIMARY KEY (
        org_id, cluster_uuid, namespace, workload, workload_type,
        container_name, bucket_date, schedule_type
    )
) PARTITION BY RANGE (bucket_date);

CREATE INDEX IF NOT EXISTS idx_daily_container_digests_lookback
    ON native_engine.daily_container_digests (org_id, cluster_uuid, schedule_type, bucket_date);

CREATE INDEX IF NOT EXISTS idx_daily_container_digests_recommend
    ON native_engine.daily_container_digests (
        org_id, cluster_uuid, schedule_type, namespace, workload, workload_type, container_name, bucket_date
    );

CREATE TABLE IF NOT EXISTS native_engine.daily_namespace_digests (
    bucket_date                 DATE NOT NULL,
    org_id                      TEXT NOT NULL,
    cluster_uuid                UUID NOT NULL,
    namespace                   TEXT NOT NULL,
    schedule_type               native_engine.digest_schedule_type NOT NULL DEFAULT 'all_hours',

    cpu_request_p50_mc          BIGINT,
    cpu_request_p60_mc          BIGINT,
    cpu_request_p95_mc          BIGINT,
    cpu_request_p98_mc          BIGINT,
    cpu_request_p99_mc          BIGINT,

    cpu_usage_p50_mc            BIGINT,
    cpu_usage_p60_mc            BIGINT,
    cpu_usage_p95_mc            BIGINT,
    cpu_usage_p98_mc            BIGINT,
    cpu_usage_p99_mc            BIGINT,
    cpu_usage_max_mc            BIGINT,

    memory_request_p50_kib      BIGINT,
    memory_request_p60_kib      BIGINT,
    memory_request_p95_kib      BIGINT,
    memory_request_p98_kib      BIGINT,
    memory_request_p99_kib      BIGINT,

    memory_usage_p50_kib        BIGINT,
    memory_usage_p60_kib        BIGINT,
    memory_usage_p95_kib        BIGINT,
    memory_usage_p98_kib        BIGINT,
    memory_usage_p99_kib        BIGINT,
    memory_usage_max_kib        BIGINT,

    cpu_usage_mean_mc           BIGINT,
    memory_usage_mean_kib       BIGINT,
    sample_count                BIGINT,

    cpu_request_hard_millicores BIGINT,
    cpu_limit_hard_millicores   BIGINT,
    memory_request_hard_bytes   BIGINT,
    memory_limit_hard_bytes     BIGINT,
    cpu_request_used_millicores BIGINT,
    cpu_limit_used_millicores   BIGINT,
    memory_request_used_bytes   BIGINT,
    memory_limit_used_bytes     BIGINT,

    PRIMARY KEY (org_id, cluster_uuid, namespace, bucket_date, schedule_type)
) PARTITION BY RANGE (bucket_date);

CREATE INDEX IF NOT EXISTS idx_daily_namespace_digests_lookback
    ON native_engine.daily_namespace_digests (org_id, cluster_uuid, schedule_type, bucket_date);

-- Bootstrap partitions: current month + next 2 months (Pau 000024/000025 pattern).
DO $$
DECLARE
    month_start DATE;
    month_end   DATE;
    part_name   TEXT;
BEGIN
    FOR i IN 0..2 LOOP
        month_start := date_trunc('month', CURRENT_DATE) + (i || ' months')::interval;
        month_end   := month_start + '1 month'::interval;

        part_name := 'daily_container_digests_' || to_char(month_start, 'YYYYMM');
        IF NOT EXISTS (
            SELECT 1 FROM pg_class c
            JOIN pg_namespace n ON n.oid = c.relnamespace
            WHERE n.nspname = 'native_engine' AND c.relname = part_name
        ) THEN
            EXECUTE format(
                'CREATE TABLE native_engine.%I PARTITION OF native_engine.daily_container_digests FOR VALUES FROM (%L) TO (%L)',
                part_name, month_start, month_end
            );
        END IF;

        part_name := 'daily_namespace_digests_' || to_char(month_start, 'YYYYMM');
        IF NOT EXISTS (
            SELECT 1 FROM pg_class c
            JOIN pg_namespace n ON n.oid = c.relnamespace
            WHERE n.nspname = 'native_engine' AND c.relname = part_name
        ) THEN
            EXECUTE format(
                'CREATE TABLE native_engine.%I PARTITION OF native_engine.daily_namespace_digests FOR VALUES FROM (%L) TO (%L)',
                part_name, month_start, month_end
            );
        END IF;
    END LOOP;
END $$;
