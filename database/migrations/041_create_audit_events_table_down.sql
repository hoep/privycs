-- ============================================================================
-- MIGRATION 041 DOWN: DROP AUDIT_EVENTS TABLE
-- ============================================================================

-- Drop triggers
DROP TRIGGER IF EXISTS trigger_set_audit_retention ON audit_events;

-- Drop functions
DROP FUNCTION IF EXISTS set_audit_retention();
DROP FUNCTION IF EXISTS cleanup_expired_audit_events();

-- Drop indexes
DROP INDEX IF EXISTS idx_audit_events_command_id;
DROP INDEX IF EXISTS idx_audit_events_event_type;
DROP INDEX IF EXISTS idx_audit_events_event_category;
DROP INDEX IF EXISTS idx_audit_events_severity;
DROP INDEX IF EXISTS idx_audit_events_user_id;
DROP INDEX IF EXISTS idx_audit_events_agent_id;
DROP INDEX IF EXISTS idx_audit_events_resource;
DROP INDEX IF EXISTS idx_audit_events_success;
DROP INDEX IF EXISTS idx_audit_events_created_at;
DROP INDEX IF EXISTS idx_audit_events_user_date;
DROP INDEX IF EXISTS idx_audit_events_agent_date;
DROP INDEX IF EXISTS idx_audit_events_category_date;
DROP INDEX IF EXISTS idx_audit_events_retention;
DROP INDEX IF EXISTS idx_audit_events_state_before_gin;
DROP INDEX IF EXISTS idx_audit_events_state_after_gin;
DROP INDEX IF EXISTS idx_audit_events_metadata_gin;
DROP INDEX IF EXISTS idx_audit_events_tags_gin;

-- Drop table
DROP TABLE IF EXISTS audit_events;
