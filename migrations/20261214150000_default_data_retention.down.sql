-- Removes only the configuration row this migration created. The policies
-- stay: they cannot be told apart from ones an admin set, and removing them
-- would silently stop the cleanup again. A configuration this migration
-- switched on is not switched off (no record of the prior state).
DELETE FROM data_retention_config
WHERE updated_by = 'migration'
  AND change_reason = 'Default retention (migration 20261214150000)';

DELETE FROM data_retention_aggregation_config
WHERE updated_by = 'migration'
  AND change_reason = 'Default aggregation (migration 20261214150000)';

DELETE FROM data_retention_snapshot_config
WHERE updated_by = 'migration'
  AND change_reason = 'Default storage snapshots (migration 20261214150000)';
