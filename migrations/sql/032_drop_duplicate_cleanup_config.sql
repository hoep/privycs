-- Migration 032: Drop Duplicate Cleanup Config Table
-- Purpose: Remove data_retention_cleanup_config (replaced by data_retention_config)
-- Compliance: CLAUDE.md - Cleanup redundant structures
-- Created: 2025-10-31

DROP TABLE IF EXISTS data_retention_cleanup_config CASCADE;
