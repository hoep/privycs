-- Configurable database backup scope. 'full' preserves the existing behavior
-- (pg_dump of the entire DB incl. all metrics). 'standard' excludes the
-- operational traffic-metric + agent-log table DATA; 'last_1w'/'last_1m'/
-- 'last_1y' keep only a recent time window of that telemetry. Schema and all
-- config/security/audit data are always kept in full regardless of scope
-- (the backup helper never excludes security/audit tables).
BEGIN;
ALTER TABLE server_settings ADD COLUMN IF NOT EXISTS backup_db_scope VARCHAR(20) NOT NULL DEFAULT 'full';
COMMIT;
