-- Email Service and SMTP Configuration Migration
-- Creates tables for email service configuration, templates, and queue management

-- SMTP Server Configuration Table
CREATE TABLE smtp_configurations (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    name VARCHAR(100) NOT NULL UNIQUE, -- Configuration name (e.g., "Primary SMTP", "Backup SMTP")
    
    -- SMTP Server Settings
    smtp_host VARCHAR(255) NOT NULL,
    smtp_port INTEGER NOT NULL DEFAULT 587,
    security_type VARCHAR(10) NOT NULL DEFAULT 'starttls', -- none, ssl, starttls
    
    -- Authentication
    username VARCHAR(255),
    password_encrypted TEXT, -- AES-256-GCM encrypted password
    encryption_key_id VARCHAR(100) NOT NULL DEFAULT 'default',
    
    -- Sender Configuration
    from_email VARCHAR(255) NOT NULL,
    from_name VARCHAR(255) NOT NULL DEFAULT 'Privycs',
    reply_to_email VARCHAR(255),
    
    -- Connection Settings
    connection_timeout INTEGER DEFAULT 30, -- seconds
    read_timeout INTEGER DEFAULT 60, -- seconds
    max_connections INTEGER DEFAULT 10,
    
    -- Rate Limiting
    max_emails_per_hour INTEGER DEFAULT 100,
    max_emails_per_day INTEGER DEFAULT 1000,
    
    -- Feature Flags
    enabled BOOLEAN DEFAULT true,
    is_default BOOLEAN DEFAULT false, -- Only one can be default
    verify_ssl BOOLEAN DEFAULT true,
    
    -- Testing
    test_mode BOOLEAN DEFAULT false, -- When true, emails are logged but not sent
    
    -- Metadata
    created_at TIMESTAMPTZ DEFAULT NOW(),
    updated_at TIMESTAMPTZ DEFAULT NOW(),
    created_by UUID REFERENCES users(id),
    last_tested_at TIMESTAMPTZ,
    test_status VARCHAR(20), -- success, failed, pending
    test_error_message TEXT
);

-- Email Templates Table
CREATE TABLE email_templates (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    template_key VARCHAR(100) NOT NULL UNIQUE, -- Unique identifier (e.g., 'welcome_email', 'password_reset')
    name VARCHAR(255) NOT NULL, -- Human readable name
    description TEXT,
    
    -- Template Content
    subject VARCHAR(255) NOT NULL,
    html_content TEXT NOT NULL, -- HTML email content with placeholders
    text_content TEXT, -- Plain text fallback
    
    -- Template Variables
    required_variables JSONB, -- JSON array of required placeholder variables
    optional_variables JSONB, -- JSON array of optional placeholder variables
    
    -- Template Configuration
    category VARCHAR(50) DEFAULT 'general', -- auth, notification, alert, marketing, system
    priority INTEGER DEFAULT 5, -- 1-10, higher = more important
    
    -- Feature Flags
    enabled BOOLEAN DEFAULT true,
    
    -- Metadata
    created_at TIMESTAMPTZ DEFAULT NOW(),
    updated_at TIMESTAMPTZ DEFAULT NOW(),
    created_by UUID REFERENCES users(id),
    version INTEGER DEFAULT 1
);

-- Email Queue Table
CREATE TABLE email_queue (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    
    -- Email Details
    smtp_config_id UUID REFERENCES smtp_configurations(id),
    template_id UUID REFERENCES email_templates(id),
    
    -- Recipients
    to_email VARCHAR(255) NOT NULL,
    to_name VARCHAR(255),
    cc_emails TEXT, -- JSON array of CC emails
    bcc_emails TEXT, -- JSON array of BCC emails
    
    -- Content
    subject VARCHAR(255) NOT NULL,
    html_content TEXT,
    text_content TEXT,
    
    -- Template Variables
    template_variables JSONB, -- Variables used to render template
    
    -- Delivery Settings
    priority INTEGER DEFAULT 5, -- 1-10, higher = more important
    send_after TIMESTAMPTZ DEFAULT NOW(), -- Schedule email for later
    max_attempts INTEGER DEFAULT 3,
    attempt_count INTEGER DEFAULT 0,
    
    -- Status Tracking
    status VARCHAR(20) DEFAULT 'pending', -- pending, sending, sent, failed, cancelled
    sent_at TIMESTAMPTZ,
    failed_at TIMESTAMPTZ,
    error_message TEXT,
    
    -- Delivery Tracking
    message_id VARCHAR(255), -- SMTP message ID
    delivery_status VARCHAR(20), -- delivered, bounced, rejected, deferred
    delivery_details JSONB, -- Additional delivery information
    
    -- User Context
    user_id UUID REFERENCES users(id), -- Associated user (if any)
    context VARCHAR(100), -- Context identifier (e.g., 'password_reset', 'welcome')
    
    -- Metadata
    created_at TIMESTAMPTZ DEFAULT NOW(),
    updated_at TIMESTAMPTZ DEFAULT NOW()
);

-- Email Delivery Log Table (for analytics and debugging)
CREATE TABLE email_delivery_log (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    queue_id UUID REFERENCES email_queue(id) ON DELETE SET NULL,
    
    -- Delivery Attempt
    attempt_number INTEGER NOT NULL,
    smtp_config_id UUID REFERENCES smtp_configurations(id),
    
    -- Attempt Details
    started_at TIMESTAMPTZ DEFAULT NOW(),
    completed_at TIMESTAMPTZ,
    status VARCHAR(20) NOT NULL, -- success, failed, timeout
    
    -- Error Information
    error_code VARCHAR(50),
    error_message TEXT,
    smtp_response TEXT,
    
    -- Performance Metrics
    connection_time_ms INTEGER,
    send_time_ms INTEGER,
    total_time_ms INTEGER,
    
    -- Delivery Information
    message_id VARCHAR(255), -- SMTP message ID
    delivery_receipt JSONB -- Any delivery status notifications
);

-- Email Statistics Table (for rate limiting and analytics)
CREATE TABLE email_statistics (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    smtp_config_id UUID REFERENCES smtp_configurations(id),
    
    -- Time Period
    date_hour TIMESTAMPTZ NOT NULL, -- Truncated to hour for aggregation
    
    -- Counters
    emails_sent INTEGER DEFAULT 0,
    emails_failed INTEGER DEFAULT 0,
    emails_bounced INTEGER DEFAULT 0,
    total_send_time_ms BIGINT DEFAULT 0,
    
    -- Constraints
    UNIQUE(smtp_config_id, date_hour)
);

-- Default Email Templates
INSERT INTO email_templates (template_key, name, description, subject, html_content, text_content, required_variables, category) VALUES 

-- Welcome Email
('welcome_email', 'Welcome Email', 'Welcome new users to Privycs', 
 'Welcome to {{app_name}}!',
 '<h1>Welcome to {{app_name}}!</h1><p>Hello {{user_name}},</p><p>Thank you for joining Privycs. Your account has been successfully created.</p><p>You can now log in to your account and start managing your VPN infrastructure.</p><p>If you have any questions, please contact our support team.</p><p>Best regards,<br>The Privycs Team</p>',
 'Welcome to {{app_name}}!\n\nHello {{user_name}},\n\nThank you for joining Privycs. Your account has been successfully created.\n\nYou can now log in to your account and start managing your VPN infrastructure.\n\nIf you have any questions, please contact our support team.\n\nBest regards,\nThe Privycs Team',
 '["app_name", "user_name"]', 'auth'),

-- Password Reset
('password_reset', 'Password Reset', 'Password reset instructions', 
 'Reset your {{app_name}} password',
 '<h1>Password Reset Request</h1><p>Hello {{user_name}},</p><p>You requested a password reset for your {{app_name}} account.</p><p><a href="{{reset_link}}" style="background-color: #00cdab; color: white; padding: 10px 20px; text-decoration: none; border-radius: 5px;">Reset Password</a></p><p>This link will expire in {{expiry_hours}} hours.</p><p>If you did not request this password reset, please ignore this email.</p><p>Best regards,<br>The Privycs Team</p>',
 'Password Reset Request\n\nHello {{user_name}},\n\nYou requested a password reset for your {{app_name}} account.\n\nPlease click the following link to reset your password:\n{{reset_link}}\n\nThis link will expire in {{expiry_hours}} hours.\n\nIf you did not request this password reset, please ignore this email.\n\nBest regards,\nThe Privycs Team',
 '["app_name", "user_name", "reset_link", "expiry_hours"]', 'auth'),

-- MFA Setup
('mfa_setup', 'Two-Factor Authentication Setup', 'MFA setup instructions',
 'Secure your {{app_name}} account with Two-Factor Authentication',
 '<h1>Two-Factor Authentication Setup</h1><p>Hello {{user_name}},</p><p>Two-factor authentication has been enabled for your {{app_name}} account.</p><p>Your backup codes are:</p><ul>{{#each backup_codes}}<li>{{this}}</li>{{/each}}</ul><p>Please store these codes in a secure location. Each code can only be used once.</p><p>Best regards,<br>The Privycs Team</p>',
 'Two-Factor Authentication Setup\n\nHello {{user_name}},\n\nTwo-factor authentication has been enabled for your {{app_name}} account.\n\nYour backup codes are:\n{{backup_codes}}\n\nPlease store these codes in a secure location. Each code can only be used once.\n\nBest regards,\nThe Privycs Team',
 '["app_name", "user_name", "backup_codes"]', 'auth'),

-- Security Alert
('security_alert', 'Security Alert', 'Security event notification',
 'Security Alert: {{alert_type}} - {{app_name}}',
 '<h1>Security Alert</h1><p>Hello {{user_name}},</p><p>We detected a security event on your {{app_name}} account:</p><p><strong>Event:</strong> {{alert_type}}</p><p><strong>Date:</strong> {{event_date}}</p><p><strong>IP Address:</strong> {{ip_address}}</p><p><strong>User Agent:</strong> {{user_agent}}</p><p>If this was not you, please immediately change your password and review your account activity.</p><p>Best regards,<br>The Privycs Security Team</p>',
 'Security Alert\n\nHello {{user_name}},\n\nWe detected a security event on your {{app_name}} account:\n\nEvent: {{alert_type}}\nDate: {{event_date}}\nIP Address: {{ip_address}}\nUser Agent: {{user_agent}}\n\nIf this was not you, please immediately change your password and review your account activity.\n\nBest regards,\nThe Privycs Security Team',
 '["app_name", "user_name", "alert_type", "event_date", "ip_address", "user_agent"]', 'security'),

-- Server Alert
('server_alert', 'Server Alert', 'VPN server status notification',
 'Server Alert: {{server_name}} - {{alert_type}}',
 '<h1>Server Alert</h1><p>Hello {{user_name}},</p><p>Server status update for {{server_name}}:</p><p><strong>Alert Type:</strong> {{alert_type}}</p><p><strong>Status:</strong> {{server_status}}</p><p><strong>Message:</strong> {{alert_message}}</p><p><strong>Time:</strong> {{alert_time}}</p><p>Please check your server dashboard for more details.</p><p>Best regards,<br>The Privycs Monitoring Team</p>',
 'Server Alert\n\nHello {{user_name}},\n\nServer status update for {{server_name}}:\n\nAlert Type: {{alert_type}}\nStatus: {{server_status}}\nMessage: {{alert_message}}\nTime: {{alert_time}}\n\nPlease check your server dashboard for more details.\n\nBest regards,\nThe Privycs Monitoring Team',
 '["user_name", "server_name", "alert_type", "server_status", "alert_message", "alert_time"]', 'notification');

-- Indexes for Performance
CREATE INDEX idx_smtp_configurations_enabled ON smtp_configurations(enabled);
CREATE INDEX idx_smtp_configurations_default ON smtp_configurations(is_default);

CREATE INDEX idx_email_templates_key ON email_templates(template_key);
CREATE INDEX idx_email_templates_category ON email_templates(category);
CREATE INDEX idx_email_templates_enabled ON email_templates(enabled);

CREATE INDEX idx_email_queue_status ON email_queue(status);
CREATE INDEX idx_email_queue_priority ON email_queue(priority DESC);
CREATE INDEX idx_email_queue_send_after ON email_queue(send_after);
CREATE INDEX idx_email_queue_created_at ON email_queue(created_at);
CREATE INDEX idx_email_queue_user_id ON email_queue(user_id);

CREATE INDEX idx_email_delivery_log_queue_id ON email_delivery_log(queue_id);
CREATE INDEX idx_email_delivery_log_smtp_config ON email_delivery_log(smtp_config_id);
CREATE INDEX idx_email_delivery_log_status ON email_delivery_log(status);
CREATE INDEX idx_email_delivery_log_started_at ON email_delivery_log(started_at);

CREATE INDEX idx_email_statistics_config_date ON email_statistics(smtp_config_id, date_hour);
CREATE INDEX idx_email_statistics_date ON email_statistics(date_hour);

-- Trigger for updated_at timestamps
CREATE OR REPLACE FUNCTION update_email_updated_at()
RETURNS TRIGGER AS $$
BEGIN
    NEW.updated_at = NOW();
    RETURN NEW;
END;
$$ LANGUAGE plpgsql;

CREATE TRIGGER smtp_configurations_updated_at
    BEFORE UPDATE ON smtp_configurations
    FOR EACH ROW EXECUTE FUNCTION update_email_updated_at();

CREATE TRIGGER email_templates_updated_at
    BEFORE UPDATE ON email_templates
    FOR EACH ROW EXECUTE FUNCTION update_email_updated_at();

CREATE TRIGGER email_queue_updated_at
    BEFORE UPDATE ON email_queue
    FOR EACH ROW EXECUTE FUNCTION update_email_updated_at();

-- Constraint to ensure only one default SMTP configuration
CREATE OR REPLACE FUNCTION ensure_single_default_smtp()
RETURNS TRIGGER AS $$
BEGIN
    IF NEW.is_default = true THEN
        UPDATE smtp_configurations 
        SET is_default = false 
        WHERE id != NEW.id AND is_default = true;
    END IF;
    RETURN NEW;
END;
$$ LANGUAGE plpgsql;

CREATE TRIGGER ensure_single_default_smtp_trigger
    BEFORE INSERT OR UPDATE ON smtp_configurations
    FOR EACH ROW EXECUTE FUNCTION ensure_single_default_smtp();

-- Email Queue Cleanup Functions
CREATE OR REPLACE FUNCTION cleanup_old_email_logs()
RETURNS INTEGER AS $$
DECLARE
    deleted_count INTEGER;
BEGIN
    -- Delete delivery logs older than 30 days
    DELETE FROM email_delivery_log 
    WHERE started_at < NOW() - INTERVAL '30 days';
    
    GET DIAGNOSTICS deleted_count = ROW_COUNT;
    
    -- Delete sent emails older than 7 days from queue
    DELETE FROM email_queue 
    WHERE status = 'sent' 
    AND sent_at < NOW() - INTERVAL '7 days';
    
    RETURN deleted_count;
END;
$$ LANGUAGE plpgsql;

-- Update email statistics
CREATE OR REPLACE FUNCTION update_email_statistics(
    config_id UUID,
    emails_sent_count INTEGER DEFAULT 0,
    emails_failed_count INTEGER DEFAULT 0,
    emails_bounced_count INTEGER DEFAULT 0,
    send_time_ms INTEGER DEFAULT 0
)
RETURNS VOID AS $$
DECLARE
    current_hour TIMESTAMPTZ;
BEGIN
    current_hour := date_trunc('hour', NOW());
    
    INSERT INTO email_statistics (smtp_config_id, date_hour, emails_sent, emails_failed, emails_bounced, total_send_time_ms)
    VALUES (config_id, current_hour, emails_sent_count, emails_failed_count, emails_bounced_count, send_time_ms)
    ON CONFLICT (smtp_config_id, date_hour)
    DO UPDATE SET
        emails_sent = email_statistics.emails_sent + emails_sent_count,
        emails_failed = email_statistics.emails_failed + emails_failed_count,
        emails_bounced = email_statistics.emails_bounced + emails_bounced_count,
        total_send_time_ms = email_statistics.total_send_time_ms + send_time_ms;
END;
$$ LANGUAGE plpgsql;

-- Comments for documentation
COMMENT ON TABLE smtp_configurations IS 'SMTP server configurations for sending emails';
COMMENT ON TABLE email_templates IS 'Reusable email templates with variable substitution';
COMMENT ON TABLE email_queue IS 'Queue for outbound emails with retry logic';
COMMENT ON TABLE email_delivery_log IS 'Detailed log of email delivery attempts';
COMMENT ON TABLE email_statistics IS 'Aggregated email statistics for monitoring and rate limiting';

COMMENT ON COLUMN smtp_configurations.password_encrypted IS 'AES-256-GCM encrypted SMTP password';
COMMENT ON COLUMN smtp_configurations.security_type IS 'SMTP security: none, ssl, or starttls';
COMMENT ON COLUMN email_templates.html_content IS 'HTML email content with {{variable}} placeholders';
COMMENT ON COLUMN email_templates.required_variables IS 'JSON array of required template variables';
COMMENT ON COLUMN email_queue.template_variables IS 'JSON object with values for template variables';

COMMENT ON FUNCTION cleanup_old_email_logs() IS 'Removes old email logs and sent emails for storage management';
COMMENT ON FUNCTION update_email_statistics(UUID, INTEGER, INTEGER, INTEGER, INTEGER) IS 'Updates hourly email statistics for monitoring';