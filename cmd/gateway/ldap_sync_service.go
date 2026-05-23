package main

import (
	"context"
	"crypto/rand"
	"crypto/tls"
	"database/sql"
	"encoding/hex"
	"fmt"
	"github.com/hoep/privycs/pkg/logger"
	"strings"
	"time"

	ldap "github.com/go-ldap/ldap/v3"
	"golang.org/x/crypto/bcrypt"
)

// LDAPConfig holds the LDAP configuration read from the database
type LDAPConfig struct {
	Enabled           bool
	ServerURL         string
	BindDN            string
	BindPassword      string // decrypted
	BaseDN            string
	SearchFilter      string
	UsernameAttr      string
	EmailAttr         string
	FirstNameAttr     string
	LastNameAttr      string
	GroupFilter       string
	GroupDN           string
	DefaultRole       string
	AdminGroupDN      string
	SyncIntervalHours int
	UseTLS            bool
	SkipTLSVerify     bool
	SyncRunning       bool
	LastSyncAt        *time.Time
	LastSyncResult    string
	LastSyncError     string
}

// LDAPUser represents a user found via LDAP search
type LDAPUser struct {
	DN        string
	Username  string
	Email     string
	FirstName string
	LastName  string
	MemberOf  []string
}

// LDAPSyncResult contains the outcome of an LDAP sync operation
type LDAPSyncResult struct {
	Created     int      `json:"created"`
	Updated     int      `json:"updated"`
	Deactivated int      `json:"deactivated"`
	Total       int      `json:"total"`
	Errors      []string `json:"errors,omitempty"`
}

// loadLDAPConfig reads and decrypts the LDAP configuration from the database
func loadLDAPConfig(ctx context.Context, g *Gateway) (*LDAPConfig, error) {
	db := g.connectionPool.GetDB()
	config := &LDAPConfig{}

	var lastSyncAt sql.NullTime
	var bindPasswordEncrypted string

	err := db.QueryRowContext(ctx, `
		SELECT enabled, server_url, bind_dn, bind_password_encrypted,
		       base_dn, search_filter, username_attr, email_attr,
		       firstname_attr, lastname_attr, group_filter, group_dn,
		       default_role, admin_group_dn, sync_interval_hours,
		       use_tls, skip_tls_verify, sync_running,
		       last_sync_at, last_sync_result, last_sync_error
		FROM ldap_configurations WHERE id = 1
	`).Scan(
		&config.Enabled, &config.ServerURL, &config.BindDN, &bindPasswordEncrypted,
		&config.BaseDN, &config.SearchFilter, &config.UsernameAttr, &config.EmailAttr,
		&config.FirstNameAttr, &config.LastNameAttr, &config.GroupFilter, &config.GroupDN,
		&config.DefaultRole, &config.AdminGroupDN, &config.SyncIntervalHours,
		&config.UseTLS, &config.SkipTLSVerify, &config.SyncRunning,
		&lastSyncAt, &config.LastSyncResult, &config.LastSyncError,
	)
	if err != nil {
		return nil, fmt.Errorf("failed to load LDAP config: %w", err)
	}

	if lastSyncAt.Valid {
		config.LastSyncAt = &lastSyncAt.Time
	}

	// Decrypt bind password if present
	if bindPasswordEncrypted != "" {
		decrypted, err := g.agentKeyManager.decryptKey(bindPasswordEncrypted)
		if err != nil {
			return nil, fmt.Errorf("failed to decrypt LDAP bind password: %w", err)
		}
		config.BindPassword = decrypted
	}

	return config, nil
}

// connectLDAP establishes and authenticates an LDAP connection
func connectLDAP(config *LDAPConfig) (*ldap.Conn, error) {
	if config.ServerURL == "" {
		return nil, fmt.Errorf("LDAP server URL is not configured")
	}

	// #nosec G402 -- bound to the admin-configured LDAPConfig.SkipTLSVerify; verification stays on unless the operator explicitly enables skip for a self-signed directory server
	tlsConfig := &tls.Config{
		InsecureSkipVerify: config.SkipTLSVerify,
	}

	var conn *ldap.Conn
	var err error

	// Parse host:port from URL (use Dial instead of DialURL for better port handling)
	serverURL := strings.TrimSpace(config.ServerURL)

	if strings.HasPrefix(serverURL, "ldaps://") {
		host := strings.TrimPrefix(serverURL, "ldaps://")
		host = strings.TrimRight(host, "/")
		if !strings.Contains(host, ":") {
			host += ":636"
		}
		conn, err = ldap.DialTLS("tcp", host, tlsConfig)
		if err != nil {
			return nil, fmt.Errorf("failed to connect to LDAPS %s: %w", host, err)
		}
	} else if strings.HasPrefix(serverURL, "ldap://") {
		host := strings.TrimPrefix(serverURL, "ldap://")
		host = strings.TrimRight(host, "/")
		if !strings.Contains(host, ":") {
			host += ":389"
		}
		conn, err = ldap.Dial("tcp", host)
		if err != nil {
			return nil, fmt.Errorf("failed to connect to LDAP %s: %w", host, err)
		}
		if config.UseTLS {
			if err := conn.StartTLS(tlsConfig); err != nil {
				_ = conn.Close()
				return nil, fmt.Errorf("StartTLS failed: %w", err)
			}
		}
	} else {
		// Treat as plain host:port
		host := strings.TrimRight(serverURL, "/")
		if !strings.Contains(host, ":") {
			host += ":389"
		}
		conn, err = ldap.Dial("tcp", host)
		if err != nil {
			return nil, fmt.Errorf("failed to connect to LDAP %s: %w", host, err)
		}
	}

	// Bind with service account credentials
	if config.BindDN != "" && config.BindPassword != "" {
		if err := conn.Bind(config.BindDN, config.BindPassword); err != nil {
			_ = conn.Close()
			return nil, fmt.Errorf("LDAP bind failed: %w", err)
		}
	}

	return conn, nil
}

// searchLDAPUsers searches for users in LDAP based on the configuration
func searchLDAPUsers(conn *ldap.Conn, config *LDAPConfig) ([]LDAPUser, error) {
	filter := config.SearchFilter
	if filter == "" {
		filter = "(objectClass=user)"
	}

	// If group_dn is set, add group membership filter
	if config.GroupDN != "" {
		filter = fmt.Sprintf("(&%s(memberOf=%s))", filter, ldap.EscapeFilter(config.GroupDN))
	}

	attributes := []string{
		config.UsernameAttr,
		config.EmailAttr,
		config.FirstNameAttr,
		config.LastNameAttr,
		"memberOf",
	}

	searchRequest := ldap.NewSearchRequest(
		config.BaseDN,
		ldap.ScopeWholeSubtree,
		ldap.NeverDerefAliases,
		0, // no size limit
		0, // no time limit
		false,
		filter,
		attributes,
		nil,
	)

	result, err := conn.Search(searchRequest)
	if err != nil {
		return nil, fmt.Errorf("LDAP search failed: %w", err)
	}

	var users []LDAPUser
	for _, entry := range result.Entries {
		user := LDAPUser{
			DN:        entry.DN,
			Username:  entry.GetAttributeValue(config.UsernameAttr),
			Email:     entry.GetAttributeValue(config.EmailAttr),
			FirstName: entry.GetAttributeValue(config.FirstNameAttr),
			LastName:  entry.GetAttributeValue(config.LastNameAttr),
			MemberOf:  entry.GetAttributeValues("memberOf"),
		}
		users = append(users, user)
	}

	return users, nil
}

// syncUsers performs a full LDAP user sync
func syncUsers(ctx context.Context, g *Gateway) (*LDAPSyncResult, error) {
	config, err := loadLDAPConfig(ctx, g)
	if err != nil {
		return nil, fmt.Errorf("failed to load LDAP config: %w", err)
	}

	if !config.Enabled {
		return nil, fmt.Errorf("LDAP sync is not enabled")
	}

	db := g.connectionPool.GetDB()

	// Mark sync as running
	_, _ = db.ExecContext(ctx, `UPDATE ldap_configurations SET sync_running = true, updated_at = NOW() WHERE id = 1`)

	// Ensure sync_running is cleared on exit
	defer func() {
		_, _ = db.ExecContext(ctx, `UPDATE ldap_configurations SET sync_running = false, updated_at = NOW() WHERE id = 1`)
	}()

	conn, err := connectLDAP(config)
	if err != nil {
		updateSyncStatus(ctx, db, "", err.Error())
		return nil, err
	}
	defer conn.Close()

	ldapUsers, err := searchLDAPUsers(conn, config)
	if err != nil {
		updateSyncStatus(ctx, db, "", err.Error())
		return nil, err
	}

	result := &LDAPSyncResult{
		Total: len(ldapUsers),
	}

	seenEmails := make(map[string]bool)

	for _, lu := range ldapUsers {
		email := strings.TrimSpace(strings.ToLower(lu.Email))
		if email == "" {
			result.Errors = append(result.Errors, fmt.Sprintf("skipping user %s: no email", lu.DN))
			continue
		}
		seenEmails[email] = true

		// Determine role
		role := config.DefaultRole
		if config.AdminGroupDN != "" {
			for _, group := range lu.MemberOf {
				if strings.EqualFold(group, config.AdminGroupDN) {
					role = "admin"
					break
				}
			}
		}

		// Check if user exists
		var existingID string
		var existingLDAPSource bool
		var existingIsActive bool
		var existingRole string
		var existingRoleOverride bool
		err := db.QueryRowContext(ctx, `SELECT id, COALESCE(ldap_source, false), is_active, role, COALESCE(role_override, false) FROM users WHERE email = $1`, email).
			Scan(&existingID, &existingLDAPSource, &existingIsActive, &existingRole, &existingRoleOverride)

		if err == sql.ErrNoRows {
			// Create new user with random password (LDAP users authenticate via LDAP bind)
			randomBytes := make([]byte, 32)
			if _, err := rand.Read(randomBytes); err != nil {
				result.Errors = append(result.Errors, fmt.Sprintf("failed to generate random password for %s: %v", email, err))
				continue
			}
			randomPassword := hex.EncodeToString(randomBytes)
			hashedPassword, err := bcrypt.GenerateFromPassword([]byte(randomPassword), 12)
			if err != nil {
				result.Errors = append(result.Errors, fmt.Sprintf("failed to hash password for %s: %v", email, err))
				continue
			}

			// Generate user ID from username or email
			userID := strings.ToLower(lu.Username)
			if userID == "" {
				userID = strings.Split(email, "@")[0]
			}
			userID = strings.ReplaceAll(userID, " ", "_")

			// Ensure unique user ID
			originalID := userID
			counter := 1
			for {
				var count int
				_ = db.QueryRowContext(ctx, "SELECT COUNT(*) FROM users WHERE id = $1", userID).Scan(&count)
				if count == 0 {
					break
				}
				counter++
				userID = fmt.Sprintf("%s_%d", originalID, counter)
			}

			firstName := lu.FirstName
			if firstName == "" {
				firstName = lu.Username
			}
			lastName := lu.LastName

			_, err = db.ExecContext(ctx, `
				INSERT INTO users (id, email, password_hash, role, first_name, last_name,
				                   is_active, ldap_source, ldap_dn, created_at, updated_at)
				VALUES ($1, $2, $3, $4, $5, $6, true, true, $7, NOW(), NOW())
			`, userID, email, string(hashedPassword), role, firstName, lastName, lu.DN)
			if err != nil {
				result.Errors = append(result.Errors, fmt.Sprintf("failed to create user %s: %v", email, err))
				continue
			}
			result.Created++
			logger.Info("[LDAP] Created user: %s (role=%s, dn=%s)", email, role, lu.DN)

		} else if err != nil {
			result.Errors = append(result.Errors, fmt.Sprintf("failed to query user %s: %v", email, err))
			continue
		} else if existingLDAPSource {
			// Update existing LDAP user
			firstName := lu.FirstName
			if firstName == "" {
				firstName = lu.Username
			}
			// Respect role_override -- don't change role if manually overridden
			updateRole := role
			if existingRoleOverride {
				updateRole = existingRole
			}
			_, err = db.ExecContext(ctx, `
				UPDATE users SET first_name = $1, last_name = $2, role = $3,
				       ldap_dn = $4, is_active = true, updated_at = NOW()
				WHERE id = $5
			`, firstName, lu.LastName, updateRole, lu.DN, existingID)
			if err != nil {
				result.Errors = append(result.Errors, fmt.Sprintf("failed to update user %s: %v", email, err))
				continue
			}
			result.Updated++
		} else {
			// User exists but is NOT ldap_source (local/OAuth user)
			// Add LDAP as additional auth method without changing role or other data
			_, err = db.ExecContext(ctx, `
				UPDATE users SET ldap_source = true, ldap_dn = $1, updated_at = NOW()
				WHERE id = $2
			`, lu.DN, existingID)
			if err != nil {
				result.Errors = append(result.Errors, fmt.Sprintf("failed to add LDAP to user %s: %v", email, err))
				continue
			}
			result.Updated++
			logger.Info("[LDAP] Added LDAP auth to existing user: %s (dn=%s)", email, lu.DN)
		}
	}

	// Deactivate LDAP users that were not seen in this sync
	if len(seenEmails) > 0 {
		emailList := make([]string, 0, len(seenEmails))
		for email := range seenEmails {
			emailList = append(emailList, email)
		}

		// Build parameterized query for deactivation
		placeholders := make([]string, len(emailList))
		args := make([]interface{}, len(emailList))
		for i, email := range emailList {
			placeholders[i] = fmt.Sprintf("$%d", i+1)
			args[i] = email
		}

		// #nosec G201 -- only $N placeholder indices are interpolated; values are bound via args (parameterized query)
		query := fmt.Sprintf(
			`UPDATE users SET is_active = false, updated_at = NOW() WHERE ldap_source = true AND is_active = true AND email NOT IN (%s)`,
			strings.Join(placeholders, ","),
		)

		res, err := db.ExecContext(ctx, query, args...)
		if err != nil {
			logger.Info("[LDAP] Warning: Failed to deactivate removed LDAP users: %v", err)
		} else {
			if rows, _ := res.RowsAffected(); rows > 0 {
				result.Deactivated = int(rows)
				logger.Info("[LDAP] Deactivated %d LDAP users no longer in directory", rows)
			}
		}
	} else {
		// No users found at all -- deactivate all LDAP users
		res, err := db.ExecContext(ctx, `UPDATE users SET is_active = false, updated_at = NOW() WHERE ldap_source = true AND is_active = true`)
		if err != nil {
			logger.Info("[LDAP] Warning: Failed to deactivate all LDAP users: %v", err)
		} else {
			if rows, _ := res.RowsAffected(); rows > 0 {
				result.Deactivated = int(rows)
			}
		}
	}

	// Update sync status
	resultSummary := fmt.Sprintf("created=%d, updated=%d, deactivated=%d, total=%d, errors=%d",
		result.Created, result.Updated, result.Deactivated, result.Total, len(result.Errors))
	syncError := ""
	if len(result.Errors) > 0 {
		syncError = strings.Join(result.Errors, "; ")
	}
	updateSyncStatus(ctx, db, resultSummary, syncError)

	logger.Info("[LDAP] Sync completed: %s", resultSummary)
	return result, nil
}

// updateSyncStatus updates the last sync status in the database
func updateSyncStatus(ctx context.Context, db *sql.DB, resultText, errorText string) {
	_, _ = db.ExecContext(ctx, `
		UPDATE ldap_configurations
		SET last_sync_at = NOW(), last_sync_result = $1, last_sync_error = $2, updated_at = NOW()
		WHERE id = 1
	`, resultText, errorText)
}

// testLDAPConnection tests the LDAP connection and returns the number of users found
func testLDAPConnection(ctx context.Context, g *Gateway) (int, error) {
	config, err := loadLDAPConfig(ctx, g)
	if err != nil {
		return 0, err
	}

	conn, err := connectLDAP(config)
	if err != nil {
		return 0, err
	}
	defer conn.Close()

	// Search with a small size limit to validate configuration
	filter := config.SearchFilter
	if filter == "" {
		filter = "(objectClass=user)"
	}
	if config.GroupDN != "" {
		filter = fmt.Sprintf("(&%s(memberOf=%s))", filter, ldap.EscapeFilter(config.GroupDN))
	}

	searchRequest := ldap.NewSearchRequest(
		config.BaseDN,
		ldap.ScopeWholeSubtree,
		ldap.NeverDerefAliases,
		5,  // limit to 5 results for test
		10, // 10 second time limit
		false,
		filter,
		[]string{config.EmailAttr},
		nil,
	)

	result, err := conn.Search(searchRequest)
	if err != nil {
		return 0, fmt.Errorf("LDAP search failed: %w", err)
	}

	return len(result.Entries), nil
}

// authenticateViaLDAP authenticates a user against LDAP using their email and password
func authenticateViaLDAP(ctx context.Context, g *Gateway, email, password string) error {
	config, err := loadLDAPConfig(ctx, g)
	if err != nil {
		return fmt.Errorf("failed to load LDAP config: %w", err)
	}

	if !config.Enabled {
		return fmt.Errorf("LDAP authentication is not enabled")
	}

	// Connect with service account
	conn, err := connectLDAP(config)
	if err != nil {
		return fmt.Errorf("failed to connect to LDAP: %w", err)
	}
	defer conn.Close()

	// Search for the user by email to find their DN
	filter := fmt.Sprintf("(%s=%s)", config.EmailAttr, ldap.EscapeFilter(email))
	searchRequest := ldap.NewSearchRequest(
		config.BaseDN,
		ldap.ScopeWholeSubtree,
		ldap.NeverDerefAliases,
		1,
		10,
		false,
		filter,
		[]string{"dn"},
		nil,
	)

	result, err := conn.Search(searchRequest)
	if err != nil {
		return fmt.Errorf("LDAP user search failed: %w", err)
	}

	if len(result.Entries) == 0 {
		return fmt.Errorf("user not found in LDAP directory")
	}

	userDN := result.Entries[0].DN

	// Re-bind with the user's credentials to authenticate
	err = conn.Bind(userDN, password)
	if err != nil {
		return fmt.Errorf("LDAP authentication failed: %w", err)
	}

	return nil
}

// runScheduledLDAPSync checks if it is time to run an LDAP sync and executes it
func runScheduledLDAPSync(g *Gateway) {
	config, err := loadLDAPConfig(context.Background(), g)
	if err != nil {
		logger.Info("[LDAP] Failed to load config for scheduled sync: %v", err)
		return
	}

	if !config.Enabled || config.SyncRunning {
		return
	}

	// Check if sync interval has elapsed
	if config.LastSyncAt != nil {
		nextSync := config.LastSyncAt.Add(time.Duration(config.SyncIntervalHours) * time.Hour)
		if time.Now().Before(nextSync) {
			return
		}
	}

	logger.Info("[LDAP] Starting scheduled LDAP sync")
	result, err := syncUsers(context.Background(), g)
	if err != nil {
		logger.Info("[LDAP] Scheduled sync failed: %v", err)
		return
	}
	logger.Info("[LDAP] Scheduled sync completed: created=%d, updated=%d, deactivated=%d",
		result.Created, result.Updated, result.Deactivated)
}
