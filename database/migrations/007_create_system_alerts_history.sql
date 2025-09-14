-- Migration: Create System Alerts History Table
-- Purpose: Store all system alerts for historical analysis and compliance
-- Author: Privycs Team
-- Date: 2025-09-14

-- Drop table if exists (for development only)
DROP TABLE IF EXISTS system_alerts_history CASCADE;

-- Create system alerts history table with comprehensive tracking
CREATE TABLE system_alerts_history (
    -- Primary identification
    id BIGSERIAL PRIMARY KEY,
    alert_id VARCHAR(100) UNIQUE NOT NULL,
    
    -- Alert classification
    alert_type VARCHAR(100) NOT NULL, -- cpu_usage, memory_usage, vpn_high_latency, etc.
    severity VARCHAR(20) NOT NULL CHECK (severity IN ('info', 'warning', 'critical')),
    category VARCHAR(50) NOT NULL, -- system, vpn, network, security, etc.
    
    -- Alert details
    title VARCHAR(255) NOT NULL,
    message TEXT NOT NULL,
    
    -- Metrics at time of alert
    metric_value DECIMAL(10,2),
    threshold_value DECIMAL(10,2),
    
    -- Timestamps
    created_at TIMESTAMP WITH TIME ZONE NOT NULL DEFAULT CURRENT_TIMESTAMP,
    acknowledged_at TIMESTAMP WITH TIME ZONE,
    resolved_at TIMESTAMP WITH TIME ZONE,
    
    -- Resolution details
    resolved BOOLEAN DEFAULT FALSE,
    resolution_method VARCHAR(50), -- auto, manual, timeout
    resolved_by VARCHAR(100), -- username or 'system'
    
    -- Additional context
    server_id VARCHAR(100),
    agent_id VARCHAR(100),
    hostname VARCHAR(255),
    
    -- Actions taken
    actions_available JSONB, -- [{label: "View Details", action: "view_cpu"}]
    actions_taken JSONB, -- [{action: "restart_service", timestamp: "...", user: "..."}]
    
    -- Alert metadata
    metadata JSONB, -- Additional flexible data storage
    
    -- For tracking and compliance
    cooldown_until TIMESTAMP WITH TIME ZONE,
    notification_sent BOOLEAN DEFAULT FALSE,
    
    -- Indexing for performance
    INDEX idx_alerts_created_at (created_at DESC),
    INDEX idx_alerts_severity (severity),
    INDEX idx_alerts_category (category),
    INDEX idx_alerts_resolved (resolved),
    INDEX idx_alerts_server_id (server_id),
    INDEX idx_alerts_type_severity (alert_type, severity),
    INDEX idx_alerts_hostname (hostname)
);

-- Create function to automatically resolve old unresolved alerts
CREATE OR REPLACE FUNCTION auto_resolve_old_alerts()
RETURNS void AS $$
BEGIN
    UPDATE system_alerts_history
    SET 
        resolved = TRUE,
        resolved_at = CURRENT_TIMESTAMP,
        resolution_method = 'timeout'
    WHERE 
        resolved = FALSE
        AND created_at < CURRENT_TIMESTAMP - INTERVAL '24 hours'
        AND severity != 'critical';
END;
$$ LANGUAGE plpgsql;

-- Create alert statistics view for dashboard
CREATE OR REPLACE VIEW alert_statistics AS
SELECT 
    COUNT(*) FILTER (WHERE created_at > CURRENT_TIMESTAMP - INTERVAL '24 hours') as last_24h,
    COUNT(*) FILTER (WHERE created_at > CURRENT_TIMESTAMP - INTERVAL '1 hour') as last_hour,
    COUNT(*) FILTER (WHERE severity = 'critical' AND resolved = FALSE) as active_critical,
    COUNT(*) FILTER (WHERE severity = 'warning' AND resolved = FALSE) as active_warning,
    COUNT(*) FILTER (WHERE resolved = TRUE AND resolved_at > CURRENT_TIMESTAMP - INTERVAL '24 hours') as resolved_24h,
    COUNT(*) as total_alerts,
    COUNT(*) FILTER (WHERE resolved = FALSE) as active_alerts
FROM system_alerts_history;

-- Create alert frequency analysis view
CREATE OR REPLACE VIEW alert_frequency_analysis AS
SELECT 
    alert_type,
    severity,
    COUNT(*) as occurrence_count,
    AVG(EXTRACT(EPOCH FROM (COALESCE(resolved_at, CURRENT_TIMESTAMP) - created_at))/60)::DECIMAL(10,2) as avg_duration_minutes,
    MAX(created_at) as last_occurrence,
    COUNT(*) FILTER (WHERE resolved = FALSE) as currently_active
FROM system_alerts_history
WHERE created_at > CURRENT_TIMESTAMP - INTERVAL '7 days'
GROUP BY alert_type, severity
ORDER BY occurrence_count DESC;

-- Grant permissions
GRANT ALL PRIVILEGES ON TABLE system_alerts_history TO privycs;
GRANT USAGE, SELECT ON SEQUENCE system_alerts_history_id_seq TO privycs;
GRANT SELECT ON alert_statistics TO privycs;
GRANT SELECT ON alert_frequency_analysis TO privycs;

-- Comments for documentation
COMMENT ON TABLE system_alerts_history IS 'Complete history of all system alerts for audit and analysis';
COMMENT ON COLUMN system_alerts_history.alert_id IS 'Unique identifier for the alert (frontend generated)';
COMMENT ON COLUMN system_alerts_history.alert_type IS 'Type of alert (cpu_usage, memory_usage, etc.)';
COMMENT ON COLUMN system_alerts_history.severity IS 'Alert severity level: info, warning, or critical';
COMMENT ON COLUMN system_alerts_history.metric_value IS 'The actual metric value that triggered the alert';
COMMENT ON COLUMN system_alerts_history.threshold_value IS 'The threshold that was exceeded';
COMMENT ON COLUMN system_alerts_history.actions_available IS 'JSON array of possible actions for this alert';
COMMENT ON COLUMN system_alerts_history.actions_taken IS 'JSON array of actions that were actually taken';