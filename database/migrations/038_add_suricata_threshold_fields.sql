-- Migration 038: Add threshold_count and threshold_window fields to suricata_config table
-- These fields enable configuration of alert threshold-based auto-banning:
-- - threshold_count: Number of alerts required within time window to trigger ban
-- - threshold_window: Time window for counting alerts (e.g., "5m", "1h")
--
-- This migration is idempotent and can be run multiple times safely.

-- Add threshold_count column if it doesn't exist
DO $$
BEGIN
    IF NOT EXISTS (
        SELECT 1 FROM information_schema.columns
        WHERE table_name = 'suricata_config' AND column_name = 'threshold_count'
    ) THEN
        ALTER TABLE suricata_config ADD COLUMN threshold_count INTEGER NOT NULL DEFAULT 3;
        COMMENT ON COLUMN suricata_config.threshold_count IS 'Number of alerts required within time window to trigger automatic ban (1-100)';
    END IF;
END $$;

-- Add threshold_window column if it doesn't exist
DO $$
BEGIN
    IF NOT EXISTS (
        SELECT 1 FROM information_schema.columns
        WHERE table_name = 'suricata_config' AND column_name = 'threshold_window'
    ) THEN
        ALTER TABLE suricata_config ADD COLUMN threshold_window VARCHAR(20) NOT NULL DEFAULT '5m';
        COMMENT ON COLUMN suricata_config.threshold_window IS 'Time window for counting alerts (e.g., "5m", "1h", "30m")';
    END IF;
END $$;

-- Add check constraint for threshold_count range (1-100)
DO $$
BEGIN
    IF NOT EXISTS (
        SELECT 1 FROM pg_constraint
        WHERE conname = 'suricata_config_threshold_count_check'
    ) THEN
        ALTER TABLE suricata_config
        ADD CONSTRAINT suricata_config_threshold_count_check
        CHECK (threshold_count >= 1 AND threshold_count <= 100);
    END IF;
END $$;
