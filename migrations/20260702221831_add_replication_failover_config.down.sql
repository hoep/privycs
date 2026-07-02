BEGIN;
ALTER TABLE IF EXISTS server_settings
  DROP COLUMN IF EXISTS replication_enabled,
  DROP COLUMN IF EXISTS replication_standby_host,
  DROP COLUMN IF EXISTS replication_standby_port,
  DROP COLUMN IF EXISTS replication_failover_mode;
COMMIT;
