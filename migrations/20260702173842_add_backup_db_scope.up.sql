-- Configurable database backup scope. 'full' preserves the existing behavior
-- (pg_dump of the entire DB incl. all metrics). 'standard' excludes the
-- operational traffic-metric + agent-log table DATA; 'last_1w'/'last_1m'/
-- 'last_1y' keep only a recent time window of that telemetry. Schema and all
-- config/security/audit data are always kept in full regardless of scope.
--
-- server_settings is a runtime-ensured singleton (created lazily by the
-- gateway, and already carries backup_db_scope in that ensure-schema), so the
-- ALTER is guarded with IF EXISTS: on a fresh DB where the table does not yet
-- exist (e.g. the migrations-only integration harness) this is a harmless
-- no-op and the runtime path creates the column.
BEGIN;
ALTER TABLE IF EXISTS server_settings
  ADD COLUMN IF NOT EXISTS backup_db_scope VARCHAR(20) NOT NULL DEFAULT 'full';
COMMIT;
