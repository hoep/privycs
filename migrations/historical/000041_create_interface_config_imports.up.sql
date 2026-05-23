-- Create interface_config_imports table for tracking .conf file imports
-- CLAUDE.md Compliance: Gateway-only database access, config import audit trail

-- Main interface_config_imports table
CREATE TABLE IF NOT EXISTS interface_config_imports (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    interface_id INTEGER NOT NULL,

    -- Import Configuration
    import_type VARCHAR(50) NOT NULL CHECK (import_type IN ('overlay_provider', 'full_interface', 'peer_only')),
    config_content TEXT NOT NULL,
    parsed_data JSONB,

    -- Import Status
    import_status VARCHAR(50) NOT NULL DEFAULT 'pending' CHECK (import_status IN ('pending', 'success', 'failed', 'partial')),
    error_message TEXT,
    warnings TEXT[],

    -- Overlay-Specific (for overlay_provider type)
    provider_name VARCHAR(100),
    country_code VARCHAR(2) CHECK (country_code IS NULL OR country_code ~ '^[A-Z]{2}$'),
    created_provider_id UUID,

    -- Audit
    imported_by VARCHAR(255),
    created_at TIMESTAMPTZ DEFAULT NOW(),

    -- Foreign Keys
    CONSTRAINT fk_interface_config_imports_interface FOREIGN KEY (interface_id)
        REFERENCES wireguard_interfaces(id) ON DELETE CASCADE,
    CONSTRAINT fk_interface_config_imports_provider FOREIGN KEY (created_provider_id)
        REFERENCES overlay_providers(id) ON DELETE SET NULL,
    CONSTRAINT fk_interface_config_imports_user FOREIGN KEY (imported_by)
        REFERENCES users(id) ON DELETE SET NULL
);

-- Indexes for query performance
CREATE INDEX IF NOT EXISTS idx_interface_config_imports_interface
    ON interface_config_imports(interface_id, created_at DESC);

CREATE INDEX IF NOT EXISTS idx_interface_config_imports_status
    ON interface_config_imports(import_status, created_at DESC);

CREATE INDEX IF NOT EXISTS idx_interface_config_imports_created
    ON interface_config_imports(created_at DESC);

CREATE INDEX IF NOT EXISTS idx_interface_config_imports_type
    ON interface_config_imports(import_type);

CREATE INDEX IF NOT EXISTS idx_interface_config_imports_user
    ON interface_config_imports(imported_by) WHERE imported_by IS NOT NULL;

CREATE INDEX IF NOT EXISTS idx_interface_config_imports_provider
    ON interface_config_imports(created_provider_id) WHERE created_provider_id IS NOT NULL;

CREATE INDEX IF NOT EXISTS idx_interface_config_imports_parsed_data
    ON interface_config_imports USING gin(parsed_data);

-- Function to validate import_type specific fields
CREATE OR REPLACE FUNCTION validate_config_import_fields()
RETURNS TRIGGER AS $$
BEGIN
    -- For overlay_provider imports, require provider metadata
    IF NEW.import_type = 'overlay_provider' AND NEW.import_status = 'success' THEN
        IF NEW.provider_name IS NULL THEN
            RAISE EXCEPTION 'provider_name is required for overlay_provider imports';
        END IF;
        IF NEW.created_provider_id IS NULL THEN
            RAISE EXCEPTION 'created_provider_id is required for successful overlay_provider imports';
        END IF;
    END IF;

    -- For failed imports, require error_message
    IF NEW.import_status = 'failed' AND NEW.error_message IS NULL THEN
        RAISE WARNING 'error_message should be set for failed imports';
    END IF;

    RETURN NEW;
END;
$$ LANGUAGE plpgsql;

CREATE TRIGGER trigger_validate_config_import_fields
    BEFORE INSERT OR UPDATE ON interface_config_imports
    FOR EACH ROW
    EXECUTE FUNCTION validate_config_import_fields();

-- Function for retention policy (delete old imports)
CREATE OR REPLACE FUNCTION delete_old_interface_config_imports()
RETURNS TABLE(status VARCHAR, deleted_count BIGINT) AS $$
BEGIN
    -- Delete failed imports older than 30 days
    DELETE FROM interface_config_imports
    WHERE import_status = 'failed'
      AND created_at < NOW() - INTERVAL '30 days';
    GET DIAGNOSTICS deleted_count = ROW_COUNT;
    status := 'failed';
    RETURN NEXT;

    -- Delete successful imports older than 365 days (keep for audit)
    DELETE FROM interface_config_imports
    WHERE import_status IN ('success', 'partial')
      AND created_at < NOW() - INTERVAL '365 days';
    GET DIAGNOSTICS deleted_count = ROW_COUNT;
    status := 'success';
    RETURN NEXT;

    -- Vacuum for disk space recovery
    VACUUM ANALYZE interface_config_imports;
END;
$$ LANGUAGE plpgsql;

-- View for recent successful imports
CREATE OR REPLACE VIEW interface_config_imports_recent AS
SELECT
    id,
    interface_id,
    import_type,
    import_status,
    provider_name,
    country_code,
    created_provider_id,
    imported_by,
    created_at,
    warnings
FROM interface_config_imports
WHERE import_status IN ('success', 'partial')
  AND created_at > NOW() - INTERVAL '90 days'
ORDER BY created_at DESC;

-- View for import statistics
CREATE OR REPLACE VIEW interface_config_imports_stats AS
SELECT
    import_type,
    import_status,
    COUNT(*) as count,
    MIN(created_at) as first_import,
    MAX(created_at) as last_import,
    DATE_TRUNC('day', created_at) as day
FROM interface_config_imports
WHERE created_at > NOW() - INTERVAL '30 days'
GROUP BY import_type, import_status, DATE_TRUNC('day', created_at);

-- Grant permissions
GRANT SELECT, INSERT, UPDATE, DELETE ON interface_config_imports TO privycs;
GRANT SELECT ON interface_config_imports_recent TO privycs;
GRANT SELECT ON interface_config_imports_stats TO privycs;
