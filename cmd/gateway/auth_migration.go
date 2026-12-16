package main

import (
	"context"
	"database/sql"

	"github.com/hoep/privycs/pkg/logger"
)

// AuthMigration handles database schema migration for authentication system
type AuthMigration struct {
	getDB func() *sql.DB // Function to get database connection from pool
}

// NewAuthMigration creates new auth migration instance
func NewAuthMigration(getDB func() *sql.DB) *AuthMigration {
	return &AuthMigration{getDB: getDB}
}

// RunMigration executes all authentication-related database migrations
func (m *AuthMigration) RunMigration() error {
	logger.Info("Starting authentication system database migration")

	migrations := []struct {
		name string
		sql  string
	}{
		{
			name: "extend_users_table_auth_fields",
			sql: `
				-- Extend existing users table with authentication fields
				ALTER TABLE users ADD COLUMN IF NOT EXISTS password_hash VARCHAR(255);
				ALTER TABLE users ADD COLUMN IF NOT EXISTS role VARCHAR(50) DEFAULT 'user';
				ALTER TABLE users ADD COLUMN IF NOT EXISTS is_active BOOLEAN DEFAULT true;
				ALTER TABLE users ADD COLUMN IF NOT EXISTS last_login TIMESTAMP;
				ALTER TABLE users ADD COLUMN IF NOT EXISTS failed_attempts INTEGER DEFAULT 0;
				ALTER TABLE users ADD COLUMN IF NOT EXISTS locked_until TIMESTAMP;

				-- Multi-Factor Authentication fields
				ALTER TABLE users ADD COLUMN IF NOT EXISTS mfa_enabled BOOLEAN DEFAULT false;
				ALTER TABLE users ADD COLUMN IF NOT EXISTS totp_enabled BOOLEAN DEFAULT false;
				ALTER TABLE users ADD COLUMN IF NOT EXISTS passkey_enabled BOOLEAN DEFAULT false;

				-- Password management fields
				ALTER TABLE users ADD COLUMN IF NOT EXISTS password_changed_at TIMESTAMP;
				ALTER TABLE users ADD COLUMN IF NOT EXISTS password_reset_token VARCHAR(255);
				ALTER TABLE users ADD COLUMN IF NOT EXISTS password_reset_expires TIMESTAMP;
			`,
		},
		{
			name: "create_performance_indexes",
			sql: `
				-- Performance and security indexes
				CREATE UNIQUE INDEX IF NOT EXISTS idx_users_email ON users(email);
				CREATE INDEX IF NOT EXISTS idx_users_role ON users(role);
				CREATE INDEX IF NOT EXISTS idx_users_active ON users(is_active);
				CREATE INDEX IF NOT EXISTS idx_users_mfa ON users(mfa_enabled);
				CREATE INDEX IF NOT EXISTS idx_users_reset_token ON users(password_reset_token);
			`,
		},
		{
			name: "create_auth_audit_log_table",
			sql: `
				CREATE TABLE IF NOT EXISTS auth_audit_log (
					id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
					user_id VARCHAR(255),
					email VARCHAR(255),
					action VARCHAR(100) NOT NULL, -- 'login', 'logout', 'failed_login', 'token_refresh', 'password_change'
					ip_address VARCHAR(45),
					user_agent TEXT,
					success BOOLEAN NOT NULL,
					error_message TEXT,
					metadata JSONB, -- Additional context data
					created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP
				);
			`,
		},
		{
			name: "create_audit_log_indexes",
			sql: `
				CREATE INDEX IF NOT EXISTS idx_auth_audit_user_id ON auth_audit_log(user_id);
				CREATE INDEX IF NOT EXISTS idx_auth_audit_created_at ON auth_audit_log(created_at);
				CREATE INDEX IF NOT EXISTS idx_auth_audit_action ON auth_audit_log(action);
				CREATE INDEX IF NOT EXISTS idx_auth_audit_ip ON auth_audit_log(ip_address);
			`,
		},
		{
			name: "create_totp_secrets_table",
			sql: `
				CREATE TABLE IF NOT EXISTS user_totp_secrets (
					id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
					user_id VARCHAR(255) REFERENCES users(id) ON DELETE CASCADE,
					secret_key VARCHAR(255) NOT NULL,
					backup_codes TEXT[], -- Encrypted backup codes
					verified BOOLEAN DEFAULT false,
					created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
					last_used TIMESTAMP,

					UNIQUE(user_id)
				);

				CREATE INDEX IF NOT EXISTS idx_totp_user_id ON user_totp_secrets(user_id);
			`,
		},
		{
			name: "create_user_passkeys_table",
			sql: `
				CREATE TABLE IF NOT EXISTS user_passkeys (
					id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
					user_id VARCHAR(255) REFERENCES users(id) ON DELETE CASCADE,
					credential_id TEXT NOT NULL,
					public_key BYTEA NOT NULL,
					name VARCHAR(255) NOT NULL, -- "YubiKey 5", "iPhone TouchID", "Windows Hello"
					aaguid UUID, -- Authenticator AAGUID
					sign_count BIGINT DEFAULT 0,
					created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
					last_used TIMESTAMP,

					UNIQUE(credential_id)
				);

				CREATE INDEX IF NOT EXISTS idx_passkey_user_id ON user_passkeys(user_id);
				CREATE INDEX IF NOT EXISTS idx_passkey_credential_id ON user_passkeys(credential_id);
			`,
		},
		{
			name: "create_user_sessions_table",
			sql: `
				CREATE TABLE IF NOT EXISTS user_sessions (
					id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
					user_id VARCHAR(255) REFERENCES users(id) ON DELETE CASCADE,
					session_token VARCHAR(255) NOT NULL,
					refresh_token VARCHAR(255),
					ip_address VARCHAR(45),
					user_agent TEXT,
					expires_at TIMESTAMP NOT NULL,
					refresh_expires_at TIMESTAMP,
					revoked BOOLEAN DEFAULT false,
					revoked_at TIMESTAMP,
					created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
					last_activity TIMESTAMP DEFAULT CURRENT_TIMESTAMP,

					UNIQUE(session_token),
					UNIQUE(refresh_token)
				);

				CREATE INDEX IF NOT EXISTS idx_sessions_user_id ON user_sessions(user_id);
				CREATE INDEX IF NOT EXISTS idx_sessions_token ON user_sessions(session_token);
				CREATE INDEX IF NOT EXISTS idx_sessions_refresh_token ON user_sessions(refresh_token);
				CREATE INDEX IF NOT EXISTS idx_sessions_expires ON user_sessions(expires_at);
			`,
		},
		{
			name: "fix_ip_address_column_type",
			sql: `
				-- Fix IP address column type from INET to VARCHAR and increase token size.
				-- Rebuilds the table only while it still has the old shape. This list
				-- runs on every gateway start; unguarded, the DROP deleted every
				-- session on each restart, so every console user was signed out as
				-- soon as the access token expired.
				DO $$
				BEGIN
				IF EXISTS (
					SELECT 1 FROM information_schema.columns
					WHERE table_schema = current_schema() AND table_name = 'user_sessions'
					  AND ((column_name = 'ip_address' AND data_type = 'inet')
					    OR (column_name IN ('session_token', 'refresh_token') AND data_type <> 'text'))
				) THEN
				DROP TABLE IF EXISTS user_sessions;
				CREATE TABLE user_sessions (
					id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
					user_id VARCHAR(255) REFERENCES users(id) ON DELETE CASCADE,
					session_token TEXT NOT NULL,
					refresh_token TEXT,
					ip_address VARCHAR(45),
					user_agent TEXT,
					expires_at TIMESTAMP NOT NULL,
					refresh_expires_at TIMESTAMP,
					revoked BOOLEAN DEFAULT false,
					revoked_at TIMESTAMP,
					created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
					last_activity TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
					UNIQUE(session_token),
					UNIQUE(refresh_token)
				);
				CREATE INDEX idx_sessions_user_id ON user_sessions(user_id);
				CREATE INDEX idx_sessions_token ON user_sessions(session_token);
				CREATE INDEX idx_sessions_refresh_token ON user_sessions(refresh_token);
				CREATE INDEX idx_sessions_expires ON user_sessions(expires_at);
				END IF;
				END $$;
			`,
		},
		{
			name: "create_oauth_providers_table",
			sql: `
				CREATE TABLE IF NOT EXISTS oauth_providers (
					id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
					name VARCHAR(255) NOT NULL,
					provider_type VARCHAR(50) NOT NULL, -- 'google', 'github', 'microsoft', 'gitlab', 'discord', 'custom'
					client_id VARCHAR(255) NOT NULL,
					client_secret_encrypted TEXT,
					encryption_key_id VARCHAR(255),
					auth_url TEXT NOT NULL,
					token_url TEXT NOT NULL,
					user_info_url TEXT NOT NULL,
					scopes JSONB DEFAULT '[]',
					additional_params JSONB,
					button_text VARCHAR(100) DEFAULT 'Sign in',
					button_color VARCHAR(20) DEFAULT '#000000',
					icon_url TEXT,
					display_order INTEGER DEFAULT 0,
					enabled BOOLEAN DEFAULT true,
					allow_registration BOOLEAN DEFAULT true,
					auto_link_accounts BOOLEAN DEFAULT false,
					require_email_verification BOOLEAN DEFAULT true,
					pkce_enabled BOOLEAN DEFAULT true,
					state_verification BOOLEAN DEFAULT true,
					created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
					updated_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
					created_by VARCHAR(255),
					updated_by VARCHAR(255),

					UNIQUE(name),
					UNIQUE(client_id)
				);
			`,
		},
		{
			name: "create_oauth_providers_indexes",
			sql: `
				CREATE INDEX IF NOT EXISTS idx_oauth_providers_type ON oauth_providers(provider_type);
				CREATE INDEX IF NOT EXISTS idx_oauth_providers_enabled ON oauth_providers(enabled);
				CREATE INDEX IF NOT EXISTS idx_oauth_providers_order ON oauth_providers(display_order);
				CREATE INDEX IF NOT EXISTS idx_oauth_providers_created_by ON oauth_providers(created_by);
			`,
		},
		{
			name: "create_oauth_states_table",
			sql: `
				CREATE TABLE IF NOT EXISTS oauth_states (
					id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
					state_token VARCHAR(255) NOT NULL,
					provider_id UUID REFERENCES oauth_providers(id) ON DELETE CASCADE,
					code_verifier VARCHAR(128),
					code_challenge VARCHAR(128),
					code_challenge_method VARCHAR(10) DEFAULT 'S256',
					original_url TEXT,
					user_agent TEXT,
					ip_address VARCHAR(45),
					created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
					expires_at TIMESTAMP NOT NULL,
					used_at TIMESTAMP,

					UNIQUE(state_token)
				);
			`,
		},
		{
			name: "create_oauth_states_indexes",
			sql: `
				CREATE INDEX IF NOT EXISTS idx_oauth_states_token ON oauth_states(state_token);
				CREATE INDEX IF NOT EXISTS idx_oauth_states_provider ON oauth_states(provider_id);
				CREATE INDEX IF NOT EXISTS idx_oauth_states_expires ON oauth_states(expires_at);
				CREATE INDEX IF NOT EXISTS idx_oauth_states_used ON oauth_states(used_at);
			`,
		},
		{
			name: "create_user_oauth_accounts_table",
			sql: `
				CREATE TABLE IF NOT EXISTS user_oauth_accounts (
					id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
					user_id VARCHAR(255) REFERENCES users(id) ON DELETE CASCADE,
					provider_id UUID REFERENCES oauth_providers(id) ON DELETE CASCADE,
					provider_user_id VARCHAR(255) NOT NULL,
					provider_username VARCHAR(255),
					provider_email VARCHAR(255),
					provider_display_name VARCHAR(255),
					provider_avatar_url TEXT,
					provider_data JSONB,
					account_status VARCHAR(20) DEFAULT 'active', -- 'active', 'disabled', 'suspended'
					last_login_at TIMESTAMP,
					login_count INTEGER DEFAULT 0,
					linked_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
					updated_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,

					UNIQUE(provider_id, provider_user_id),
					UNIQUE(user_id, provider_id)
				);
			`,
		},
		{
			name: "create_user_oauth_accounts_indexes",
			sql: `
				CREATE INDEX IF NOT EXISTS idx_oauth_accounts_user_id ON user_oauth_accounts(user_id);
				CREATE INDEX IF NOT EXISTS idx_oauth_accounts_provider_id ON user_oauth_accounts(provider_id);
				CREATE INDEX IF NOT EXISTS idx_oauth_accounts_provider_user_id ON user_oauth_accounts(provider_user_id);
				CREATE INDEX IF NOT EXISTS idx_oauth_accounts_status ON user_oauth_accounts(account_status);
				CREATE INDEX IF NOT EXISTS idx_oauth_accounts_last_login ON user_oauth_accounts(last_login_at);
			`,
		},
		{
			name: "add_provider_name_to_oauth_accounts",
			sql: `
				ALTER TABLE user_oauth_accounts
				ADD COLUMN IF NOT EXISTS provider_name VARCHAR(255);
			`,
		},
		{
			name: "add_access_token_to_oauth_accounts",
			sql: `
				ALTER TABLE user_oauth_accounts
				ADD COLUMN IF NOT EXISTS access_token TEXT,
				ADD COLUMN IF NOT EXISTS refresh_token TEXT,
				ADD COLUMN IF NOT EXISTS token_expires_at TIMESTAMP;
			`,
		},
		{
			name: "fix_auth_audit_log_event_type",
			sql: `
				ALTER TABLE auth_audit_log
				ADD COLUMN IF NOT EXISTS event_type VARCHAR(100);
				UPDATE auth_audit_log SET event_type = action WHERE event_type IS NULL;
			`,
		},
		{
			name: "fix_oauth_accounts_encryption_key_nullable",
			sql: `
				ALTER TABLE user_oauth_accounts
				ALTER COLUMN encryption_key_id DROP NOT NULL;
			`,
		},
		{
			name: "fix_oauth_providers_icon_url_size",
			sql: `
				-- Change icon_url from VARCHAR(500) to TEXT to support base64 encoded images
				ALTER TABLE oauth_providers
				ALTER COLUMN icon_url TYPE TEXT;
			`,
		},
	}

	// Execute each migration
	for _, migration := range migrations {
		logger.Info("Executing migration: %s", migration.name)

		if _, err := m.getDB().ExecContext(context.Background(), migration.sql); err != nil {
			logger.Info("Failed to execute migration %s: %v", migration.name, err)
			return err
		}

		logger.Info("Successfully completed migration: %s", migration.name)
	}

	logger.Info("Authentication system database migration completed successfully")
	return nil
}

// CheckMigrationStatus verifies that all required tables and columns exist
func (m *AuthMigration) CheckMigrationStatus() error {
	checks := []struct {
		name  string
		query string
	}{
		{
			name:  "users_table_auth_columns",
			query: "SELECT column_name FROM information_schema.columns WHERE table_name='users' AND column_name IN ('password_hash', 'role', 'is_active', 'mfa_enabled')",
		},
		{
			name:  "auth_audit_log_table",
			query: "SELECT table_name FROM information_schema.tables WHERE table_name='auth_audit_log'",
		},
		{
			name:  "user_totp_secrets_table",
			query: "SELECT table_name FROM information_schema.tables WHERE table_name='user_totp_secrets'",
		},
		{
			name:  "user_passkeys_table",
			query: "SELECT table_name FROM information_schema.tables WHERE table_name='user_passkeys'",
		},
		{
			name:  "user_sessions_table",
			query: "SELECT table_name FROM information_schema.tables WHERE table_name='user_sessions'",
		},
		{
			name:  "oauth_providers_table",
			query: "SELECT table_name FROM information_schema.tables WHERE table_name='oauth_providers'",
		},
		{
			name:  "oauth_states_table",
			query: "SELECT table_name FROM information_schema.tables WHERE table_name='oauth_states'",
		},
		{
			name:  "user_oauth_accounts_table",
			query: "SELECT table_name FROM information_schema.tables WHERE table_name='user_oauth_accounts'",
		},
	}

	for _, check := range checks {
		rows, err := m.getDB().QueryContext(context.Background(), check.query)
		if err != nil {
			logger.Info("Migration check failed for %s: %v", check.name, err)
			return err
		}
		_ = rows.Close() // CRITICAL: Close rows to prevent deadlock
		logger.Info("Migration check passed: %s", check.name)
	}

	logger.Info("All migration status checks passed")
	return nil
}
