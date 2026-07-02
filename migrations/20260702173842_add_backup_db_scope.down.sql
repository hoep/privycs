BEGIN;
ALTER TABLE server_settings DROP COLUMN IF EXISTS backup_db_scope;
COMMIT;
