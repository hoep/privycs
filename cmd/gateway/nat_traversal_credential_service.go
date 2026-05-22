package main

import (
	"context"
	"crypto/hmac"
	"crypto/rand"
	"crypto/sha1" // #nosec G505 -- HMAC-SHA1 is mandated by STUN/TURN (RFC 5389/8489) for MESSAGE-INTEGRITY
	"encoding/base64"
	"fmt"
	"time"
)

// ============================================================================
// TURN CREDENTIAL SERVICE
// ============================================================================
// Implements RFC 5766 long-term credential mechanism with time-limited usernames.
// Username format: unix_expiry:user_id:agent_id
// Credential: base64(HMAC-SHA1(username, shared_secret))
// ============================================================================

// NATTraversalCredentialService handles TURN credential generation and validation
type NATTraversalCredentialService struct {
	gateway *Gateway
}

// NewNATTraversalCredentialService creates a new credential service
func NewNATTraversalCredentialService(gw *Gateway) *NATTraversalCredentialService {
	return &NATTraversalCredentialService{gateway: gw}
}

// GenerateCredential creates a time-limited TURN credential for a client
func (s *NATTraversalCredentialService) GenerateCredential(ctx context.Context, req *NATTraversalCredentialRequest, userID string) (*NATTraversalCredential, error) {
	cfg, err := s.gateway.GetNATTraversalConfig(ctx)
	if err != nil {
		return nil, fmt.Errorf("failed to get NAT traversal config: %w", err)
	}

	if !cfg.TURNEnabled {
		return nil, fmt.Errorf("TURN relay is not enabled")
	}

	// Ensure shared secret exists
	sharedSecret := cfg.TURNSharedSecret
	if sharedSecret == "" {
		// Generate and store a new shared secret on first use
		sharedSecret, err = s.generateAndStoreSharedSecret(ctx)
		if err != nil {
			return nil, fmt.Errorf("failed to initialize shared secret: %w", err)
		}
	}

	// Build time-limited username: expiry:user_id:agent_id
	ttl := time.Duration(cfg.TURNCredentialTTLSeconds) * time.Second
	expiresAt := time.Now().Add(ttl)
	username := fmt.Sprintf("%d:%s:%s", expiresAt.Unix(), userID, req.AgentID)

	// HMAC-SHA1 credential
	credential := computeTURNCredential(username, sharedSecret)

	cred := &NATTraversalCredential{
		Username:   username,
		Credential: credential,
		UserID:     userID,
		AgentID:    req.AgentID,
		PeerID:     req.PeerID,
		Protocol:   req.Protocol,
		ExpiresAt:  expiresAt,
	}

	// Store in DB for auditing
	if err := s.gateway.CreateNATTraversalCredential(ctx, cred); err != nil {
		return nil, fmt.Errorf("failed to store credential: %w", err)
	}

	return cred, nil
}

// ValidateCredential checks if a TURN username/credential pair is valid
// Used by the TURN server's AuthHandler callback
func (s *NATTraversalCredentialService) ValidateCredential(username, realm string, sharedSecret string) (string, bool) {
	// Parse expiry from username (format: expiry:user_id:agent_id)
	var expiry int64
	if _, err := fmt.Sscanf(username, "%d:", &expiry); err != nil {
		return "", false
	}

	// Check expiry
	if time.Now().Unix() > expiry {
		return "", false
	}

	// Compute expected credential
	expectedKey := computeTURNCredential(username, sharedSecret)
	return expectedKey, true
}

// GetSharedSecret retrieves the current TURN shared secret (for the TURN server auth handler)
func (s *NATTraversalCredentialService) GetSharedSecret(ctx context.Context) (string, error) {
	cfg, err := s.gateway.GetNATTraversalConfig(ctx)
	if err != nil {
		return "", err
	}
	if cfg.TURNSharedSecret == "" {
		return s.generateAndStoreSharedSecret(ctx)
	}
	return cfg.TURNSharedSecret, nil
}

// generateAndStoreSharedSecret creates a cryptographically random shared secret
func (s *NATTraversalCredentialService) generateAndStoreSharedSecret(ctx context.Context) (string, error) {
	secret := make([]byte, 32)
	if _, err := rand.Read(secret); err != nil {
		return "", fmt.Errorf("failed to generate random secret: %w", err)
	}
	encoded := base64.StdEncoding.EncodeToString(secret)

	if err := s.gateway.SetTURNSharedSecret(ctx, encoded); err != nil {
		return "", fmt.Errorf("failed to store shared secret: %w", err)
	}

	return encoded, nil
}

// computeTURNCredential generates HMAC-SHA1 credential per RFC 5766
func computeTURNCredential(username, sharedSecret string) string {
	// RFC 5766 requires HMAC-SHA1 for TURN credential mechanism (not upgradeable)
	mac := hmac.New(sha1.New, []byte(sharedSecret))
	mac.Write([]byte(username))
	return base64.StdEncoding.EncodeToString(mac.Sum(nil))
}
