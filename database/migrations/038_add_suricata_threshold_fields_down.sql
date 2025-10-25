-- Migration 038 Down: Remove threshold_count and threshold_window fields from suricata_config table

-- Remove threshold_window column if it exists
DO $$
BEGIN
    IF EXISTS (
        SELECT 1 FROM information_schema.columns
        WHERE table_name = 'suricata_config' AND column_name = 'threshold_window'
    ) THEN
        ALTER TABLE suricata_config DROP COLUMN threshold_window;
    END IF;
END $$;

-- Remove threshold_count column if it exists
DO $$
BEGIN
    IF EXISTS (
        SELECT 1 FROM information_schema.columns
        WHERE table_name = 'suricata_config' AND column_name = 'threshold_count'
    ) THEN
        ALTER TABLE suricata_config DROP COLUMN threshold_count;
    END IF;
END $$;
