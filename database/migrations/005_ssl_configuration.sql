-- SSL Configuration Management Tables
-- Migration: 005_ssl_configuration.sql
-- Description: Tables for SSL certificate configuration, deployment logs, and status tracking

-- SSL Configuration table
CREATE TABLE IF NOT EXISTS ssl_configurations (
    id SERIAL PRIMARY KEY,
    domain VARCHAR(255) NOT NULL UNIQUE,
    email VARCHAR(255) NOT NULL,
    certificate_type VARCHAR(50) NOT NULL DEFAULT 'wildcard', -- wildcard, single
    dns_provider VARCHAR(50) NOT NULL DEFAULT 'cloudflare', -- cloudflare, route53, digitalocean, manual
    dns_credentials JSONB NOT NULL DEFAULT '{}', -- Encrypted credentials
    auto_renewal BOOLEAN NOT NULL DEFAULT true,
    renewal_frequency VARCHAR(50) NOT NULL DEFAULT 'twice-daily', -- twice-daily, daily, weekly, monthly
    renewal_threshold INTEGER NOT NULL DEFAULT 30, -- Days before expiry to renew
    auto_deployment BOOLEAN NOT NULL DEFAULT true,
    deployment_targets TEXT[] NOT NULL DEFAULT ARRAY['gateway', 'agent'], -- Services to deploy to
    hot_reload BOOLEAN NOT NULL DEFAULT true,
    webhook_url VARCHAR(500),
    notification_level VARCHAR(50) NOT NULL DEFAULT 'errors', -- all, errors, critical, none
    is_active BOOLEAN NOT NULL DEFAULT true,
    created_at TIMESTAMP WITH TIME ZONE DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP WITH TIME ZONE DEFAULT CURRENT_TIMESTAMP
);

-- Certificate Status table
CREATE TABLE IF NOT EXISTS ssl_certificates (
    id SERIAL PRIMARY KEY,
    configuration_id INTEGER NOT NULL REFERENCES ssl_configurations(id) ON DELETE CASCADE,
    domain VARCHAR(255) NOT NULL,
    certificate_type VARCHAR(50) NOT NULL,
    issuer VARCHAR(255),
    subject VARCHAR(255),
    serial_number VARCHAR(255),
    fingerprint VARCHAR(255),
    not_before TIMESTAMP WITH TIME ZONE,
    not_after TIMESTAMP WITH TIME ZONE,
    days_until_expiry INTEGER,
    is_valid BOOLEAN NOT NULL DEFAULT false,
    subject_alt_names TEXT[],
    certificate_path VARCHAR(500),
    private_key_path VARCHAR(500),
    chain_path VARCHAR(500),
    file_hash VARCHAR(255), -- SHA256 hash of certificate file
    last_validated TIMESTAMP WITH TIME ZONE DEFAULT CURRENT_TIMESTAMP,
    created_at TIMESTAMP WITH TIME ZONE DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP WITH TIME ZONE DEFAULT CURRENT_TIMESTAMP
);

-- SSL Deployment Logs table
CREATE TABLE IF NOT EXISTS ssl_deployment_logs (
    id SERIAL PRIMARY KEY,
    configuration_id INTEGER REFERENCES ssl_configurations(id) ON DELETE CASCADE,
    certificate_id INTEGER REFERENCES ssl_certificates(id) ON DELETE CASCADE,
    operation_type VARCHAR(50) NOT NULL, -- generation, renewal, deployment, test
    operation_status VARCHAR(50) NOT NULL, -- pending, in_progress, completed, failed
    log_level VARCHAR(20) NOT NULL DEFAULT 'info', -- debug, info, warning, error, critical
    message TEXT NOT NULL,
    details JSONB DEFAULT '{}', -- Additional operation details
    progress_percentage INTEGER DEFAULT 0, -- For tracking operation progress
    started_at TIMESTAMP WITH TIME ZONE DEFAULT CURRENT_TIMESTAMP,
    completed_at TIMESTAMP WITH TIME ZONE,
    created_at TIMESTAMP WITH TIME ZONE DEFAULT CURRENT_TIMESTAMP
);

-- SSL Service Status table (tracks which services have certificates deployed)
CREATE TABLE IF NOT EXISTS ssl_service_deployments (
    id SERIAL PRIMARY KEY,
    certificate_id INTEGER NOT NULL REFERENCES ssl_certificates(id) ON DELETE CASCADE,
    service_name VARCHAR(100) NOT NULL,
    service_type VARCHAR(50) NOT NULL, -- gateway, agent, cert-manager
    deployment_status VARCHAR(50) NOT NULL, -- deployed, failed, pending
    deployment_method VARCHAR(50), -- hot_reload, restart, api_call
    deployment_path VARCHAR(500),
    last_deployed TIMESTAMP WITH TIME ZONE,
    last_reloaded TIMESTAMP WITH TIME ZONE,
    health_status VARCHAR(50) DEFAULT 'unknown', -- healthy, warning, critical, unknown
    health_checked_at TIMESTAMP WITH TIME ZONE,
    created_at TIMESTAMP WITH TIME ZONE DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP WITH TIME ZONE DEFAULT CURRENT_TIMESTAMP,
    UNIQUE(certificate_id, service_name)
);

-- SSL Events table (for audit trail and notifications)
CREATE TABLE IF NOT EXISTS ssl_events (
    id SERIAL PRIMARY KEY,
    configuration_id INTEGER REFERENCES ssl_configurations(id) ON DELETE CASCADE,
    certificate_id INTEGER REFERENCES ssl_certificates(id) ON DELETE CASCADE,
    event_type VARCHAR(50) NOT NULL, -- certificate_generated, certificate_renewed, certificate_deployed, certificate_expired, service_reloaded, renewal_failed, deployment_failed, health_check_failed
    event_level VARCHAR(20) NOT NULL DEFAULT 'info', -- info, warning, error, critical
    event_message TEXT NOT NULL,
    event_data JSONB DEFAULT '{}', -- Additional event data
    user_id INTEGER, -- If triggered by user action
    source VARCHAR(50) DEFAULT 'system', -- system, user, scheduler, api
    notification_sent BOOLEAN DEFAULT false,
    created_at TIMESTAMP WITH TIME ZONE DEFAULT CURRENT_TIMESTAMP
);

-- SSL Health Metrics table
CREATE TABLE IF NOT EXISTS ssl_health_metrics (
    id SERIAL PRIMARY KEY,
    configuration_id INTEGER REFERENCES ssl_configurations(id) ON DELETE CASCADE,
    metric_name VARCHAR(100) NOT NULL, -- cert_validity, days_until_expiry, service_health, renewal_success_rate
    metric_value NUMERIC,
    metric_unit VARCHAR(50), -- days, percentage, boolean
    metric_status VARCHAR(50), -- healthy, warning, critical
    check_timestamp TIMESTAMP WITH TIME ZONE DEFAULT CURRENT_TIMESTAMP,
    created_at TIMESTAMP WITH TIME ZONE DEFAULT CURRENT_TIMESTAMP
);

-- Indexes for performance
CREATE INDEX IF NOT EXISTS idx_ssl_configurations_domain ON ssl_configurations(domain);
CREATE INDEX IF NOT EXISTS idx_ssl_configurations_active ON ssl_configurations(is_active);
CREATE INDEX IF NOT EXISTS idx_ssl_certificates_domain ON ssl_certificates(domain);
CREATE INDEX IF NOT EXISTS idx_ssl_certificates_valid ON ssl_certificates(is_valid);
CREATE INDEX IF NOT EXISTS idx_ssl_certificates_expiry ON ssl_certificates(days_until_expiry);
CREATE INDEX IF NOT EXISTS idx_ssl_deployment_logs_config ON ssl_deployment_logs(configuration_id);
CREATE INDEX IF NOT EXISTS idx_ssl_deployment_logs_operation ON ssl_deployment_logs(operation_type, operation_status);
CREATE INDEX IF NOT EXISTS idx_ssl_deployment_logs_timestamp ON ssl_deployment_logs(created_at);
CREATE INDEX IF NOT EXISTS idx_ssl_service_deployments_cert ON ssl_service_deployments(certificate_id);
CREATE INDEX IF NOT EXISTS idx_ssl_service_deployments_service ON ssl_service_deployments(service_name);
CREATE INDEX IF NOT EXISTS idx_ssl_events_config ON ssl_events(configuration_id);
CREATE INDEX IF NOT EXISTS idx_ssl_events_type ON ssl_events(event_type);
CREATE INDEX IF NOT EXISTS idx_ssl_events_timestamp ON ssl_events(created_at);
CREATE INDEX IF NOT EXISTS idx_ssl_health_metrics_config ON ssl_health_metrics(configuration_id);
CREATE INDEX IF NOT EXISTS idx_ssl_health_metrics_name ON ssl_health_metrics(metric_name);

-- Functions for automatic timestamp updates
CREATE OR REPLACE FUNCTION update_ssl_updated_at_column()
RETURNS TRIGGER AS $$
BEGIN
    NEW.updated_at = CURRENT_TIMESTAMP;
    RETURN NEW;
END;
$$ language 'plpgsql';

-- Triggers for updated_at columns
CREATE TRIGGER update_ssl_configurations_updated_at BEFORE UPDATE ON ssl_configurations FOR EACH ROW EXECUTE FUNCTION update_ssl_updated_at_column();
CREATE TRIGGER update_ssl_certificates_updated_at BEFORE UPDATE ON ssl_certificates FOR EACH ROW EXECUTE FUNCTION update_ssl_updated_at_column();
CREATE TRIGGER update_ssl_service_deployments_updated_at BEFORE UPDATE ON ssl_service_deployments FOR EACH ROW EXECUTE FUNCTION update_ssl_updated_at_column();

-- Function to calculate days until expiry
CREATE OR REPLACE FUNCTION calculate_ssl_days_until_expiry()
RETURNS TRIGGER AS $$
BEGIN
    IF NEW.not_after IS NOT NULL THEN
        NEW.days_until_expiry = EXTRACT(DAY FROM (NEW.not_after - CURRENT_TIMESTAMP));
        NEW.is_valid = (CURRENT_TIMESTAMP BETWEEN NEW.not_before AND NEW.not_after);
    END IF;
    RETURN NEW;
END;
$$ language 'plpgsql';

-- Trigger to automatically calculate expiry days
CREATE TRIGGER calculate_ssl_certificate_expiry BEFORE INSERT OR UPDATE ON ssl_certificates FOR EACH ROW EXECUTE FUNCTION calculate_ssl_days_until_expiry();

-- Function to create SSL events automatically
CREATE OR REPLACE FUNCTION create_ssl_event_on_status_change()
RETURNS TRIGGER AS $$
BEGIN
    -- Create event when certificate validity changes
    IF TG_OP = 'UPDATE' AND OLD.is_valid != NEW.is_valid THEN
        INSERT INTO ssl_events (configuration_id, certificate_id, event_type, event_level, event_message, event_data)
        VALUES (
            NEW.configuration_id,
            NEW.id,
            CASE WHEN NEW.is_valid THEN 'certificate_validated' ELSE 'certificate_invalid' END,
            CASE WHEN NEW.is_valid THEN 'info' ELSE 'critical' END,
            CASE WHEN NEW.is_valid THEN 'Certificate is now valid' ELSE 'Certificate is no longer valid' END,
            jsonb_build_object(
                'domain', NEW.domain,
                'days_until_expiry', NEW.days_until_expiry,
                'issuer', NEW.issuer
            )
        );
    END IF;
    
    -- Create event when certificate is about to expire
    IF TG_OP = 'UPDATE' AND NEW.days_until_expiry <= 7 AND (OLD.days_until_expiry IS NULL OR OLD.days_until_expiry > 7) THEN
        INSERT INTO ssl_events (configuration_id, certificate_id, event_type, event_level, event_message, event_data)
        VALUES (
            NEW.configuration_id,
            NEW.id,
            'certificate_expiring_soon',
            'critical',
            'Certificate expires in ' || NEW.days_until_expiry || ' days',
            jsonb_build_object(
                'domain', NEW.domain,
                'days_until_expiry', NEW.days_until_expiry,
                'not_after', NEW.not_after
            )
        );
    END IF;
    
    RETURN NEW;
END;
$$ language 'plpgsql';

-- Trigger for automatic event creation
CREATE TRIGGER ssl_certificate_status_events AFTER INSERT OR UPDATE ON ssl_certificates FOR EACH ROW EXECUTE FUNCTION create_ssl_event_on_status_change();

-- Views for easier querying

-- SSL Dashboard View
CREATE OR REPLACE VIEW ssl_dashboard AS
SELECT 
    c.id as configuration_id,
    c.domain,
    c.auto_renewal,
    c.renewal_threshold,
    cert.id as certificate_id,
    cert.is_valid,
    cert.days_until_expiry,
    cert.not_after as expires_at,
    cert.issuer,
    CASE 
        WHEN cert.days_until_expiry IS NULL THEN 'no_certificate'
        WHEN NOT cert.is_valid THEN 'invalid'
        WHEN cert.days_until_expiry <= 7 THEN 'expires_soon'
        WHEN cert.days_until_expiry <= 30 THEN 'expires_warning'
        ELSE 'valid'
    END as certificate_status,
    (
        SELECT COUNT(*)
        FROM ssl_service_deployments sd 
        WHERE sd.certificate_id = cert.id 
        AND sd.deployment_status = 'deployed'
    ) as deployed_services,
    (
        SELECT COUNT(*)
        FROM ssl_deployment_logs dl 
        WHERE dl.configuration_id = c.id 
        AND dl.operation_type = 'renewal'
        AND dl.operation_status = 'completed'
        AND dl.created_at > CURRENT_TIMESTAMP - INTERVAL '30 days'
    ) as renewals_last_30_days,
    c.updated_at as last_config_update,
    cert.last_validated
FROM ssl_configurations c
LEFT JOIN ssl_certificates cert ON cert.configuration_id = c.id 
    AND cert.id = (
        SELECT id FROM ssl_certificates 
        WHERE configuration_id = c.id 
        ORDER BY created_at DESC 
        LIMIT 1
    )
WHERE c.is_active = true;

-- SSL Service Health View
CREATE OR REPLACE VIEW ssl_service_health AS
SELECT 
    sd.service_name,
    sd.service_type,
    sd.deployment_status,
    sd.health_status,
    sd.last_deployed,
    sd.last_reloaded,
    sd.health_checked_at,
    c.domain,
    cert.days_until_expiry,
    cert.is_valid as certificate_valid
FROM ssl_service_deployments sd
JOIN ssl_certificates cert ON cert.id = sd.certificate_id
JOIN ssl_configurations c ON c.id = cert.configuration_id
WHERE c.is_active = true;

-- Recent SSL Events View
CREATE OR REPLACE VIEW ssl_recent_events AS
SELECT 
    e.id,
    e.event_type,
    e.event_level,
    e.event_message,
    e.event_data,
    e.source,
    e.notification_sent,
    e.created_at,
    c.domain,
    cert.days_until_expiry
FROM ssl_events e
JOIN ssl_configurations c ON c.id = e.configuration_id
LEFT JOIN ssl_certificates cert ON cert.id = e.certificate_id
WHERE e.created_at > CURRENT_TIMESTAMP - INTERVAL '7 days'
ORDER BY e.created_at DESC;

-- Insert default SSL configuration
INSERT INTO ssl_configurations (
    domain, 
    email, 
    certificate_type, 
    dns_provider, 
    dns_credentials,
    auto_renewal,
    renewal_frequency,
    renewal_threshold,
    auto_deployment,
    deployment_targets,
    hot_reload,
    notification_level
) VALUES (
    'privycs.com',
    'admin@privycs.com',
    'wildcard',
    'cloudflare',
    '{"cloudflare_token": ""}',
    true,
    'twice-daily',
    30,
    true,
    ARRAY['gateway', 'agent'],
    true,
    'errors'
) ON CONFLICT (domain) DO NOTHING;

-- Grant permissions
GRANT SELECT, INSERT, UPDATE, DELETE ON ALL TABLES IN SCHEMA public TO privycs_app;
GRANT USAGE, SELECT ON ALL SEQUENCES IN SCHEMA public TO privycs_app;
GRANT SELECT ON ssl_dashboard, ssl_service_health, ssl_recent_events TO privycs_app;