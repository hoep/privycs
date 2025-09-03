package dto

import (
	"net"
	"time"

	"github.com/hoep/privycs/internal/api-gateway/domain/entities"
)

// CreateTokenRequest represents a request to create a new token
type CreateTokenRequest struct {
	Type        entities.TokenType `json:"type" validate:"required,oneof=access refresh api session"`
	UserID      string             `json:"user_id" validate:"required,min=1,max=255"`
	Duration    time.Duration      `json:"duration" validate:"required,min=1m,max=24h"`
	SessionID   string             `json:"session_id,omitempty" validate:"max=255"`
	DeviceID    string             `json:"device_id,omitempty" validate:"max=255"`
	IPAddress   net.IP             `json:"ip_address,omitempty"`
	UserAgent   string             `json:"user_agent,omitempty" validate:"max=512"`
	Fingerprint string             `json:"fingerprint,omitempty" validate:"max=255"`
	Roles       []string           `json:"roles,omitempty"`
	Permissions []string           `json:"permissions,omitempty"`
	Email       string             `json:"email,omitempty" validate:"omitempty,email"`
}

// UpdateTokenRequest represents a request to update an existing token
type UpdateTokenRequest struct {
	ID          entities.TokenID `json:"id" validate:"required"`
	SessionID   *string          `json:"session_id,omitempty"`
	DeviceID    *string          `json:"device_id,omitempty"`
	IPAddress   *net.IP          `json:"ip_address,omitempty"`
	UserAgent   *string          `json:"user_agent,omitempty" validate:"omitempty,max=512"`
	Fingerprint *string          `json:"fingerprint,omitempty" validate:"omitempty,max=255"`
	Roles       []string         `json:"roles,omitempty"`
	Permissions []string         `json:"permissions,omitempty"`
	Email       *string          `json:"email,omitempty" validate:"omitempty,email"`
}

// TokenResponse represents a token in API responses
type TokenResponse struct {
	ID           entities.TokenID     `json:"id"`
	Type         entities.TokenType   `json:"type"`
	JWT          string               `json:"jwt,omitempty"`
	Expiry       time.Time            `json:"expiry"`
	IssuedAt     time.Time            `json:"issued_at"`
	NotBefore    time.Time            `json:"not_before"`
	Status       entities.TokenStatus `json:"status"`
	Revoked      bool                 `json:"revoked"`
	RevokedAt    *time.Time           `json:"revoked_at,omitempty"`
	RevokeReason string               `json:"revoke_reason,omitempty"`
	UserID       string               `json:"user_id"`
	SessionID    string               `json:"session_id,omitempty"`
	DeviceID     string               `json:"device_id,omitempty"`
	IPAddress    net.IP               `json:"ip_address,omitempty"`
	UserAgent    string               `json:"user_agent,omitempty"`
	Fingerprint  string               `json:"fingerprint,omitempty"`
	RefreshCount int                  `json:"refresh_count"`
	LastUsed     time.Time            `json:"last_used"`
	UsageCount   int64                `json:"usage_count"`
	CreatedAt    time.Time            `json:"created_at"`
	UpdatedAt    time.Time            `json:"updated_at"`
	Claims       *TokenClaimsResponse `json:"claims,omitempty"`
}

// TokenClaimsResponse represents token claims in API responses
type TokenClaimsResponse struct {
	Subject     string    `json:"subject"`
	IssuedAt    time.Time `json:"issued_at"`
	ExpiresAt   time.Time `json:"expires_at"`
	NotBefore   time.Time `json:"not_before"`
	Issuer      string    `json:"issuer"`
	Audience    []string  `json:"audience"`
	UserID      string    `json:"user_id"`
	Email       string    `json:"email,omitempty"`
	Roles       []string  `json:"roles,omitempty"`
	Permissions []string  `json:"permissions,omitempty"`
	SessionID   string    `json:"session_id,omitempty"`
	DeviceID    string    `json:"device_id,omitempty"`
	TokenType   string    `json:"token_type"`
	Fingerprint string    `json:"fingerprint,omitempty"`
	IPAddress   string    `json:"ip_address,omitempty"`
	Nonce       string    `json:"nonce,omitempty"`
}

// TokenValidationRequest represents a request to validate a token
type TokenValidationRequest struct {
	JWT         string `json:"jwt" validate:"required"`
	TokenType   string `json:"token_type,omitempty" validate:"omitempty,oneof=access refresh api session"`
	IPAddress   net.IP `json:"ip_address,omitempty"`
	UserAgent   string `json:"user_agent,omitempty"`
	Fingerprint string `json:"fingerprint,omitempty"`
}

// TokenValidationResponse represents the result of token validation
type TokenValidationResponse struct {
	Valid       bool                 `json:"valid"`
	Token       *TokenResponse       `json:"token,omitempty"`
	Claims      *TokenClaimsResponse `json:"claims,omitempty"`
	Reason      string               `json:"reason,omitempty"`
	ExpiresIn   time.Duration        `json:"expires_in,omitempty"`
	Permissions []string             `json:"permissions,omitempty"`
	Roles       []string             `json:"roles,omitempty"`
}

// TokenRefreshRequest represents a request to refresh a token
type TokenRefreshRequest struct {
	RefreshToken string        `json:"refresh_token" validate:"required"`
	Duration     time.Duration `json:"duration" validate:"omitempty,min=1m,max=24h"`
	IPAddress    net.IP        `json:"ip_address,omitempty"`
	UserAgent    string        `json:"user_agent,omitempty"`
	Fingerprint  string        `json:"fingerprint,omitempty"`
}

// TokenRefreshResponse represents the result of token refresh
type TokenRefreshResponse struct {
	AccessToken  *TokenResponse `json:"access_token"`
	RefreshToken *TokenResponse `json:"refresh_token,omitempty"`
	ExpiresIn    time.Duration  `json:"expires_in"`
}

// TokenRevokeRequest represents a request to revoke tokens
type TokenRevokeRequest struct {
	TokenID   *entities.TokenID `json:"token_id,omitempty"`
	JWT       *string           `json:"jwt,omitempty"`
	UserID    *string           `json:"user_id,omitempty"`
	SessionID *string           `json:"session_id,omitempty"`
	Reason    string            `json:"reason" validate:"required,min=1,max=500"`
}

// TokenRevokeResponse represents the result of token revocation
type TokenRevokeResponse struct {
	Success      bool   `json:"success"`
	RevokedCount int64  `json:"revoked_count"`
	Reason       string `json:"reason,omitempty"`
}

// TokenListRequest represents a request to list tokens with filtering
type TokenListRequest struct {
	UserID    string               `json:"user_id,omitempty"`
	SessionID string               `json:"session_id,omitempty"`
	DeviceID  string               `json:"device_id,omitempty"`
	Type      entities.TokenType   `json:"type,omitempty" validate:"omitempty,oneof=access refresh api session"`
	Status    entities.TokenStatus `json:"status,omitempty" validate:"omitempty,oneof=active revoked expired invalid"`
	Revoked   *bool                `json:"revoked,omitempty"`
	Limit     int                  `json:"limit" validate:"min=1,max=1000"`
	Offset    int                  `json:"offset" validate:"min=0"`
	SortBy    string               `json:"sort_by" validate:"omitempty,oneof=created_at updated_at last_used expiry"`
	SortOrder string               `json:"sort_order" validate:"omitempty,oneof=asc desc"`
}

// TokenListResponse represents a paginated list of tokens
type TokenListResponse struct {
	Tokens []TokenResponse `json:"tokens"`
	Total  int64           `json:"total"`
	Limit  int             `json:"limit"`
	Offset int             `json:"offset"`
}

// TokenStatsRequest represents a request for token statistics
type TokenStatsRequest struct {
	UserID    string             `json:"user_id,omitempty"`
	SessionID string             `json:"session_id,omitempty"`
	Type      entities.TokenType `json:"type,omitempty"`
	From      *time.Time         `json:"from,omitempty"`
	To        *time.Time         `json:"to,omitempty"`
}

// TokenStatsResponse represents token usage statistics
type TokenStatsResponse struct {
	TotalTokens   int64                          `json:"total_tokens"`
	ActiveTokens  int64                          `json:"active_tokens"`
	RevokedTokens int64                          `json:"revoked_tokens"`
	ExpiredTokens int64                          `json:"expired_tokens"`
	ByType        map[entities.TokenType]int64   `json:"by_type"`
	ByStatus      map[entities.TokenStatus]int64 `json:"by_status"`
	TotalUsage    int64                          `json:"total_usage"`
	AverageUsage  float64                        `json:"average_usage"`
}

// BulkTokenRequest represents a request to perform bulk operations on tokens
type BulkTokenRequest struct {
	Operation string               `json:"operation" validate:"required,oneof=create revoke delete cleanup"`
	Tokens    []CreateTokenRequest `json:"tokens,omitempty"`
	IDs       []entities.TokenID   `json:"ids,omitempty"`
	UserIDs   []string             `json:"user_ids,omitempty"`
	Reason    string               `json:"reason,omitempty" validate:"max=500"`
	Before    *time.Time           `json:"before,omitempty"`
}

// BulkTokenResponse represents the result of bulk token operations
type BulkTokenResponse struct {
	Success    int                `json:"success"`
	Failed     int                `json:"failed"`
	Errors     []string           `json:"errors,omitempty"`
	CreatedIDs []entities.TokenID `json:"created_ids,omitempty"`
	RevokedIDs []entities.TokenID `json:"revoked_ids,omitempty"`
	DeletedIDs []entities.TokenID `json:"deleted_ids,omitempty"`
}

// ToEntity converts CreateTokenRequest to Token entity
func (r *CreateTokenRequest) ToEntity() (*entities.Token, error) {
	token, err := entities.NewToken(r.Type, r.UserID, r.Duration)
	if err != nil {
		return nil, err
	}

	token.SessionID = r.SessionID
	token.DeviceID = r.DeviceID
	token.IPAddress = r.IPAddress
	token.UserAgent = r.UserAgent
	token.Fingerprint = r.Fingerprint

	// Set claims
	if len(r.Roles) > 0 {
		token.Claims.Roles = r.Roles
	}
	if len(r.Permissions) > 0 {
		token.Claims.Permissions = r.Permissions
	}
	if r.Email != "" {
		token.Claims.Email = r.Email
	}
	if r.SessionID != "" {
		token.Claims.SessionID = r.SessionID
	}
	if r.DeviceID != "" {
		token.Claims.DeviceID = r.DeviceID
	}
	if r.Fingerprint != "" {
		token.Claims.Fingerprint = r.Fingerprint
	}
	if r.IPAddress != nil {
		token.Claims.IPAddress = r.IPAddress.String()
	}

	return token, nil
}

// FromTokenEntity converts Token entity to TokenResponse
func FromTokenEntity(token *entities.Token) *TokenResponse {
	response := &TokenResponse{
		ID:           token.ID,
		Type:         token.Type,
		JWT:          token.JWT,
		Expiry:       token.Expiry,
		IssuedAt:     token.IssuedAt,
		NotBefore:    token.NotBefore,
		Status:       token.Status,
		Revoked:      token.Revoked,
		RevokedAt:    token.RevokedAt,
		RevokeReason: token.RevokeReason,
		UserID:       token.UserID,
		SessionID:    token.SessionID,
		DeviceID:     token.DeviceID,
		IPAddress:    token.IPAddress,
		UserAgent:    token.UserAgent,
		Fingerprint:  token.Fingerprint,
		RefreshCount: token.RefreshCount,
		LastUsed:     token.LastUsed,
		UsageCount:   token.UsageCount,
		CreatedAt:    token.CreatedAt,
		UpdatedAt:    token.UpdatedAt,
	}

	// Convert claims if present
	if token.Claims != nil {
		response.Claims = &TokenClaimsResponse{
			Subject:     token.Claims.Subject,
			IssuedAt:    token.Claims.IssuedAt.Time,
			ExpiresAt:   token.Claims.ExpiresAt.Time,
			NotBefore:   token.Claims.NotBefore.Time,
			Issuer:      token.Claims.Issuer,
			Audience:    token.Claims.Audience,
			UserID:      token.Claims.UserID,
			Email:       token.Claims.Email,
			Roles:       token.Claims.Roles,
			Permissions: token.Claims.Permissions,
			SessionID:   token.Claims.SessionID,
			DeviceID:    token.Claims.DeviceID,
			TokenType:   token.Claims.TokenType,
			Fingerprint: token.Claims.Fingerprint,
			IPAddress:   token.Claims.IPAddress,
			Nonce:       token.Claims.Nonce,
		}
	}

	return response
}

// ApplyToEntity applies UpdateTokenRequest changes to Token entity
func (r *UpdateTokenRequest) ApplyToEntity(token *entities.Token) error {
	if r.SessionID != nil {
		token.SessionID = *r.SessionID
		token.Claims.SessionID = *r.SessionID
	}
	if r.DeviceID != nil {
		token.DeviceID = *r.DeviceID
		token.Claims.DeviceID = *r.DeviceID
	}
	if r.IPAddress != nil {
		token.IPAddress = *r.IPAddress
		token.Claims.IPAddress = r.IPAddress.String()
	}
	if r.UserAgent != nil {
		token.UserAgent = *r.UserAgent
	}
	if r.Fingerprint != nil {
		token.Fingerprint = *r.Fingerprint
		token.Claims.Fingerprint = *r.Fingerprint
	}
	if r.Roles != nil {
		token.Claims.Roles = r.Roles
	}
	if r.Permissions != nil {
		token.Claims.Permissions = r.Permissions
	}
	if r.Email != nil {
		token.Claims.Email = *r.Email
	}

	token.UpdatedAt = time.Now()
	return token.Validate()
}
