package entities

import (
	"time"
)

// User represents an authenticated user entity
type User struct {
	ID          string    `json:"id"`
	Username    string    `json:"username"`
	Email       string    `json:"email"`
	Roles       []string  `json:"roles"`
	Permissions []string  `json:"permissions"`
	MFAEnabled  bool      `json:"mfa_enabled"`
	CreatedAt   time.Time `json:"created_at"`
	UpdatedAt   time.Time `json:"updated_at"`
}

// Session represents an authenticated session
type Session struct {
	ID          string    `json:"id"`
	UserID      string    `json:"user_id"`
	MFAVerified bool      `json:"mfa_verified"`
	CreatedAt   time.Time `json:"created_at"`
	ExpiresAt   time.Time `json:"expires_at"`
	Active      bool      `json:"active"`
}

// Token represents a JWT token entity
type Token struct {
	Value     string    `json:"value"`
	UserID    string    `json:"user_id"`
	SessionID string    `json:"session_id"`
	ExpiresAt time.Time `json:"expires_at"`
	IssuedAt  time.Time `json:"issued_at"`
}

// HasPermission checks if user has specific permission
func (u *User) HasPermission(permission string) bool {
	for _, perm := range u.Permissions {
		if perm == permission || perm == "*" {
			return true
		}
	}
	return false
}

// HasRole checks if user has specific role
func (u *User) HasRole(role string) bool {
	for _, userRole := range u.Roles {
		if userRole == role || userRole == "admin" {
			return true
		}
	}
	return false
}

// IsExpired checks if session is expired
func (s *Session) IsExpired() bool {
	return time.Now().After(s.ExpiresAt)
}

// IsValid checks if session is valid and active
func (s *Session) IsValid() bool {
	return s.Active && !s.IsExpired()
}

// IsExpired checks if token is expired
func (t *Token) IsExpired() bool {
	return time.Now().After(t.ExpiresAt)
}
