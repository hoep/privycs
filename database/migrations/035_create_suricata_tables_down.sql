-- database/migrations/035_create_suricata_tables_down.sql
-- Migration: Rollback Suricata IDS/IPS core tables
-- Author: Privycs Engineering Team
-- Date: 2025-10-14
-- Description: Drops all 6 Suricata tables in reverse dependency order

-- Drop tables in reverse order to handle foreign key dependencies
DROP TABLE IF EXISTS compliance_violations;
DROP TABLE IF EXISTS suricata_config;
DROP TABLE IF EXISTS suricata_rules;
DROP TABLE IF EXISTS suricata_auto_bans;
DROP TABLE IF EXISTS suricata_alerts;
DROP TABLE IF EXISTS suricata_status;
