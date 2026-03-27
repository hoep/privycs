package main

import (
	"time"
)

// UserManagementAPI types and data transfer objects

// UserListResponse represents the response for user list endpoint
type UserListResponse struct {
	Users      []UserDetails `json:"users"`
	TotalCount int           `json:"total_count"`
	Page       int           `json:"page"`
	PageSize   int           `json:"page_size"`
}

// OAuthProviderInfo represents OAuth provider information for a user
type OAuthProviderInfo struct {
	Name         string `json:"name"`
	ProviderType string `json:"provider_type"`
	IconURL      string `json:"icon_url"`
	LinkedAt     string `json:"linked_at"`
}

// UserDetails represents detailed user information
type UserDetails struct {
	ID              string              `json:"id"`
	Email           string              `json:"email"`
	FirstName       string              `json:"first_name"`
	LastName        string              `json:"last_name"`
	FullName        string              `json:"full_name"`
	Role            string              `json:"role"`
	IsActive        bool                `json:"is_active"`
	IsVerified      bool                `json:"is_verified"`
	MFAEnabled      bool                `json:"mfa_enabled"`
	PasskeysEnabled bool                `json:"passkeys_enabled"`
	OAuthEnabled    bool                `json:"oauth_enabled"`
	OAuthProviders  []OAuthProviderInfo `json:"oauth_providers"`
	CreatedAt       time.Time           `json:"created_at"`
	UpdatedAt       time.Time           `json:"updated_at"`
	LastLoginAt     *time.Time          `json:"last_login_at,omitempty"`
	LoginCount      int                 `json:"login_count"`
	Avatar          string              `json:"avatar,omitempty"`
	MimeType        string              `json:"mime_type,omitempty"`
	IsOnline        bool                `json:"is_online"`
	SessionCount    int                 `json:"session_count"`
	LDAPSource      bool                `json:"ldap_source"`
	LDAPDN          string              `json:"ldap_dn,omitempty"`
	RoleOverride    bool                `json:"role_override"`
}

// RoleUpdateRequest represents a request to update user role
type RoleUpdateRequest struct {
	UserID string `json:"user_id"`
	Role   string `json:"role"`
}

// UserUpdateRequest represents a request to update user details
type UserUpdateRequest struct {
	FirstName string `json:"first_name"`
	LastName  string `json:"last_name"`
	Email     string `json:"email"`
	Role      string `json:"role"`
	IsActive  *bool  `json:"is_active"`
}

// UserCreateRequest represents a request to create a new user
type UserCreateRequest struct {
	FirstName string `json:"first_name"`
	LastName  string `json:"last_name"`
	Email     string `json:"email"`
	Password  string `json:"password"`
	Role      string `json:"role"`
}

// UserQueryParams represents query parameters for user list endpoint
type UserQueryParams struct {
	Page         int
	PageSize     int
	SortBy       string
	SortOrder    string
	SearchTerm   string
	RoleFilter   string
	ActiveFilter string
}

// UserStatsResponse represents user statistics response
type UserStatsResponse struct {
	TotalUsers      int            `json:"total_users"`
	ActiveUsers     int            `json:"active_users"`
	OnlineUsers     int            `json:"online_users"`
	UsersByRole     map[string]int `json:"users_by_role"`
	MFAEnabledUsers int            `json:"mfa_enabled_users"`
	PasskeyUsers    int            `json:"passkey_users"`
	RecentSignups   int            `json:"recent_signups"`
	UnverifiedUsers int            `json:"unverified_users"`
}
