-- Privycs Database Initialization Script
-- Phase 1: Development Environment Setup

-- Create additional databases for microservices
CREATE DATABASE user_service_dev;
CREATE DATABASE orchestrator_service_dev;
CREATE DATABASE security_service_dev;
CREATE DATABASE monitoring_service_dev;
CREATE DATABASE analytics_service_dev;

-- Create users for each service (development only)
CREATE USER user_service WITH PASSWORD 'user_service_dev_password';
CREATE USER orchestrator_service WITH PASSWORD 'orchestrator_service_dev_password';
CREATE USER security_service WITH PASSWORD 'security_service_dev_password';
CREATE USER monitoring_service WITH PASSWORD 'monitoring_service_dev_password';
CREATE USER analytics_service WITH PASSWORD 'analytics_service_dev_password';

-- Grant permissions (principle of least privilege)
GRANT CONNECT ON DATABASE user_service_dev TO user_service;
GRANT CONNECT ON DATABASE orchestrator_service_dev TO orchestrator_service;
GRANT CONNECT ON DATABASE security_service_dev TO security_service;
GRANT CONNECT ON DATABASE monitoring_service_dev TO monitoring_service;
GRANT CONNECT ON DATABASE analytics_service_dev TO analytics_service;

-- Create extensions for main database
\c privycs_dev;
CREATE EXTENSION IF NOT EXISTS "uuid-ossp";
CREATE EXTENSION IF NOT EXISTS "pgcrypto";
CREATE EXTENSION IF NOT EXISTS "pg_stat_statements";

-- Enable row level security for GDPR compliance
ALTER DATABASE privycs_dev SET row_security = on;

-- Create audit schema for compliance logging
CREATE SCHEMA IF NOT EXISTS audit;

-- Create audit function for automatic logging
CREATE OR REPLACE FUNCTION audit.audit_trigger_function()
RETURNS TRIGGER AS $$
BEGIN
    IF TG_OP = 'DELETE' THEN
        INSERT INTO audit.audit_log (
            table_name,
            operation,
            old_values,
            user_name,
            timestamp
        ) VALUES (
            TG_TABLE_NAME,
            TG_OP,
            row_to_json(OLD),
            current_user,
            current_timestamp
        );
        RETURN OLD;
    ELSIF TG_OP = 'UPDATE' THEN
        INSERT INTO audit.audit_log (
            table_name,
            operation,
            old_values,
            new_values,
            user_name,
            timestamp
        ) VALUES (
            TG_TABLE_NAME,
            TG_OP,
            row_to_json(OLD),
            row_to_json(NEW),
            current_user,
            current_timestamp
        );
        RETURN NEW;
    ELSIF TG_OP = 'INSERT' THEN
        INSERT INTO audit.audit_log (
            table_name,
            operation,
            new_values,
            user_name,
            timestamp
        ) VALUES (
            TG_TABLE_NAME,
            TG_OP,
            row_to_json(NEW),
            current_user,
            current_timestamp
        );
        RETURN NEW;
    END IF;
    RETURN NULL;
END;
$$ LANGUAGE plpgsql SECURITY DEFINER;

-- Create audit log table
CREATE TABLE IF NOT EXISTS audit.audit_log (
    id SERIAL PRIMARY KEY,
    table_name TEXT NOT NULL,
    operation TEXT NOT NULL,
    old_values JSONB,
    new_values JSONB,
    user_name TEXT NOT NULL,
    timestamp TIMESTAMP WITH TIME ZONE NOT NULL DEFAULT CURRENT_TIMESTAMP
);

-- Create indexes for performance
CREATE INDEX IF NOT EXISTS idx_audit_log_table_name ON audit.audit_log(table_name);
CREATE INDEX IF NOT EXISTS idx_audit_log_timestamp ON audit.audit_log(timestamp);
CREATE INDEX IF NOT EXISTS idx_audit_log_user ON audit.audit_log(user_name);

-- Initialize each service database
\c user_service_dev;
CREATE EXTENSION IF NOT EXISTS "uuid-ossp";
CREATE EXTENSION IF NOT EXISTS "pgcrypto";
ALTER DATABASE user_service_dev SET row_security = on;

\c orchestrator_service_dev;
CREATE EXTENSION IF NOT EXISTS "uuid-ossp";
CREATE EXTENSION IF NOT EXISTS "pgcrypto";
ALTER DATABASE orchestrator_service_dev SET row_security = on;

\c security_service_dev;
CREATE EXTENSION IF NOT EXISTS "uuid-ossp";
CREATE EXTENSION IF NOT EXISTS "pgcrypto";
ALTER DATABASE security_service_dev SET row_security = on;

\c monitoring_service_dev;
CREATE EXTENSION IF NOT EXISTS "uuid-ossp";
CREATE EXTENSION IF NOT EXISTS "pgcrypto";
ALTER DATABASE monitoring_service_dev SET row_security = on;

\c analytics_service_dev;
CREATE EXTENSION IF NOT EXISTS "uuid-ossp";
CREATE EXTENSION IF NOT EXISTS "pgcrypto";
ALTER DATABASE analytics_service_dev SET row_security = on;
