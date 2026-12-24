package main

import (
	"context"
	"crypto/rand"
	"database/sql"
	"encoding/hex"
	"fmt"
	"time"

	"github.com/hoep/privycs/internal/gateway/repository"
	"github.com/hoep/privycs/internal/gateway/services"
	"github.com/hoep/privycs/pkg/logger"

	"github.com/golang-jwt/jwt/v4"
	"github.com/lib/pq"
)

// EnrollmentToken represents a time-limited agent enrollment token
type EnrollmentToken struct {
	ID int `json:"id"`
	// Token is returned once, by the create call. Lists carry TokenHint.
	Token       string     `json:"token,omitempty"`
	TokenHint   string     `json:"token_hint,omitempty"`
	Label       string     `json:"label"`
	CreatedBy   *int       `json:"created_by,omitempty"`
	Location    string     `json:"location,omitempty"`
	AgentTags   []string   `json:"agent_tags"`
	ExpiresAt   time.Time  `json:"expires_at"`
	UsedAt      *time.Time `json:"used_at,omitempty"`
	UsedByAgent string     `json:"used_by_agent_id,omitempty"`
	UsedFromIP  string     `json:"used_from_ip,omitempty"`
	MaxUses     int        `json:"max_uses"`
	UseCount    int        `json:"use_count"`
	IsRevoked   bool       `json:"is_revoked"`
	CreatedAt   time.Time  `json:"created_at"`
	// storedToken is the stored form (digest, or plaintext on rows an old
	// install.sh wrote); used only to check a token a caller presents.
	storedToken string
}

// AgentEnrollmentResult is returned after successful enrollment
type AgentEnrollmentResult struct {
	AgentID  string `json:"agent_id"`
	JWTToken string `json:"jwt_token"`
	Location string `json:"location"`
	ServerID string `json:"server_id"`
}

// AgentCredential stores per-agent JWT secrets
type AgentCredential struct {
	ID           int        `json:"id"`
	AgentID      string     `json:"agent_id"`
	JWTSecret    string     `json:"-"`
	IssuedAt     time.Time  `json:"issued_at"`
	LastUsedAt   *time.Time `json:"last_used_at,omitempty"`
	RotatedAt    *time.Time `json:"rotated_at,omitempty"`
	IsRevoked    bool       `json:"is_revoked"`
	RevokeReason string     `json:"revoke_reason,omitempty"`
}

// AgentJWTClaims are the JWT claims for agent authentication
type AgentJWTClaims struct {
	AgentID  string `json:"agent_id"`
	Location string `json:"location,omitempty"`
	jwt.RegisteredClaims
}

// EnrollmentService manages enrollment tokens and agent credentials
type EnrollmentService struct {
	db *sql.DB
	// km seals and opens the per-agent JWT secrets (credential_secret_storage.go).
	km *AgentKeyManager
}

// NewEnrollmentService creates a new enrollment service
func NewEnrollmentService(db *sql.DB) *EnrollmentService {
	return &EnrollmentService{db: db}
}

// enrollmentService returns the enrollment service with the master key that
// seals agent secrets.
func (g *Gateway) enrollmentService() *EnrollmentService {
	svc := NewEnrollmentService(g.dbManager.GetDB())
	svc.km = g.agentKeyManager
	return svc
}

// GenerateEnrollmentToken creates a new time-limited enrollment token
func (s *EnrollmentService) GenerateEnrollmentToken(ctx context.Context, label, location string, expiryHours int, maxUses int, createdBy *int, tags []string) (*EnrollmentToken, error) {
	tokenBytes := make([]byte, 32)
	if _, err := rand.Read(tokenBytes); err != nil {
		return nil, fmt.Errorf("failed to generate secure token: %w", err)
	}
	token := hex.EncodeToString(tokenBytes)

	if expiryHours <= 0 {
		expiryHours = 24
	}
	if maxUses <= 0 {
		maxUses = 1
	}
	if tags == nil {
		tags = []string{}
	}

	expiresAt := time.Now().Add(time.Duration(expiryHours) * time.Hour)

	var id int
	var createdAt time.Time
	err := s.db.QueryRowContext(ctx, `
		INSERT INTO agent_enrollment_tokens (token, token_hint, label, created_by, location, agent_tags, expires_at, max_uses)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8)
		RETURNING id, created_at
	`, hashEnrollmentToken(token), enrollmentTokenHint(token), label, createdBy, location, pq.Array(tags), expiresAt, maxUses).Scan(&id, &createdAt)
	if err != nil {
		return nil, fmt.Errorf("failed to create enrollment token: %w", err)
	}

	logger.Info("Enrollment token created: id=%d label=%q expires=%s max_uses=%d", id, label, expiresAt.Format(time.RFC3339), maxUses)

	return &EnrollmentToken{
		ID:        id,
		Token:     token,
		Label:     label,
		CreatedBy: createdBy,
		Location:  location,
		AgentTags: tags,
		ExpiresAt: expiresAt,
		MaxUses:   maxUses,
		UseCount:  0,
		IsRevoked: false,
		CreatedAt: createdAt,
	}, nil
}

// ListEnrollmentTokens returns all enrollment tokens
func (s *EnrollmentService) ListEnrollmentTokens(ctx context.Context) ([]EnrollmentToken, error) {
	rows, err := s.db.QueryContext(ctx, `
		SELECT id, token, COALESCE(token_hint, ''), label, created_by, location, agent_tags,
		       expires_at, used_at, used_by_agent_id, used_from_ip,
		       max_uses, use_count, is_revoked, created_at
		FROM agent_enrollment_tokens
		ORDER BY created_at DESC
	`)
	if err != nil {
		return nil, fmt.Errorf("failed to list enrollment tokens: %w", err)
	}
	defer rows.Close()

	var tokens []EnrollmentToken
	for rows.Next() {
		var t EnrollmentToken
		var createdBy sql.NullInt64
		var usedAt sql.NullTime
		var usedByAgent, usedFromIP, location sql.NullString
		var tags []string
		var hint string

		err := rows.Scan(
			&t.ID, &t.Token, &hint, &t.Label, &createdBy, &location, pq.Array(&tags),
			&t.ExpiresAt, &usedAt, &usedByAgent, &usedFromIP,
			&t.MaxUses, &t.UseCount, &t.IsRevoked, &t.CreatedAt,
		)
		if err != nil {
			logger.Error("Failed to scan enrollment token row: %v", err)
			continue
		}

		if createdBy.Valid {
			v := int(createdBy.Int64)
			t.CreatedBy = &v
		}
		if location.Valid {
			t.Location = location.String
		}
		if usedAt.Valid {
			t.UsedAt = &usedAt.Time
		}
		if usedByAgent.Valid {
			t.UsedByAgent = usedByAgent.String
		}
		if usedFromIP.Valid {
			t.UsedFromIP = usedFromIP.String
		}
		if tags != nil {
			t.AgentTags = tags
		} else {
			t.AgentTags = []string{}
		}
		// Token holds the stored form (a digest); callers get the hint only.
		t.TokenHint = storedTokenHint(t.Token, hint)
		t.Token = ""

		tokens = append(tokens, t)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("failed to list enrollment tokens: %w", err)
	}

	if tokens == nil {
		tokens = []EnrollmentToken{}
	}
	return tokens, nil
}

// GetEnrollmentToken returns a single token by ID
func (s *EnrollmentService) GetEnrollmentToken(ctx context.Context, id int) (*EnrollmentToken, error) {
	var t EnrollmentToken
	var createdBy sql.NullInt64
	var usedAt sql.NullTime
	var usedByAgent, usedFromIP, location sql.NullString
	var tags []string
	var hint string

	err := s.db.QueryRowContext(ctx, `
		SELECT id, token, COALESCE(token_hint, ''), label, created_by, location, agent_tags,
		       expires_at, used_at, used_by_agent_id, used_from_ip,
		       max_uses, use_count, is_revoked, created_at
		FROM agent_enrollment_tokens
		WHERE id = $1
	`, id).Scan(
		&t.ID, &t.Token, &hint, &t.Label, &createdBy, &location, pq.Array(&tags),
		&t.ExpiresAt, &usedAt, &usedByAgent, &usedFromIP,
		&t.MaxUses, &t.UseCount, &t.IsRevoked, &t.CreatedAt,
	)
	if err != nil {
		if err == sql.ErrNoRows {
			return nil, fmt.Errorf("enrollment token not found")
		}
		return nil, fmt.Errorf("failed to get enrollment token: %w", err)
	}

	if createdBy.Valid {
		v := int(createdBy.Int64)
		t.CreatedBy = &v
	}
	if location.Valid {
		t.Location = location.String
	}
	if usedAt.Valid {
		t.UsedAt = &usedAt.Time
	}
	if usedByAgent.Valid {
		t.UsedByAgent = usedByAgent.String
	}
	if usedFromIP.Valid {
		t.UsedFromIP = usedFromIP.String
	}
	if tags != nil {
		t.AgentTags = tags
	} else {
		t.AgentTags = []string{}
	}
	t.storedToken = t.Token
	t.TokenHint = storedTokenHint(t.Token, hint)
	t.Token = ""

	return &t, nil
}

// RevokeEnrollmentToken revokes a token by ID
func (s *EnrollmentService) RevokeEnrollmentToken(ctx context.Context, id int) error {
	result, err := s.db.ExecContext(ctx, `
		UPDATE agent_enrollment_tokens SET is_revoked = true WHERE id = $1 AND is_revoked = false
	`, id)
	if err != nil {
		return fmt.Errorf("failed to revoke enrollment token: %w", err)
	}

	rows, _ := result.RowsAffected()
	if rows == 0 {
		return fmt.Errorf("token not found or already revoked")
	}

	logger.Info("Enrollment token revoked: id=%d", id)
	return nil
}

// DeleteEnrollmentToken permanently removes a token from the database
// Only allows deletion of revoked, expired, or fully-used tokens
func (s *EnrollmentService) DeleteEnrollmentToken(ctx context.Context, id int) error {
	result, err := s.db.ExecContext(ctx, `
		DELETE FROM agent_enrollment_tokens
		WHERE id = $1 AND (is_revoked = true OR expires_at < NOW() OR use_count >= max_uses)
	`, id)
	if err != nil {
		return fmt.Errorf("failed to delete enrollment token: %w", err)
	}

	rows, _ := result.RowsAffected()
	if rows == 0 {
		return fmt.Errorf("token not found or still active (revoke first)")
	}

	logger.Info("Enrollment token permanently deleted: id=%d", id)
	return nil
}

// ValidateAndConsume validates an enrollment token and creates agent records
func (s *EnrollmentService) ValidateAndConsume(ctx context.Context, tokenStr, agentID, hostname, remoteIP, osInfo, arch, version, wgPubKey string) (*AgentEnrollmentResult, error) {
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return nil, fmt.Errorf("failed to start transaction: %w", err)
	}
	defer tx.Rollback()

	// Lock and validate the token
	var tokenID int
	var location sql.NullString
	var maxUses, useCount int
	var expiresAt time.Time
	var isRevoked bool
	var usedAt sql.NullTime

	err = tx.QueryRowContext(ctx, `
		SELECT id, location, max_uses, use_count, expires_at, is_revoked, used_at
		FROM agent_enrollment_tokens
		WHERE `+enrollmentTokenMatchSQL+`
		FOR UPDATE
	`, hashEnrollmentToken(tokenStr), tokenStr).Scan(&tokenID, &location, &maxUses, &useCount, &expiresAt, &isRevoked, &usedAt)
	if err != nil {
		if err == sql.ErrNoRows {
			return nil, fmt.Errorf("invalid enrollment token")
		}
		return nil, fmt.Errorf("failed to validate token: %w", err)
	}

	if isRevoked {
		return nil, fmt.Errorf("enrollment token has been revoked")
	}
	if time.Now().After(expiresAt) {
		return nil, fmt.Errorf("enrollment token has expired")
	}
	if useCount >= maxUses {
		return nil, fmt.Errorf("enrollment token has reached maximum uses")
	}

	// Derive agent_id from hostname if not provided
	if agentID == "" {
		agentID = "agent-" + services.SanitizeAgentID(hostname)
	}

	// The agent id comes from the hostname the enrolling host sends, so any
	// valid token could claim an existing site: the upserts below replace its
	// credentials, lock the real agent out and hand its configuration to the
	// new host. A site that was active recently is refused; re-enrolling a
	// host that has been offline for a while (a reinstall) still works.
	var recentlyActive bool
	if err := tx.QueryRowContext(ctx, `
		SELECT EXISTS (
			SELECT 1 FROM agent_configurations ac
			JOIN agent_credentials cr ON cr.agent_id = ac.agent_id AND cr.is_revoked = false
			WHERE ac.agent_id = $1 AND ac.last_seen > NOW() - INTERVAL '10 minutes'
		)`, agentID).Scan(&recentlyActive); err != nil {
		return nil, fmt.Errorf("failed to check for an existing site: %w", err)
	}
	if recentlyActive {
		return nil, fmt.Errorf("a site named %s is active; give this host another hostname, or remove that site first", agentID)
	}

	agentLocation := ""
	if location.Valid {
		agentLocation = location.String
	}

	// Consume the token (increment use_count, set used_at on first use)
	if useCount == 0 {
		_, err = tx.ExecContext(ctx, `
			UPDATE agent_enrollment_tokens
			SET use_count = use_count + 1, used_at = NOW(), used_by_agent_id = $2, used_from_ip = $3
			WHERE id = $1
		`, tokenID, agentID, remoteIP)
	} else {
		_, err = tx.ExecContext(ctx, `
			UPDATE agent_enrollment_tokens
			SET use_count = use_count + 1
			WHERE id = $1
		`, tokenID)
	}
	if err != nil {
		return nil, fmt.Errorf("failed to consume enrollment token: %w", err)
	}

	// Create agent_configurations entry (upsert in case of re-enrollment)
	_, err = tx.ExecContext(ctx, `
		INSERT INTO agent_configurations (agent_id, agent_hostname, location, agent_version, last_seen)
		VALUES ($1, $2, $3, $4, NOW())
		ON CONFLICT (agent_id) DO UPDATE SET
			agent_hostname = EXCLUDED.agent_hostname,
			location = EXCLUDED.location,
			agent_version = EXCLUDED.agent_version,
			last_seen = NOW()
	`, agentID, hostname, agentLocation, version)
	if err != nil {
		return nil, fmt.Errorf("failed to create agent configuration: %w", err)
	}

	// Generate per-agent JWT secret
	secretBytes := make([]byte, 64)
	if _, err := rand.Read(secretBytes); err != nil {
		return nil, fmt.Errorf("failed to generate agent JWT secret: %w", err)
	}
	jwtSecret := hex.EncodeToString(secretBytes)
	sealedSecret, err := sealCredentialSecret(s.km, jwtSecret)
	if err != nil {
		return nil, fmt.Errorf("failed to seal agent JWT secret: %w", err)
	}

	// Create or update agent_credentials
	_, err = tx.ExecContext(ctx, `
		INSERT INTO agent_credentials (agent_id, jwt_secret)
		VALUES ($1, $2)
		ON CONFLICT (agent_id) DO UPDATE SET
			jwt_secret = EXCLUDED.jwt_secret,
			rotated_at = NOW(),
			is_revoked = false,
			revoke_reason = NULL
	`, agentID, sealedSecret)
	if err != nil {
		return nil, fmt.Errorf("failed to create agent credentials: %w", err)
	}

	if err := tx.Commit(); err != nil {
		return nil, fmt.Errorf("failed to commit enrollment: %w", err)
	}

	// Issue JWT for the agent
	jwtToken, err := s.issueAgentJWT(agentID, agentLocation, jwtSecret)
	if err != nil {
		return nil, fmt.Errorf("failed to issue agent JWT: %w", err)
	}

	logger.Info("Agent enrolled successfully: agent_id=%s hostname=%s location=%s from_ip=%s", agentID, hostname, agentLocation, remoteIP)

	return &AgentEnrollmentResult{
		AgentID:  agentID,
		JWTToken: jwtToken,
		Location: agentLocation,
		ServerID: agentID,
	}, nil
}

// IssueAgentJWT creates a signed JWT for the given agent using its per-agent secret
func (s *EnrollmentService) IssueAgentJWT(ctx context.Context, agentID string) (string, error) {
	var storedSecret string
	var isRevoked bool
	err := s.db.QueryRowContext(ctx, `
		SELECT jwt_secret, is_revoked FROM agent_credentials WHERE agent_id = $1
	`, agentID).Scan(&storedSecret, &isRevoked)
	if err != nil {
		if err == sql.ErrNoRows {
			return "", fmt.Errorf("no credentials found for agent %s", agentID)
		}
		return "", fmt.Errorf("failed to load agent credentials: %w", err)
	}
	if isRevoked {
		return "", fmt.Errorf("agent credentials have been revoked")
	}
	jwtSecret, err := openCredentialSecret(s.km, storedSecret)
	if err != nil {
		return "", fmt.Errorf("failed to open agent credentials: %w", err)
	}

	// Update last_used_at
	_ = repository.NewAgentSQL(s.db).TouchCredentialLastUsed(ctx, agentID)

	var location string
	_ = s.db.QueryRowContext(ctx, `SELECT COALESCE(location, '') FROM agent_configurations WHERE agent_id = $1`, agentID).Scan(&location)

	return s.issueAgentJWT(agentID, location, jwtSecret)
}

// issueAgentJWT creates a JWT signed with the per-agent HMAC secret
func (s *EnrollmentService) issueAgentJWT(agentID, location, jwtSecret string) (string, error) {
	now := time.Now()
	claims := AgentJWTClaims{
		AgentID:  agentID,
		Location: location,
		RegisteredClaims: jwt.RegisteredClaims{
			Subject:   agentID,
			IssuedAt:  jwt.NewNumericDate(now),
			ExpiresAt: jwt.NewNumericDate(now.Add(365 * 24 * time.Hour)), // 1 year expiry
			Issuer:    "privycs-gateway",
		},
	}

	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
	signed, err := token.SignedString([]byte(jwtSecret))
	if err != nil {
		return "", fmt.Errorf("failed to sign agent JWT: %w", err)
	}
	return signed, nil
}

// ValidateAgentJWT verifies an agent JWT and returns the agent ID
func (s *EnrollmentService) ValidateAgentJWT(ctx context.Context, tokenString string) (string, error) {
	// Parse without validation first to extract the agent_id claim
	parser := jwt.NewParser(jwt.WithoutClaimsValidation())
	unverified := &AgentJWTClaims{}
	_, _, err := parser.ParseUnverified(tokenString, unverified)
	if err != nil {
		return "", fmt.Errorf("failed to parse JWT: %w", err)
	}

	agentID := unverified.AgentID
	if agentID == "" {
		agentID = unverified.Subject
	}
	if agentID == "" {
		return "", fmt.Errorf("JWT missing agent_id claim")
	}

	// Fetch the per-agent HMAC secret
	var storedSecret string
	var isRevoked bool
	err = s.db.QueryRowContext(ctx, `
		SELECT jwt_secret, is_revoked FROM agent_credentials WHERE agent_id = $1
	`, agentID).Scan(&storedSecret, &isRevoked)
	if err != nil {
		if err == sql.ErrNoRows {
			return "", fmt.Errorf("no credentials for agent %s", agentID)
		}
		return "", fmt.Errorf("failed to load agent credentials: %w", err)
	}
	if isRevoked {
		return "", fmt.Errorf("agent credentials revoked for %s", agentID)
	}
	jwtSecret, err := openCredentialSecret(s.km, storedSecret)
	if err != nil {
		return "", fmt.Errorf("failed to open agent credentials: %w", err)
	}

	// Now verify the signature with the agent-specific secret
	claims := &AgentJWTClaims{}
	verified, err := jwt.ParseWithClaims(tokenString, claims, func(token *jwt.Token) (interface{}, error) {
		if _, ok := token.Method.(*jwt.SigningMethodHMAC); !ok {
			return nil, fmt.Errorf("unexpected signing method: %v", token.Header["alg"])
		}
		return []byte(jwtSecret), nil
	})
	if err != nil {
		return "", fmt.Errorf("JWT validation failed: %w", err)
	}
	if !verified.Valid {
		return "", fmt.Errorf("invalid JWT token")
	}

	// Update last_used_at
	_ = repository.NewAgentSQL(s.db).TouchCredentialLastUsed(ctx, agentID)

	return agentID, nil
}

// sanitizeAgentID moved to internal/gateway/services.SanitizeAgentID
