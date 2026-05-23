-- Rollback interface_config_imports table creation

-- Drop views
DROP VIEW IF EXISTS interface_config_imports_stats;
DROP VIEW IF EXISTS interface_config_imports_recent;

-- Drop functions
DROP FUNCTION IF EXISTS delete_old_interface_config_imports();

-- Drop triggers
DROP TRIGGER IF EXISTS trigger_validate_config_import_fields ON interface_config_imports;
DROP FUNCTION IF EXISTS validate_config_import_fields();

-- Drop indexes
DROP INDEX IF EXISTS idx_interface_config_imports_parsed_data;
DROP INDEX IF EXISTS idx_interface_config_imports_provider;
DROP INDEX IF EXISTS idx_interface_config_imports_user;
DROP INDEX IF EXISTS idx_interface_config_imports_type;
DROP INDEX IF EXISTS idx_interface_config_imports_created;
DROP INDEX IF EXISTS idx_interface_config_imports_status;
DROP INDEX IF EXISTS idx_interface_config_imports_interface;

-- Drop table
DROP TABLE IF EXISTS interface_config_imports CASCADE;

-- Revoke permissions
REVOKE ALL ON interface_config_imports FROM privycs;
REVOKE ALL ON interface_config_imports_recent FROM privycs;
REVOKE ALL ON interface_config_imports_stats FROM privycs;
