-- =============================================================================
-- Privycs Database Schema - Rollback User Management Tables
-- Migration: 001 - Drop Users and Authentication Tables
-- =============================================================================

-- Drop triggers first
DROP TRIGGER IF EXISTS update_users_updated_at ON users;

-- Drop functions
DROP FUNCTION IF EXISTS update_updated_at_column();
DROP FUNCTION IF EXISTS clean_expired_tokens();

-- Drop tables in reverse order of dependencies
DROP TABLE IF EXISTS email_verification_tokens;
DROP TABLE IF EXISTS password_reset_tokens;
DROP TABLE IF EXISTS audit_logs;
DROP TABLE IF EXISTS user_sessions;
DROP TABLE IF EXISTS users;

-- Note: We keep extensions as they might be used by other parts of the system
-- DROP EXTENSION IF EXISTS "pgcrypto";
-- DROP EXTENSION IF EXISTS "uuid-ossp";
