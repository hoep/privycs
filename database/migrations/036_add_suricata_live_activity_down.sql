-- database/migrations/036_add_suricata_live_activity_down.sql
-- Migration: Rollback Suricata live activity integration
-- Author: Privycs Engineering Team
-- Date: 2025-10-14
-- Description: Removes unified_activity_feed view and event_category column

-- Drop unified activity feed view
DROP VIEW IF EXISTS unified_activity_feed;

-- Remove event_category column from system_activity_events
ALTER TABLE system_activity_events DROP COLUMN IF EXISTS event_category;
