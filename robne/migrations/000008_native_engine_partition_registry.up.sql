-- Partition retention registry for native_engine digest parents only.
-- drop_ros_partition / ensure_range_partition are schema-qualified so they
-- cannot collide with public.drop_ros_partition of the same name.

CREATE TABLE IF NOT EXISTS native_engine.ros_partitioned_parent_registry (
    id         SERIAL PRIMARY KEY,
    match_kind TEXT NOT NULL CHECK (match_kind IN ('exact', 'like')),
    pattern    TEXT NOT NULL,
    UNIQUE (match_kind, pattern)
);

INSERT INTO native_engine.ros_partitioned_parent_registry (match_kind, pattern) VALUES
    ('exact', 'daily_container_digests'),
    ('exact', 'daily_namespace_digests')
ON CONFLICT (match_kind, pattern) DO NOTHING;

-- Create parent_YYYYMM if missing. Writers must call this before INSERT when the
-- target month is outside the migration bootstrap window (current + 2 months).
-- Wiring into digest write paths lands with the ROBNE ingest code (not this pack).
CREATE OR REPLACE FUNCTION native_engine.ensure_range_partition(parent_name TEXT, month_start DATE)
RETURNS void AS
$BODY$
DECLARE
    ms    DATE := date_trunc('month', month_start)::date;
    me    DATE := (ms + INTERVAL '1 month')::date;
    child TEXT := parent_name || '_' || to_char(ms, 'YYYYMM');
BEGIN
    IF to_regclass(format('native_engine.%I', parent_name)) IS NULL THEN
        RAISE EXCEPTION 'ensure_range_partition: parent native_engine.% not found', parent_name;
    END IF;

    IF NOT EXISTS (
        SELECT 1 FROM pg_class c
        JOIN pg_namespace n ON n.oid = c.relnamespace
        WHERE n.nspname = 'native_engine' AND c.relname = child
    ) THEN
        EXECUTE format(
            'CREATE TABLE native_engine.%I PARTITION OF native_engine.%I FOR VALUES FROM (%L) TO (%L)',
            child, parent_name, ms, me
        );
    END IF;
END;
$BODY$
LANGUAGE plpgsql;

-- Drop only partitions whose range has fully ended at or before the retention cutoff.
-- Bounds from pg_get_expr are quoted date literals; strip quotes before ::date.
CREATE OR REPLACE FUNCTION native_engine.drop_ros_partition(tableDate TEXT)
RETURNS void AS
$BODY$
DECLARE
    partitionTables TEXT[];
    partitionTable  TEXT;
    cutoff          DATE := tableDate::date;
BEGIN
    SELECT array_agg(partition_table::TEXT) INTO partitionTables FROM (
        SELECT c.relname AS partition_table,
               trim(both '''' from matches[1])::date AS min_rangeval,
               trim(both '''' from matches[2])::date AS max_rangeval
        FROM pg_class c
        INNER JOIN pg_namespace n ON n.oid = c.relnamespace
        INNER JOIN pg_inherits i ON i.inhrelid = c.oid
        INNER JOIN pg_class parent ON parent.oid = i.inhparent
        INNER JOIN pg_namespace pn ON pn.oid = parent.relnamespace
        CROSS JOIN regexp_matches(pg_get_expr(c.relpartbound, c.oid), '\((.+?)\).+\((.+?)\)') AS matches
        WHERE n.nspname = 'native_engine'
          AND pn.nspname = 'native_engine'
          AND c.relispartition AND c.relkind = 'r'
          AND EXISTS (
              SELECT 1 FROM native_engine.ros_partitioned_parent_registry r
              WHERE (r.match_kind = 'exact' AND parent.relname = r.pattern)
                 OR (r.match_kind = 'like' AND parent.relname LIKE r.pattern ESCAPE '\')
          )
    ) nn WHERE nn.max_rangeval <= cutoff;

    IF array_length(partitionTables, 1) > 0 THEN
        FOREACH partitionTable IN ARRAY partitionTables
        LOOP
            EXECUTE format('DROP TABLE IF EXISTS native_engine.%I', partitionTable);
        END LOOP;
    END IF;
END;
$BODY$
LANGUAGE plpgsql;

-- ---------------------------------------------------------------------------
-- Privileges (SRE / AppSRE review required before stage/prod)
-- ---------------------------------------------------------------------------
-- Migrations often run as a different role than the application. PostgreSQL does
-- not grant USAGE on a new schema to other roles by default. Before promoting
-- this pack to shared environments, confirm the Clowder/app DB role name and
-- uncomment (or replace via app-interface) grants such as:
--
--   GRANT USAGE ON SCHEMA native_engine TO <app_role>;
--   GRANT SELECT, INSERT, UPDATE, DELETE ON ALL TABLES IN SCHEMA native_engine TO <app_role>;
--   GRANT USAGE, SELECT ON ALL SEQUENCES IN SCHEMA native_engine TO <app_role>;
--   GRANT EXECUTE ON ALL FUNCTIONS IN SCHEMA native_engine TO <app_role>;
--   ALTER DEFAULT PRIVILEGES IN SCHEMA native_engine
--     GRANT SELECT, INSERT, UPDATE, DELETE ON TABLES TO <app_role>;
--   ALTER DEFAULT PRIVILEGES IN SCHEMA native_engine
--     GRANT EXECUTE ON FUNCTIONS TO <app_role>;
--
-- Not applied here: this branch is not going to stage/prod yet; role name TBD with SRE.
