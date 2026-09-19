-- Restore the replication configuration columns.
--
-- READ THIS BEFORE ROLLING BACK: this brings back the COLUMNS, not the feature and
-- not the configuration. The four values are gone with the drop, and the code that
-- read them was deleted in the same release (replication_api.go, SwapPrimary, the
-- settings page, the routes). Rolling the schema back therefore gives you four
-- columns nothing reads, at their defaults.
--
-- Rolling back is only meaningful together with reverting that release. And even
-- then the standby itself has to be rebuilt from scratch: its replication slot was
-- dropped on the primary, so it cannot resume streaming -- the write-ahead logs it
-- missed are no longer retained. A new standby needs pg_basebackup.
--
-- Defaults reproduce the original DDL from server_settings_api_db.go exactly, so a
-- rollback followed by a re-apply is a true round trip.

ALTER TABLE server_settings
    ADD COLUMN IF NOT EXISTS replication_enabled BOOLEAN NOT NULL DEFAULT false,
    ADD COLUMN IF NOT EXISTS replication_standby_host VARCHAR(255) NOT NULL DEFAULT '',
    ADD COLUMN IF NOT EXISTS replication_standby_port INTEGER NOT NULL DEFAULT 5432,
    ADD COLUMN IF NOT EXISTS replication_failover_mode VARCHAR(20) NOT NULL DEFAULT 'manual';
