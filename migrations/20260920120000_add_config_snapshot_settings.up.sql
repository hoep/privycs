-- Add the configuration-snapshot settings to server_settings.
--
-- The nightly dump gives a recovery point of up to 24 hours. Measured on this
-- installation it takes 11 minutes and writes 4.76 GB, so running it often is not
-- an option. But 98.1% of that volume is telemetry: 85 GB of metrics, alerts and
-- agent logs against 1.7 GB of configuration -- peers, interfaces, keys, users,
-- routing, certificates, and the audit trail.
--
-- A dump restricted to that 1.7 GB takes 3.7 seconds and writes 39 MB (measured,
-- 193 tables). At a 15-minute cadence that is 6.6 GB a day, which is nothing next
-- to the 5.6 TB free on the backup target, and it brings the recovery point for
-- everything that costs real work to rebuild down from a day to minutes.
--
-- Both columns default to OFF/7 so an installation that never enables the feature
-- behaves exactly as before.
--
--   backup_config_snapshot_minutes  0 disables the snapshot entirely
--   backup_config_retention_days    how long snapshots are kept; their own
--                                   retention bucket, see the .up note below

ALTER TABLE server_settings
    ADD COLUMN IF NOT EXISTS backup_config_snapshot_minutes INTEGER NOT NULL DEFAULT 0,
    ADD COLUMN IF NOT EXISTS backup_config_retention_days INTEGER NOT NULL DEFAULT 7;

-- Retention note, recorded here because it is the non-obvious part: snapshots are
-- written as privycs_config_<ts>.sql.gz, NOT privycs_backup_<ts>_config.sql.gz.
-- The database retention sweep globs privycs_backup_*.sql.gz. Sharing that prefix
-- would put 96 snapshots a day into the same bucket as the one nightly full dump,
-- and the "keep at least one" guard would then almost always be keeping a snapshot
-- instead of the dump.
