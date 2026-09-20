-- Remove the configuration-snapshot settings.
--
-- Dropping these columns disables the feature by making its settings unreadable;
-- getConfigSnapshotSettings treats a failed read as "off", which is the safe state
-- and is exactly what a pre-migration installation does. So a rollback stops
-- snapshots rather than breaking the scheduler.
--
-- Snapshot FILES already written are not touched. They are ordinary gzipped
-- pg_dump output and restore with psql like any other dump; nothing in the product
-- is needed to read them.

ALTER TABLE server_settings
    DROP COLUMN IF EXISTS backup_config_snapshot_minutes,
    DROP COLUMN IF EXISTS backup_config_retention_days;
