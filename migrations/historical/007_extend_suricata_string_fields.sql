-- Migration 007: Extend Suricata string fields to TEXT for unlimited length
-- Date: 2025-10-17
-- Reason: VARCHAR(100) limits were too small for multiple IPv6 CIDR networks
--
-- Issue: Adding multiple IPv6 networks failed with:
--   "pq: value too long for type character varying(100)"
--
-- Example that failed (115 characters):
--   10.0.0.0/8,172.16.0.0/12,192.168.0.0/16,2001:db8:a:1c61::/64,2001:db8:b:14ee::/64,2001:db8:f604:8b00::/56
--
-- Solution: Convert dynamic string fields to TEXT type (unlimited length)
--
-- Performance: TEXT is equally performant as VARCHAR in PostgreSQL

-- Extend suricata_config table
ALTER TABLE suricata_config
  ALTER COLUMN home_net TYPE TEXT,
  ALTER COLUMN external_net TYPE TEXT,
  ALTER COLUMN interface TYPE TEXT,
  ALTER COLUMN eve_log_path TYPE TEXT;

-- Extend suricata_status table
ALTER TABLE suricata_status
  ALTER COLUMN home_net TYPE TEXT,
  ALTER COLUMN interface TYPE TEXT;

-- Verification queries
SELECT
  table_name,
  column_name,
  data_type,
  character_maximum_length
FROM information_schema.columns
WHERE table_name IN ('suricata_config', 'suricata_status')
  AND column_name IN ('home_net', 'external_net', 'interface', 'eve_log_path')
ORDER BY table_name, column_name;
