-- Rollback agent_logs table and related objects

DROP VIEW IF EXISTS agent_logs_stats;
DROP FUNCTION IF EXISTS delete_old_agent_logs_tiered();
DROP FUNCTION IF EXISTS create_agent_logs_partition();

-- Drop partitions
DROP TABLE IF EXISTS agent_logs_2026_02;
DROP TABLE IF EXISTS agent_logs_2026_01;
DROP TABLE IF EXISTS agent_logs_2025_12;
DROP TABLE IF EXISTS agent_logs_2025_11;

-- Drop main table
DROP TABLE IF EXISTS agent_logs CASCADE;
