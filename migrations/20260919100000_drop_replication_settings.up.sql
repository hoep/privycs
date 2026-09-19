-- Drop the replication configuration columns from server_settings.
--
-- Database streaming replication and assisted failover were removed in v0.9.5.100
-- at the owner's decision: backups suffice, and the standby cost more operationally
-- than it returned. The gateway is co-located with the primary, so losing that host
-- took the service down regardless -- the standby preserved the DATA but not
-- availability, carried no read load, and its promote path was never exercised end
-- to end.
--
-- With replication_api.go and DatabaseReplication.vue gone, nothing reads these four
-- columns. Verified before writing this: no match for replication_enabled,
-- replication_standby or replication_failover anywhere under cmd/, internal/,
-- frontend/src/ or scripts/.
--
-- WHAT IS LOST: the stored configuration of the dismantled standby -- on this
-- installation enabled=true, host 10.100.10.151, port 5432, mode 'assisted'. That
-- describes a server which no longer exists: its replication slot is dropped, its
-- replicator role is gone, and PostgreSQL on it is stopped and disabled. The values
-- are therefore obsolete rather than merely unused, which is why dropping them is
-- safe and not just tidy.
--
-- IF EXISTS is deliberate. These columns were never in the baseline schema
-- (000_baseline_2026_06_24) -- it was dumped before the feature landed on
-- 2026-07-02 -- so a fresh install has server_settings WITHOUT them while this
-- production database has them. The drop therefore converges prod back to what a
-- fresh install looks like, and must be a no-op wherever they were never present.
--
-- server_settings holds exactly one row (CONSTRAINT check_single_row CHECK (id = 1)),
-- so there is no data volume concern and no rewrite worth worrying about.

ALTER TABLE server_settings
    DROP COLUMN IF EXISTS replication_enabled,
    DROP COLUMN IF EXISTS replication_standby_host,
    DROP COLUMN IF EXISTS replication_standby_port,
    DROP COLUMN IF EXISTS replication_failover_mode;
