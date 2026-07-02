-- Replication / failover configuration for the DB standby (see
-- docs/postgres_replication_runbook.md). server_settings is a runtime-ensured
-- singleton, so the ALTER is guarded with IF EXISTS (harmless no-op on a fresh
-- migrations-only DB; the runtime ensure-schema creates the columns there).
BEGIN;
ALTER TABLE IF EXISTS server_settings
  ADD COLUMN IF NOT EXISTS replication_enabled       BOOLEAN      NOT NULL DEFAULT false,
  ADD COLUMN IF NOT EXISTS replication_standby_host  VARCHAR(255) NOT NULL DEFAULT '',
  ADD COLUMN IF NOT EXISTS replication_standby_port  INTEGER      NOT NULL DEFAULT 5432,
  ADD COLUMN IF NOT EXISTS replication_failover_mode VARCHAR(20)  NOT NULL DEFAULT 'manual';
COMMIT;
