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
)

// CreateConnectEnrollmentToken creates a new enrollment token for connect clients
func (g *Gateway) CreateConnectEnrollmentToken(ctx context.Context, t *ConnectEnrollmentToken) error {
	// Generate cryptographically random token (32 bytes = 64 hex chars)
	tokenBytes := make([]byte, 32)
	if _, err := rand.Read(tokenBytes); err != nil {
		return fmt.Errorf("failed to generate random token: %w", err)
	}
	t.Token = hex.EncodeToString(tokenBytes)

	db := g.dbManager.GetDB()
	return db.QueryRowContext(ctx, `
		INSERT INTO connect_enrollment_tokens (
			token, label, interface_id, peer_type, tunnel_type,
			server_networks, dns_override, expires_at, max_uses, created_by,
			router_mode, advertised_routes, router_nat, user_id, token_hint
		) VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11, $12, $13, NULLIF($14, ''), $15)
		RETURNING id, created_at
	`, hashEnrollmentToken(t.Token), t.Label, t.InterfaceID, t.PeerType, t.TunnelType,
		t.ServerNetworks, t.DNSOverride, t.ExpiresAt, t.MaxUses, t.CreatedBy,
		t.RouterMode, t.AdvertisedRoutes, t.RouterNAT, t.UserID, enrollmentTokenHint(t.Token),
	).Scan(&t.ID, &t.CreatedAt)
}

// GetConnectEnrollmentTokens returns all tokens for a given interface (or all if interfaceID=0)
func (g *Gateway) GetConnectEnrollmentTokens(ctx context.Context, interfaceID int) ([]ConnectEnrollmentToken, error) {
	db := g.dbManager.GetDB()

	query := `
		SELECT t.id, t.token, t.label, t.interface_id, COALESCE(i.interface_name, ''), t.peer_type,
			   t.tunnel_type, COALESCE(t.server_networks, ''), COALESCE(t.dns_override, ''),
			   t.expires_at, t.max_uses, t.use_count, t.is_revoked, t.created_by, t.created_at,
			   COALESCE(t.router_mode, false), COALESCE(t.advertised_routes, ''), COALESCE(t.router_nat, false),
			   COALESCE(t.user_id, ''), COALESCE(t.token_hint, '')
		FROM connect_enrollment_tokens t
		LEFT JOIN wireguard_interfaces i ON i.id = t.interface_id
	`
	args := []interface{}{}
	if interfaceID > 0 {
		query += " WHERE t.interface_id = $1"
		args = append(args, interfaceID)
	}
	query += " ORDER BY t.created_at DESC"

	rows, err := db.QueryContext(ctx, query, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var tokens []ConnectEnrollmentToken
	for rows.Next() {
		var t ConnectEnrollmentToken
		var hint string
		if err := rows.Scan(&t.ID, &t.Token, &t.Label, &t.InterfaceID, &t.InterfaceName, &t.PeerType,
			&t.TunnelType, &t.ServerNetworks, &t.DNSOverride,
			&t.ExpiresAt, &t.MaxUses, &t.UseCount, &t.IsRevoked, &t.CreatedBy, &t.CreatedAt,
			&t.RouterMode, &t.AdvertisedRoutes, &t.RouterNAT, &t.UserID, &hint); err != nil {
			return nil, err
		}
		// Token holds the stored form (a digest); callers get the hint only.
		t.TokenHint = storedTokenHint(t.Token, hint)
		t.Token = ""
		tokens = append(tokens, t)
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}
	return tokens, nil
}

// RevokeConnectEnrollmentToken revokes a token by ID
func (g *Gateway) RevokeConnectEnrollmentToken(ctx context.Context, id int) error {
	db := g.dbManager.GetDB()
	_, err := db.ExecContext(ctx, `
		UPDATE connect_enrollment_tokens SET is_revoked = TRUE, updated_at = NOW() WHERE id = $1
	`, id)
	return err
}

// DeleteConnectEnrollmentToken permanently deletes a token by ID
func (g *Gateway) DeleteConnectEnrollmentToken(ctx context.Context, id int) error {
	return repository.NewConnectSQL(g.dbManager.GetDB()).DeleteEnrollmentToken(ctx, id)
}

// ValidateAndConsumeConnectToken validates a token and increments use count.
// Returns the token details if valid.
func (g *Gateway) ValidateAndConsumeConnectToken(ctx context.Context, tokenStr string) (*ConnectEnrollmentToken, error) {
	db := g.dbManager.GetDB()

	tx, err := db.BeginTx(ctx, nil)
	if err != nil {
		return nil, fmt.Errorf("failed to begin transaction: %w", err)
	}
	defer tx.Rollback()

	var t ConnectEnrollmentToken
	var serverNetworks, dnsOverride, advertisedRoutes sql.NullString
	err = tx.QueryRowContext(ctx, `
		SELECT t.id, t.label, t.interface_id, COALESCE(i.interface_name, ''), t.peer_type,
			   t.tunnel_type, t.server_networks, t.dns_override,
			   t.expires_at, t.max_uses, t.use_count, t.is_revoked,
			   COALESCE(t.router_mode, false), t.advertised_routes, COALESCE(t.router_nat, false),
			   COALESCE(t.user_id, '')
		FROM connect_enrollment_tokens t
		LEFT JOIN wireguard_interfaces i ON i.id = t.interface_id
		WHERE (t.token = $1 OR (t.token = $2 AND t.token NOT LIKE 'sha256:%'))
		FOR UPDATE OF t
	`, hashEnrollmentToken(tokenStr), tokenStr).Scan(&t.ID, &t.Label, &t.InterfaceID, &t.InterfaceName, &t.PeerType,
		&t.TunnelType, &serverNetworks, &dnsOverride,
		&t.ExpiresAt, &t.MaxUses, &t.UseCount, &t.IsRevoked,
		&t.RouterMode, &advertisedRoutes, &t.RouterNAT, &t.UserID)
	if err != nil {
		if err == sql.ErrNoRows {
			return nil, fmt.Errorf("invalid enrollment token")
		}
		return nil, fmt.Errorf("failed to query token: %w", err)
	}

	t.ServerNetworks = serverNetworks.String
	t.DNSOverride = dnsOverride.String
	t.AdvertisedRoutes = advertisedRoutes.String

	if t.IsRevoked {
		return nil, fmt.Errorf("enrollment token has been revoked")
	}
	if time.Now().After(t.ExpiresAt) {
		return nil, fmt.Errorf("enrollment token has expired")
	}
	if t.MaxUses > 0 && t.UseCount >= t.MaxUses {
		return nil, fmt.Errorf("enrollment token has reached maximum uses")
	}

	// Increment use count
	_, err = tx.ExecContext(ctx, `
		UPDATE connect_enrollment_tokens SET use_count = use_count + 1, updated_at = NOW()
		WHERE id = $1
	`, t.ID)
	if err != nil {
		return nil, fmt.Errorf("failed to consume token: %w", err)
	}

	if err := tx.Commit(); err != nil {
		return nil, fmt.Errorf("failed to commit: %w", err)
	}

	return &t, nil
}

// CreateConnectClientCredential creates JWT credentials for an enrolled connect client
func (g *Gateway) CreateConnectClientCredential(ctx context.Context, peerID int, hostname, os, arch string, tokenID *int) (string, error) {
	// Generate per-client JWT secret
	secretBytes := make([]byte, 64)
	if _, err := rand.Read(secretBytes); err != nil {
		return "", fmt.Errorf("failed to generate JWT secret: %w", err)
	}
	jwtSecret := hex.EncodeToString(secretBytes)
	sealedSecret, err := sealCredentialSecret(g.agentKeyManager, jwtSecret)
	if err != nil {
		return "", fmt.Errorf("failed to seal JWT secret: %w", err)
	}

	db := g.dbManager.GetDB()
	_, err = db.ExecContext(ctx, `
		INSERT INTO connect_client_credentials (peer_id, jwt_secret, hostname, os, arch, enrolled_via)
		VALUES ($1, $2, $3, $4, $5, $6)
		ON CONFLICT (peer_id) DO UPDATE SET
			jwt_secret = EXCLUDED.jwt_secret,
			hostname = EXCLUDED.hostname,
			os = EXCLUDED.os,
			arch = EXCLUDED.arch,
			is_revoked = FALSE,
			last_used_at = NOW()
	`, peerID, sealedSecret, hostname, os, arch, tokenID)
	if err != nil {
		return "", fmt.Errorf("failed to create client credential: %w", err)
	}

	return jwtSecret, nil
}

// ValidateConnectClientJWT validates a connect client JWT and returns the peer ID
func (g *Gateway) ValidateConnectClientJWT(ctx context.Context, tokenString string) (int, error) {
	// Parse without validation to extract peer_id
	peerID, err := services.ExtractPeerIDFromJWT(tokenString)
	if err != nil {
		return 0, err
	}

	db := g.dbManager.GetDB()
	var storedSecret string
	var isRevoked bool
	err = db.QueryRowContext(ctx, `
		SELECT jwt_secret, is_revoked FROM connect_client_credentials WHERE peer_id = $1
	`, peerID).Scan(&storedSecret, &isRevoked)
	if err != nil {
		return 0, fmt.Errorf("no credentials for peer %d", peerID)
	}
	if isRevoked {
		return 0, fmt.Errorf("client credentials revoked")
	}
	jwtSecret, err := openCredentialSecret(g.agentKeyManager, storedSecret)
	if err != nil {
		return 0, fmt.Errorf("client credentials unreadable: %w", err)
	}

	// Verify JWT signature
	if err := services.VerifyConnectJWT(tokenString, jwtSecret); err != nil {
		return 0, err
	}

	// Update last_used_at
	_ = repository.NewConnectSQL(db).TouchClientCredentialLastUsed(ctx, peerID)

	return peerID, nil
}
