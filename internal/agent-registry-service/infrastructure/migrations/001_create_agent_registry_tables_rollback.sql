-- Rollback Migration: 001_create_agent_registry_tables_rollback.sql
-- Description: Rollback tables for Agent Registry Service
-- Created: 2025-01-01
-- Author: Privycs System

-- Drop RLS policies first
DROP POLICY IF EXISTS agents_policy ON agents;
DROP POLICY IF EXISTS agent_groups_policy ON agent_groups;
DROP POLICY IF EXISTS certificates_policy ON certificates;
DROP POLICY IF EXISTS heartbeat_records_policy ON heartbeat_records;
DROP POLICY IF EXISTS versions_policy ON versions;
DROP POLICY IF EXISTS audit_logs_policy ON audit_logs;

-- Disable RLS
ALTER TABLE IF EXISTS agents DISABLE ROW LEVEL SECURITY;
ALTER TABLE IF EXISTS agent_groups DISABLE ROW LEVEL SECURITY;
ALTER TABLE IF EXISTS certificates DISABLE ROW LEVEL SECURITY;
ALTER TABLE IF EXISTS heartbeat_records DISABLE ROW LEVEL SECURITY;
ALTER TABLE IF EXISTS versions DISABLE ROW LEVEL SECURITY;
ALTER TABLE IF EXISTS audit_logs DISABLE ROW LEVEL SECURITY;

-- Drop triggers
DROP TRIGGER IF EXISTS update_agents_updated_at ON agents;
DROP TRIGGER IF EXISTS update_agent_groups_updated_at ON agent_groups;
DROP TRIGGER IF EXISTS update_certificates_updated_at ON certificates;
DROP TRIGGER IF EXISTS update_versions_updated_at ON versions;
DROP TRIGGER IF EXISTS update_cache_entries_updated_at ON cache_entries;

-- Drop functions
DROP FUNCTION IF EXISTS update_updated_at_column();
DROP FUNCTION IF EXISTS cleanup_expired_cache();
DROP FUNCTION IF EXISTS calculate_agent_health_score(UUID);
DROP FUNCTION IF EXISTS get_expiring_certificates(INTEGER);
DROP FUNCTION IF EXISTS get_inactive_agents(INTEGER);

-- Drop tables in reverse dependency order
DROP TABLE IF EXISTS audit_logs;
DROP TABLE IF EXISTS cache_entries;
DROP TABLE IF EXISTS heartbeat_records;
DROP TABLE IF EXISTS certificates;
DROP TABLE IF EXISTS versions;
DROP TABLE IF EXISTS agent_group_memberships;
DROP TABLE IF EXISTS agent_groups;
DROP TABLE IF EXISTS agents;

-- Drop custom types
DROP TYPE IF EXISTS audit_action;
DROP TYPE IF EXISTS version_status;
DROP TYPE IF EXISTS version_type;
DROP TYPE IF EXISTS certificate_status;
DROP TYPE IF EXISTS health_status;
DROP TYPE IF EXISTS platform_type;
DROP TYPE IF EXISTS agent_status;
DROP TYPE IF EXISTS agent_type;

-- Revoke permissions from roles
REVOKE ALL PRIVILEGES ON SCHEMA public FROM agent_registry_service;
REVOKE ALL PRIVILEGES ON SCHEMA public FROM agent_registry_readonly;

-- Drop roles (only if they exist and are not in use)
-- DROP ROLE IF EXISTS agent_registry_service;
-- DROP ROLE IF EXISTS agent_registry_readonly;

-- Rollback complete
SELECT 'Agent Registry Service tables dropped successfully' as rollback_status;