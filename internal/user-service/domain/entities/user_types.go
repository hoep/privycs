package entities

import (
	"time"
)

// WebAuthnCredential represents a WebAuthn credential
type WebAuthnCredential struct {
	ID              string     `json:"id"`
	PublicKey       []byte     `json:"-"`
	AttestationType string     `json:"attestation_type"`
	Transport       []string   `json:"transport"`
	BackupEligible  bool       `json:"backup_eligible"`
	BackupState     bool       `json:"backup_state"`
	CreatedAt       time.Time  `json:"created_at"`
	LastUsedAt      *time.Time `json:"last_used_at,omitempty"`
	Name            string     `json:"name"`
}

// UserPreferences represents user preferences
type UserPreferences struct {
	Language      string                  `json:"language"`
	Timezone      string                  `json:"timezone"`
	Theme         string                  `json:"theme"`
	Notifications NotificationPreferences `json:"notifications"`
	Privacy       PrivacySettings         `json:"privacy"`
}

// NotificationPreferences represents notification settings
type NotificationPreferences struct {
	Email          bool `json:"email"`
	SMS            bool `json:"sms"`
	Push           bool `json:"push"`
	SecurityAlerts bool `json:"security_alerts"`
	ProductUpdates bool `json:"product_updates"`
}

// PrivacySettings represents privacy settings
type PrivacySettings struct {
	ProfileVisible bool `json:"profile_visible"`
	ShowEmail      bool `json:"show_email"`
	ShowLastSeen   bool `json:"show_last_seen"`
	AllowAnalytics bool `json:"allow_analytics"`
}

// UserCreation represents the data needed to create a new user
type UserCreation struct {
	Email     string   `json:"email"`
	Username  string   `json:"username"`
	Password  string   `json:"password"`
	FirstName string   `json:"first_name"`
	LastName  string   `json:"last_name"`
	RoleIDs   []string `json:"role_ids"`
}
