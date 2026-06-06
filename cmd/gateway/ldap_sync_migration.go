package main

import (
	"context"
	"database/sql"

	"github.com/hoep/privycs/internal/gateway/repository"
	"github.com/hoep/privycs/pkg/logger"
)

// ensureLDAPSyncSchema creates the ldap_configurations table and adds LDAP columns to users
func ensureLDAPSyncSchema(db *sql.DB) {
	ctx := context.Background()
	ldapRepo := repository.NewLdapSQL(db)

	// Create ldap_configurations table (singleton row with CHECK constraint)
	if err := ldapRepo.CreateLDAPConfigTable(ctx); err != nil {
		logger.Info("[LDAP] Warning: Failed to create ldap_configurations table: %v", err)
	}

	// Insert default row if not exists
	if err := ldapRepo.SeedLDAPConfigRow(ctx); err != nil {
		logger.Info("[LDAP] Warning: Failed to insert default LDAP config row: %v", err)
	}

	// Add LDAP columns to users table
	if err := ldapRepo.AddUserLDAPSourceColumn(ctx); err != nil {
		logger.Info("[LDAP] Warning: Failed to add ldap_source column: %v", err)
	}

	if err := ldapRepo.AddUserLDAPDNColumn(ctx); err != nil {
		logger.Info("[LDAP] Warning: Failed to add ldap_dn column: %v", err)
	}

	if err := ldapRepo.AddUserRoleOverrideColumn(ctx); err != nil {
		logger.Info("[LDAP] Warning: Failed to add role_override column: %v", err)
	}

	logger.Info("[LDAP] Schema migration completed")
}
