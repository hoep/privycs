-- SMTP Configuration Table Migration
-- Creates table for SMTP email server configurations

-- SMTP Configurations Table
CREATE TABLE IF NOT EXISTS smtp_configurations (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    name VARCHAR(100) NOT NULL UNIQUE, -- Configuration name (e.g., "Production SMTP", "Development")
    
    -- SMTP Server Settings
    smtp_host VARCHAR(255) NOT NULL, -- SMTP server hostname
    smtp_port INTEGER NOT NULL DEFAULT 587, -- SMTP port (25, 465, 587, 2525)
    security_type VARCHAR(20) NOT NULL DEFAULT 'STARTTLS', -- NONE, SSL, STARTTLS
    
    -- Authentication
    username VARCHAR(255), -- SMTP username (usually email address)
    password_encrypted TEXT, -- AES-256-GCM encrypted password
    encryption_key_id VARCHAR(100), -- Key ID for password decryption
    
    -- Email Settings
    from_email VARCHAR(255) NOT NULL, -- Default sender email address
    from_name VARCHAR(255), -- Default sender name
    reply_to_email VARCHAR(255), -- Reply-to email address
    
    -- Connection Settings
    connection_timeout INTEGER DEFAULT 30, -- Connection timeout in seconds
    read_timeout INTEGER DEFAULT 30, -- Read timeout in seconds
    max_connections INTEGER DEFAULT 10, -- Maximum concurrent connections
    
    -- Rate Limiting
    max_emails_per_hour INTEGER DEFAULT 100, -- Hourly email limit
    max_emails_per_day INTEGER DEFAULT 1000, -- Daily email limit
    
    -- Configuration Flags
    enabled BOOLEAN DEFAULT true, -- Is this configuration enabled
    is_default BOOLEAN DEFAULT false, -- Is this the default configuration
    verify_ssl BOOLEAN DEFAULT true, -- Verify SSL certificates
    test_mode BOOLEAN DEFAULT false, -- Test mode (logs but doesn't send)
    
    -- Metadata
    created_at TIMESTAMPTZ DEFAULT NOW(),
    updated_at TIMESTAMPTZ DEFAULT NOW(),
    created_by VARCHAR(255), -- Compatible with existing users.id
    
    -- Testing Status
    last_tested_at TIMESTAMPTZ, -- When this configuration was last tested
    test_status VARCHAR(20), -- success, failed, pending
    test_error_message TEXT, -- Error message from last test
    
    -- Constraints
    CONSTRAINT smtp_port_valid CHECK (smtp_port > 0 AND smtp_port <= 65535),
    CONSTRAINT security_type_valid CHECK (security_type IN ('NONE', 'SSL', 'STARTTLS')),
    CONSTRAINT timeout_valid CHECK (connection_timeout > 0 AND read_timeout > 0),
    CONSTRAINT rate_limits_valid CHECK (max_emails_per_hour > 0 AND max_emails_per_day > 0),
    CONSTRAINT test_status_valid CHECK (test_status IS NULL OR test_status IN ('success', 'failed', 'pending'))
);

-- Default SMTP Configuration (disabled by default for security)
INSERT INTO smtp_configurations (
    name, smtp_host, smtp_port, security_type, username, password_encrypted, 
    encryption_key_id, from_email, from_name, reply_to_email,
    connection_timeout, read_timeout, max_connections, max_emails_per_hour, 
    max_emails_per_day, enabled, is_default, verify_ssl, test_mode
) VALUES (
    'Default SMTP',
    'localhost',
    587,
    'STARTTLS', 
    'noreply@privycs.com',
    'ENCRYPTED_PLACEHOLDER',
    'default',
    'noreply@privycs.com',
    'Privycs System',
    'noreply@privycs.com',
    30,
    30,
    10,
    100,
    1000,
    false, -- disabled by default
    true,  -- is default
    true,
    false
) ON CONFLICT (name) DO NOTHING;

-- Indexes for Performance
CREATE INDEX IF NOT EXISTS idx_smtp_configurations_enabled ON smtp_configurations(enabled);
CREATE INDEX IF NOT EXISTS idx_smtp_configurations_default ON smtp_configurations(is_default);
CREATE INDEX IF NOT EXISTS idx_smtp_configurations_host_port ON smtp_configurations(smtp_host, smtp_port);
CREATE INDEX IF NOT EXISTS idx_smtp_configurations_test_status ON smtp_configurations(test_status);
CREATE INDEX IF NOT EXISTS idx_smtp_configurations_created_at ON smtp_configurations(created_at);

-- Trigger for updated_at timestamp
CREATE OR REPLACE FUNCTION update_smtp_configurations_updated_at()
RETURNS TRIGGER AS $$
BEGIN
    NEW.updated_at = NOW();
    RETURN NEW;
END;
$$ LANGUAGE plpgsql;

DROP TRIGGER IF EXISTS smtp_configurations_updated_at ON smtp_configurations;
CREATE TRIGGER smtp_configurations_updated_at
    BEFORE UPDATE ON smtp_configurations
    FOR EACH ROW EXECUTE FUNCTION update_smtp_configurations_updated_at();

-- Function to ensure only one default configuration
CREATE OR REPLACE FUNCTION ensure_single_default_smtp()
RETURNS TRIGGER AS $$
BEGIN
    -- If this configuration is being set as default
    IF NEW.is_default = true THEN
        -- Set all other configurations to not default
        UPDATE smtp_configurations 
        SET is_default = false 
        WHERE id != NEW.id AND is_default = true;
    END IF;
    
    RETURN NEW;
END;
$$ LANGUAGE plpgsql;

DROP TRIGGER IF EXISTS ensure_single_default_smtp_trigger ON smtp_configurations;
CREATE TRIGGER ensure_single_default_smtp_trigger
    BEFORE INSERT OR UPDATE ON smtp_configurations
    FOR EACH ROW EXECUTE FUNCTION ensure_single_default_smtp();

-- Comments for documentation
COMMENT ON TABLE smtp_configurations IS 'SMTP email server configurations for sending system emails';
COMMENT ON COLUMN smtp_configurations.password_encrypted IS 'AES-256-GCM encrypted SMTP password';
COMMENT ON COLUMN smtp_configurations.security_type IS 'SMTP security: NONE (no encryption), SSL (implicit TLS), STARTTLS (explicit TLS)';
COMMENT ON COLUMN smtp_configurations.max_emails_per_hour IS 'Rate limit to prevent spam and respect provider limits';
COMMENT ON COLUMN smtp_configurations.test_mode IS 'When enabled, emails are logged but not actually sent';
COMMENT ON COLUMN smtp_configurations.is_default IS 'Only one configuration can be default at a time';