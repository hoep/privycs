-- 054_suricata_auto_update_time.sql
-- Per-agent fixed nightly time for the automatic Suricata ruleset update.
--   auto_update_hour   - 0-23, wall-clock hour the agent runs suricata-update
--   auto_update_minute - 0-59
-- The agent fires at this fixed wall-clock time for daily-and-coarser
-- frequencies (so reconnects no longer reset the timer); sub-daily frequencies
-- (m/h) stay interval-based, where a fixed time has no meaning. Default 03:00,
-- matching the backup-scheduler night-window convention.
ALTER TABLE suricata_config
  ADD COLUMN IF NOT EXISTS auto_update_hour   integer NOT NULL DEFAULT 3,
  ADD COLUMN IF NOT EXISTS auto_update_minute integer NOT NULL DEFAULT 0;
