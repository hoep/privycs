package main

import (
	"context"
	"database/sql"
	"github.com/hoep/privycs/pkg/logger"
)

// ensureLDAPSyncSchema creates the ldap_configurations table and adds LDAP columns to users
func ensureLDAPSyncSchema(db *sql.DB) {
	// Create ldap_configurations table (singleton row with CHECK constraint)
	_, err := db.ExecContext(context.Background(), `CREATE TABLE IF NOT EXISTS ldap_configurations (
		id INTEGER PRIMARY KEY DEFAULT 1,
		enabled BOOLEAN DEFAULT false,
		server_url TEXT DEFAULT '',
		bind_dn TEXT DEFAULT '',
		bind_password_encrypted TEXT DEFAULT '',
		base_dn TEXT DEFAULT '',
		search_filter TEXT DEFAULT '(objectClass=user)',
		username_attr TEXT DEFAULT 'sAMAccountName',
		email_attr TEXT DEFAULT 'mail',
		firstname_attr TEXT DEFAULT 'givenName',
		lastname_attr TEXT DEFAULT 'sn',
		group_filter TEXT DEFAULT '',
		group_dn TEXT DEFAULT '',
		default_role TEXT DEFAULT 'user',
		admin_group_dn TEXT DEFAULT '',
		sync_interval_hours INTEGER DEFAULT 6,
		use_tls BOOLEAN DEFAULT true,
		skip_tls_verify BOOLEAN DEFAULT false,
		sync_running BOOLEAN DEFAULT false,
		last_sync_at TIMESTAMP,
		last_sync_result TEXT DEFAULT '',
		last_sync_error TEXT DEFAULT '',
		created_at TIMESTAMP DEFAULT NOW(),
		updated_at TIMESTAMP DEFAULT NOW(),
		CONSTRAINT ldap_single_row CHECK (id = 1)
	)`)
	if err != nil {
		logger.Info("[LDAP] Warning: Failed to create ldap_configurations table: %v", err)
	}

	// Insert default row if not exists
	_, err = db.ExecContext(context.Background(), `INSERT INTO ldap_configurations (id) VALUES (1) ON CONFLICT DO NOTHING`)
	if err != nil {
		logger.Info("[LDAP] Warning: Failed to insert default LDAP config row: %v", err)
	}

	// Add LDAP columns to users table
	_, err = db.ExecContext(context.Background(), `ALTER TABLE users ADD COLUMN IF NOT EXISTS ldap_source BOOLEAN DEFAULT false`)
	if err != nil {
		logger.Info("[LDAP] Warning: Failed to add ldap_source column: %v", err)
	}

	_, err = db.ExecContext(context.Background(), `ALTER TABLE users ADD COLUMN IF NOT EXISTS ldap_dn TEXT DEFAULT ''`)
	if err != nil {
		logger.Info("[LDAP] Warning: Failed to add ldap_dn column: %v", err)
	}

	_, err = db.ExecContext(context.Background(), `ALTER TABLE users ADD COLUMN IF NOT EXISTS role_override BOOLEAN DEFAULT false`)
	if err != nil {
		logger.Info("[LDAP] Warning: Failed to add role_override column: %v", err)
	}

	logger.Info("[LDAP] Schema migration completed")
}
