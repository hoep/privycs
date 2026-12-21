package main

import (
	"context"
	"crypto/rand"
	"crypto/tls"
	"database/sql"
	"encoding/hex"
	"errors"
	"fmt"
	"strings"
	"testing"
	"time"

	"github.com/hoep/privycs/internal/gateway/repository"
	"github.com/hoep/privycs/pkg/logger"

	ldap "github.com/go-ldap/ldap/v3"
	"golang.org/x/crypto/bcrypt"
)

// errLDAPInvalidCredentials marks an LDAP bind failure that is a genuine
// wrong-password (AD sub-code data 52e), as opposed to an infrastructure error
// (server down, TLS) or an account-state error (disabled/expired/must-change).
// Only genuine credential rejections should count toward the account lockout.
var errLDAPInvalidCredentials = errors.New("ldap: invalid credentials")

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

	err := repository.NewLdapSQL(db).GetConfigForSyncRow(ctx).Scan(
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
// dialLDAP opens a transport connection to the directory (handling ldaps://,
// ldap:// + StartTLS, and bare host:port) WITHOUT binding. Callers bind either
// the service account (connectLDAP) or an end user (authenticateViaLDAP).
func dialLDAP(config *LDAPConfig) (*ldap.Conn, error) {
	if config.ServerURL == "" {
		return nil, fmt.Errorf("LDAP server URL is not configured")
	}

	// #nosec G402 -- bound to the admin-configured LDAPConfig.SkipTLSVerify; verification stays on unless the operator explicitly enables skip for a self-signed directory server
	tlsConfig := &tls.Config{
		InsecureSkipVerify: config.SkipTLSVerify,
	}

	var conn *ldap.Conn
	var err error

	// Parse host:port from URL, then dial via DialURL with the resolved scheme
	serverURL := strings.TrimSpace(config.ServerURL)

	switch {
	case strings.HasPrefix(serverURL, "ldaps://"):
		host := strings.TrimPrefix(serverURL, "ldaps://")
		host = strings.TrimRight(host, "/")
		if !strings.Contains(host, ":") {
			host += ":636"
		}
		conn, err = ldap.DialURL("ldaps://"+host, ldap.DialWithTLSConfig(tlsConfig))
		if err != nil {
			return nil, fmt.Errorf("failed to connect to LDAPS %s: %w", host, err)
		}
	case strings.HasPrefix(serverURL, "ldap://"):
		host := strings.TrimPrefix(serverURL, "ldap://")
		host = strings.TrimRight(host, "/")
		if !strings.Contains(host, ":") {
			host += ":389"
		}
		conn, err = ldap.DialURL("ldap://" + host)
		if err != nil {
			return nil, fmt.Errorf("failed to connect to LDAP %s: %w", host, err)
		}
		if config.UseTLS {
			if err := conn.StartTLS(tlsConfig); err != nil {
				_ = conn.Close()
				return nil, fmt.Errorf("StartTLS failed: %w", err)
			}
		}
	default:
		// Treat as plain host:port
		host := strings.TrimRight(serverURL, "/")
		if !strings.Contains(host, ":") {
			host += ":389"
		}
		conn, err = ldap.DialURL("ldap://" + host)
		if err != nil {
			return nil, fmt.Errorf("failed to connect to LDAP %s: %w", host, err)
		}
		// "Use TLS" applies here as for ldap:// -- without it the bind and
		// every user's login password crossed the network in cleartext.
		if config.UseTLS {
			if err := conn.StartTLS(tlsConfig); err != nil {
				_ = conn.Close()
				return nil, fmt.Errorf("StartTLS failed: %w", err)
			}
		}
	}

	return conn, nil
}

// connectLDAP dials and binds the service account, ready for searches.
func connectLDAP(config *LDAPConfig) (*ldap.Conn, error) {
	conn, err := dialLDAP(config)
	if err != nil {
		return nil, err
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

	// Paged: Active Directory returns at most 1000 entries per search and
	// fails a larger unpaged one, which failed the whole sync.
	result, err := conn.SearchWithPaging(searchRequest, ldapSyncPageSize)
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
	if !ldapSyncActive.CompareAndSwap(false, true) {
		return nil, errLDAPSyncRunning
	}
	defer ldapSyncActive.Store(false)

	db := g.connectionPool.GetDB()

	// Mark sync as running for the console, and clear it on EVERY exit,
	// including the early ones below. The clear must not depend on ctx: a
	// cancelled ctx would leave the column set.
	adminRepo := repository.NewAdminConfigSQL(db)
	_ = adminRepo.SetLDAPSyncRunning(ctx, true)
	defer func() {
		clearCtx, cancel := context.WithTimeout(context.WithoutCancel(ctx), 10*time.Second)
		defer cancel()
		_ = adminRepo.SetLDAPSyncRunning(clearCtx, false)
	}()

	config, err := loadLDAPConfig(ctx, g)
	if err != nil {
		err = fmt.Errorf("failed to load LDAP config: %w", err)
		updateSyncStatus(ctx, db, "", err.Error())
		return nil, err
	}

	if !config.Enabled {
		err := fmt.Errorf("LDAP sync is not enabled")
		updateSyncStatus(ctx, db, "", err.Error())
		return nil, err
	}

	conn, err := connectLDAP(config)
	if err != nil {
		updateSyncStatus(ctx, db, "", err.Error())
		return nil, err
	}
	defer func() { _ = conn.Close() }()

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
		err := repository.NewLdapSQL(db).GetUserForSyncRow(ctx, email).
			Scan(&existingID, &existingLDAPSource, &existingIsActive, &existingRole, &existingRoleOverride)

		switch {
		case err == sql.ErrNoRows:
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
			userRepo := repository.NewUserSQL(db)
			for {
				count, _ := userRepo.CountByID(ctx, userID)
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

			err = repository.NewLdapSQL(db).InsertLDAPUser(ctx, userID, email, string(hashedPassword), role, firstName, lastName, lu.DN)
			if err != nil {
				result.Errors = append(result.Errors, fmt.Sprintf("failed to create user %s: %v", email, err))
				continue
			}
			result.Created++
			logger.Info("[LDAP] Created user: %s (role=%s, dn=%s)", email, role, lu.DN)

		case err != nil:
			result.Errors = append(result.Errors, fmt.Sprintf("failed to query user %s: %v", email, err))
			continue
		case existingLDAPSource:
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
			err = repository.NewLdapSQL(db).UpdateLDAPUser(ctx, firstName, lu.LastName, updateRole, lu.DN, existingID)
			if err != nil {
				result.Errors = append(result.Errors, fmt.Sprintf("failed to update user %s: %v", email, err))
				continue
			}
			result.Updated++
		default:
			// User exists but is NOT ldap_source (local/OAuth user)
			// Add LDAP as additional auth method without changing role or other data
			err = repository.NewLdapSQL(db).AddLDAPAuthToUser(ctx, lu.DN, existingID)
			if err != nil {
				result.Errors = append(result.Errors, fmt.Sprintf("failed to add LDAP to user %s: %v", email, err))
				continue
			}
			result.Updated++
			logger.Info("[LDAP] Added LDAP auth to existing user: %s (dn=%s)", email, lu.DN)
		}
	}

	// Deactivate LDAP users that were not seen in this sync
	lr := repository.NewLdapSQL(db)
	if len(seenEmails) > 0 {
		emailList := make([]string, 0, len(seenEmails))
		for email := range seenEmails {
			emailList = append(emailList, email)
		}

		rows, err := lr.DeactivateLDAPUsersNotIn(ctx, emailList)
		if err != nil {
			logger.Info("[LDAP] Warning: Failed to deactivate removed LDAP users: %v", err)
		} else if rows > 0 {
			result.Deactivated = int(rows)
			logger.Info("[LDAP] Deactivated %d LDAP users no longer in directory", rows)
			// Their sessions, VPN devices and web access must stop too.
			if n, err := lr.RevokeSessionsOfInactiveUsers(ctx); err != nil {
				logger.Warning("[LDAP] Failed to revoke sessions of deactivated users: %v", err)
			} else if n > 0 {
				logger.Info("[LDAP] Revoked %d sessions of deactivated users", n)
			}
			if !testing.Testing() {
				g.resyncUserAccess()
			}
		}
	} else {
		// The directory returned no users at all. That is far more often a
		// wrong base or group DN than an empty directory, and deactivating
		// every LDAP user (admins included) would lock everyone out. Refuse
		// and report it; an admin can deactivate users by hand.
		msg := "directory returned no users; no LDAP user was deactivated (check base DN and group filter)"
		logger.Warning("[LDAP] %s", msg)
		result.Errors = append(result.Errors, msg)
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
	_ = repository.NewLdapSQL(db).UpdateSyncStatus(ctx, resultText, errorText)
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
	defer func() { _ = conn.Close() }()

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
	// The test asks for 5 entries; a directory with more answers "size limit
	// exceeded", which is a successful connection, not a failure.
	if err != nil && result != nil && (errors.Is(err, ldap.ErrSizeLimitExceeded) ||
		ldap.IsErrorWithCode(err, ldap.LDAPResultSizeLimitExceeded)) {
		err = nil
	}
	if err != nil {
		return 0, fmt.Errorf("LDAP search failed: %w", err)
	}

	return len(result.Entries), nil
}

// ldapSyncPageSize is the paged-results page size of the user sync (below
// Active Directory's default MaxPageSize of 1000).
const ldapSyncPageSize = 500

// authenticateViaLDAP authenticates a user against LDAP using their email and password
func authenticateViaLDAP(ctx context.Context, g *Gateway, email, password string) error {
	config, err := loadLDAPConfig(ctx, g)
	if err != nil {
		return fmt.Errorf("failed to load LDAP config: %w", err)
	}

	if !config.Enabled {
		return fmt.Errorf("LDAP authentication is not enabled")
	}

	// Step 1: connect with the service account ONLY to resolve the user's DN.
	conn, err := connectLDAP(config)
	if err != nil {
		return fmt.Errorf("failed to connect to LDAP: %w", err)
	}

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
		_ = conn.Close()
		return fmt.Errorf("LDAP user search failed: %w", err)
	}
	if len(result.Entries) == 0 {
		_ = conn.Close()
		return fmt.Errorf("user not found in LDAP directory (searched %s=%s under %s)", config.EmailAttr, email, config.BaseDN)
	}
	userDN := result.Entries[0].DN
	_ = conn.Close() // release the service-account connection before the user bind

	// Step 2: bind the user on a FRESH connection. Re-binding the
	// service-account connection is rejected by some directories; a clean
	// connection per credential check is the robust pattern.
	userConn, err := dialLDAP(config)
	if err != nil {
		return fmt.Errorf("failed to open LDAP connection for user bind: %w", err)
	}
	defer func() { _ = userConn.Close() }()

	if err := userConn.Bind(userDN, password); err != nil {
		return mapLDAPBindError(userDN, err)
	}
	return nil
}

// mapLDAPBindError turns a raw LDAP bind failure into a readable reason. Active
// Directory packs the real cause into a "data <hex>" sub-code in the diagnostic
// message of an Invalid-Credentials (49) result; surfacing it distinguishes a
// wrong password from a disabled / expired / must-change-password account.
func mapLDAPBindError(userDN string, err error) error {
	msg := err.Error()
	adCodes := []struct{ code, reason string }{
		{"data 52e", "invalid password"},
		{"data 525", "user not found"},
		{"data 530", "not permitted to log on at this time"},
		{"data 531", "not permitted to log on from this host"},
		{"data 532", "password expired"},
		{"data 533", "account disabled"},
		{"data 701", "account expired"},
		{"data 773", "user must reset their password (must-change-password is set)"},
		{"data 775", "account locked out"},
	}
	for _, c := range adCodes {
		if strings.Contains(msg, c.code) {
			// A genuine wrong-password (52e) is wrapped so the caller can count it
			// toward lockout; disabled/expired/locked/etc. are NOT wrapped.
			if c.code == "data 52e" {
				return fmt.Errorf("LDAP bind for %s rejected: %s (%s): %w", userDN, c.reason, c.code, errLDAPInvalidCredentials)
			}
			return fmt.Errorf("LDAP bind for %s rejected: %s (%s)", userDN, c.reason, c.code)
		}
	}
	return fmt.Errorf("LDAP bind for %s failed: %w", userDN, err)
}

// runScheduledLDAPSync checks if it is time to run an LDAP sync and executes it
func runScheduledLDAPSync(g *Gateway) {
	config, err := loadLDAPConfig(context.Background(), g)
	if err != nil {
		logger.Info("[LDAP] Failed to load config for scheduled sync: %v", err)
		return
	}

	// The in-process guard decides whether a sync runs; the sync_running
	// column may be left over from an aborted run. An interval of 0 means
	// automatic sync is off (the console's Auto-Sync switch); it used to mean
	// a sync on every one-minute tick.
	if !config.Enabled || config.SyncIntervalHours <= 0 || ldapSyncActive.Load() {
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
