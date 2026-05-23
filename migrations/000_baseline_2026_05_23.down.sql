-- Down for the schema baseline (000_baseline_2026_05_23.up.sql).
--
-- Rolling back the baseline drops the entire public schema. This is
-- destructive and intentionally heavy -- only meaningful for a CI/test
-- teardown, never against production. PITR recovery is the production
-- rollback path.

DROP SCHEMA IF EXISTS public CASCADE;
CREATE SCHEMA public;
