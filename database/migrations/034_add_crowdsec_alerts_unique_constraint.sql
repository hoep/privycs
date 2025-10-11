-- Migration: Add unique constraint to crowdsec_alerts to prevent duplicates
-- Description: Ensures that alerts with the same alert_id from the same agent are not inserted multiple times
-- Created: 2025-10-11

-- Add unique constraint on (agent_id, alert_id) to prevent duplicate alerts
-- First, check if the constraint already exists to make this migration idempotent
DO $$
BEGIN
    -- Check if constraint already exists
    IF NOT EXISTS (
        SELECT 1
        FROM pg_constraint
        WHERE conname = 'unique_crowdsec_alert_id'
    ) THEN
        -- Remove any existing duplicate alerts before adding the constraint
        -- Keep the first occurrence of each (agent_id, alert_id) pair
        DELETE FROM crowdsec_alerts a
        USING crowdsec_alerts b
        WHERE a.id > b.id
          AND a.agent_id = b.agent_id
          AND a.alert_id = b.alert_id
          AND a.alert_id IS NOT NULL;

        -- Add unique constraint
        ALTER TABLE crowdsec_alerts
        ADD CONSTRAINT unique_crowdsec_alert_id
        UNIQUE (agent_id, alert_id);

        RAISE NOTICE 'Added unique constraint on crowdsec_alerts (agent_id, alert_id)';
    ELSE
        RAISE NOTICE 'Unique constraint unique_crowdsec_alert_id already exists, skipping';
    END IF;
END $$;

-- Add index to improve query performance on alert lookups
CREATE INDEX IF NOT EXISTS idx_crowdsec_alerts_alert_id
    ON crowdsec_alerts (alert_id)
    WHERE alert_id IS NOT NULL;

-- Comments
COMMENT ON CONSTRAINT unique_crowdsec_alert_id ON crowdsec_alerts
IS 'Prevents duplicate alerts from being recorded. Each alert_id per agent should be unique.';
