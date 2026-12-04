-- RHINENG-30189 mid-term review pack.
-- Creates the native_engine schema and digest schedule enum.
-- Does not touch public / legacy ROS OCP objects.

CREATE SCHEMA IF NOT EXISTS native_engine;

CREATE TYPE native_engine.digest_schedule_type AS ENUM ('all_hours', 'business_hours');

COMMENT ON TYPE native_engine.digest_schedule_type IS
    'Digest aggregation window. MVP writes all_hours only; business_hours reserved for later dual-write when customer BH config exists. Digests only — not on rec tables.';
