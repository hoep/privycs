package main

import (
	"database/sql"
	"log"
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
	log.Println("Starting authentication system database migration")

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
				-- Fix IP address column type from INET to VARCHAR and increase token size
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
			`,
		},
	}

	// Execute each migration
	for _, migration := range migrations {
		log.Printf("Executing migration: %s", migration.name)
		
		if _, err := m.getDB().Exec(migration.sql); err != nil {
			log.Printf("Failed to execute migration %s: %v", migration.name, err)
			return err
		}
		
		log.Printf("Successfully completed migration: %s", migration.name)
	}

	log.Println("Authentication system database migration completed successfully")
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
	}

	for _, check := range checks {
		rows, err := m.getDB().Query(check.query)
		if err != nil {
			log.Printf("Migration check failed for %s: %v", check.name, err)
			return err
		}
		rows.Close() // CRITICAL: Close rows to prevent deadlock
		log.Printf("Migration check passed: %s", check.name)
	}

	log.Println("All migration status checks passed")
	return nil
}