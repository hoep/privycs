-- Remove only the row this migration seeded (identified by its change_reason
-- marker). Operator-created config rows are left untouched.
DELETE FROM data_retention_aggregation_config
WHERE change_reason = 'default-enabled on fresh install (migration 20260705193744)';
