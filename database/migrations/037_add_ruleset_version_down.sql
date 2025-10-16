-- Rollback: Remove ruleset_version column from suricata_status table

DROP INDEX IF EXISTS idx_suricata_status_ruleset_version;

ALTER TABLE suricata_status
DROP COLUMN IF EXISTS ruleset_version;
