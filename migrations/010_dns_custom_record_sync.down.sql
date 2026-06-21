-- Rollback for 010_dns_custom_record_sync.
-- dns_synced_records has an ON DELETE CASCADE FK to dns_sync_sources, so drop
-- the child first to be explicit (DROP TABLE order-independent, but clearer).

BEGIN;

DROP TABLE IF EXISTS dns_synced_records;
DROP TABLE IF EXISTS dns_sync_sources;

COMMIT;
