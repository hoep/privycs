-- 051_suricata_auto_update.sql
-- Per-agent automatic Suricata ruleset update.
--   auto_update_enabled   - when true the agent periodically runs suricata-update
--   auto_update_frequency - human duration, units m/h/d/w/M/Y (case-sensitive:
--                           m=minutes, M=months); parsed agent-side, min 1m,
--                           default 1d. ET Open updates ~daily so 1d is sane.
ALTER TABLE suricata_config
  ADD COLUMN IF NOT EXISTS auto_update_enabled   boolean NOT NULL DEFAULT false,
  ADD COLUMN IF NOT EXISTS auto_update_frequency text    NOT NULL DEFAULT '1d';
