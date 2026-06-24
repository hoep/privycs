-- Down for the schema baseline (000_baseline_2026_06_24.up.sql).
-- Destructive: drops the entire public schema. CI/test teardown only,
-- never against production (PITR is the prod rollback path).

DROP SCHEMA IF EXISTS public CASCADE;
CREATE SCHEMA public;
