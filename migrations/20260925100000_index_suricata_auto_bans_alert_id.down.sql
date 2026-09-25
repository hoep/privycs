-- Removes the foreign-key index. Deletions from suricata_alerts return to scanning
-- suricata_auto_bans in full for every row, which made a 100000-row batch exceed
-- eleven minutes without finishing.
DROP INDEX IF EXISTS idx_suricata_auto_bans_alert_id;
