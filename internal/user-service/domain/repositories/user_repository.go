package repositories

import (
	"context"
	"time"

	"github.com/hoep/privycs/internal/user-service/domain/entities"
)

// UserRepository defines the contract for user data persistence
// ULTRATHINK: Enterprise repository with advanced querying and security
type UserRepository interface {
	// Basic CRUD operations
	Create(ctx context.Context, user *entities.User) error
	GetByID(ctx context.Context, id entities.UserID) (*entities.User, error)
	GetByEmail(ctx context.Context, email string) (*entities.User, error)
	GetByUsername(ctx context.Context, username string) (*entities.User, error)
	Update(ctx context.Context, user *entities.User) error
	Delete(ctx context.Context, id entities.UserID) error

	// Batch operations
	CreateBatch(ctx context.Context, users []*entities.User) error
	GetByIDs(ctx context.Context, ids []entities.UserID) ([]*entities.User, error)
	UpdateBatch(ctx context.Context, users []*entities.User) error

	// Query operations
	List(ctx context.Context, opts UserListOptions) (*UserListResult, error)
	Search(ctx context.Context, query string, opts SearchOptions) ([]*entities.User, error)
	Count(ctx context.Context, opts UserCountOptions) (int64, error)

	// Authentication and security
	GetByCredentials(ctx context.Context, email, username string) (*entities.User, error)
	UpdatePasswordHash(ctx context.Context, userID entities.UserID, passwordHash string) error
	UpdateLastLogin(ctx context.Context, userID entities.UserID, loginTime time.Time) error
	IncrementFailedLogins(ctx context.Context, userID entities.UserID) error
	ResetFailedLogins(ctx context.Context, userID entities.UserID) error
	LockUser(ctx context.Context, userID entities.UserID, lockUntil time.Time) error
	UnlockUser(ctx context.Context, userID entities.UserID) error

	// MFA operations
	UpdateMFASecret(ctx context.Context, userID entities.UserID, secret string) error
	EnableMFA(ctx context.Context, userID entities.UserID) error
	DisableMFA(ctx context.Context, userID entities.UserID) error
	GetMFASecret(ctx context.Context, userID entities.UserID) (string, error)

	// Role management
	AddUserRoles(ctx context.Context, userID entities.UserID, roleIDs []string) error
	RemoveUserRoles(ctx context.Context, userID entities.UserID, roleIDs []string) error
	GetUserRoles(ctx context.Context, userID entities.UserID) ([]string, error)
	GetUsersWithRole(ctx context.Context, roleID string) ([]*entities.User, error)

	// Status and filtering
	GetActiveUsers(ctx context.Context, limit, offset int) ([]*entities.User, error)
	GetInactiveUsers(ctx context.Context, since time.Time) ([]*entities.User, error)
	GetLockedUsers(ctx context.Context) ([]*entities.User, error)
	GetUsersByStatus(ctx context.Context, status entities.UserStatus) ([]*entities.User, error)

	// Analytics and reporting
	GetUserStats(ctx context.Context) (*UserStats, error)
	GetLoginStats(ctx context.Context, from, to time.Time) (*LoginStats, error)
	GetRegistrationStats(ctx context.Context, from, to time.Time) (*RegistrationStats, error)
	GetSecurityEvents(ctx context.Context, userID entities.UserID, limit int) ([]*SecurityEvent, error)

	// Cleanup operations
	DeleteInactiveUsers(ctx context.Context, olderThan time.Time) (int64, error)
	ArchiveUsers(ctx context.Context, userIDs []string) error
	RestoreArchivedUsers(ctx context.Context, userIDs []string) error

	// GDPR and compliance
	ExportUserData(ctx context.Context, userID entities.UserID) (*UserDataExport, error)
	AnonymizeUser(ctx context.Context, userID entities.UserID) error
	GetDataRetentionCandidates(ctx context.Context, policy DataRetentionPolicy) ([]*entities.User, error)

	// Email verification
	MarkEmailVerified(ctx context.Context, userID entities.UserID) error
	GetUnverifiedUsers(ctx context.Context, olderThan time.Time) ([]*entities.User, error)

	// Session management integration
	GetActiveSessionsCount(ctx context.Context, userID entities.UserID) (int, error)
	InvalidateAllSessions(ctx context.Context, userID entities.UserID) error
}

// UserListOptions defines options for listing users
type UserListOptions struct {
	Limit       int                    `json:"limit"`
	Offset      int                    `json:"offset"`
	SortBy      string                 `json:"sort_by"`
	SortOrder   string                 `json:"sort_order"`
	Status      *entities.UserStatus   `json:"status,omitempty"`
	RoleIDs     []string               `json:"role_ids,omitempty"`
	CreatedFrom *time.Time             `json:"created_from,omitempty"`
	CreatedTo   *time.Time             `json:"created_to,omitempty"`
	MFAEnabled  *bool                  `json:"mfa_enabled,omitempty"`
	IsLocked    *bool                  `json:"is_locked,omitempty"`
	Filters     map[string]interface{} `json:"filters,omitempty"`
}

// UserListResult contains paginated user results
type UserListResult struct {
	Users      []*entities.User `json:"users"`
	Total      int64            `json:"total"`
	Limit      int              `json:"limit"`
	Offset     int              `json:"offset"`
	HasMore    bool             `json:"has_more"`
	NextCursor string           `json:"next_cursor,omitempty"`
}

// SearchOptions defines options for user search
type SearchOptions struct {
	Limit         int      `json:"limit"`
	Offset        int      `json:"offset"`
	Fields        []string `json:"fields,omitempty"` // Fields to search in
	Exact         bool     `json:"exact"`            // Exact match vs fuzzy search
	CaseSensitive bool     `json:"case_sensitive"`   // Case sensitive search
}

// UserCountOptions defines options for counting users
type UserCountOptions struct {
	Status      *entities.UserStatus `json:"status,omitempty"`
	RoleIDs     []string             `json:"role_ids,omitempty"`
	CreatedFrom *time.Time           `json:"created_from,omitempty"`
	CreatedTo   *time.Time           `json:"created_to,omitempty"`
	MFAEnabled  *bool                `json:"mfa_enabled,omitempty"`
	IsLocked    *bool                `json:"is_locked,omitempty"`
}

// UserStats contains user statistics
type UserStats struct {
	TotalUsers       int64                         `json:"total_users"`
	ActiveUsers      int64                         `json:"active_users"`
	InactiveUsers    int64                         `json:"inactive_users"`
	LockedUsers      int64                         `json:"locked_users"`
	MFAEnabledUsers  int64                         `json:"mfa_enabled_users"`
	UsersByStatus    map[entities.UserStatus]int64 `json:"users_by_status"`
	UsersByRole      map[string]int64              `json:"users_by_role"`
	RecentLogins     int64                         `json:"recent_logins"`
	FailedLogins     int64                         `json:"failed_logins"`
	CreatedToday     int64                         `json:"created_today"`
	CreatedThisWeek  int64                         `json:"created_this_week"`
	CreatedThisMonth int64                         `json:"created_this_month"`
}

// LoginStats contains login statistics
type LoginStats struct {
	TotalLogins      int64            `json:"total_logins"`
	SuccessfulLogins int64            `json:"successful_logins"`
	FailedLogins     int64            `json:"failed_logins"`
	UniqueUsers      int64            `json:"unique_users"`
	LoginsByDay      map[string]int64 `json:"logins_by_day"`
	LoginsByHour     map[int]int64    `json:"logins_by_hour"`
	LoginsByCountry  map[string]int64 `json:"logins_by_country"`
	MFAUsage         *MFAUsageStats   `json:"mfa_usage"`
	SecurityEvents   int64            `json:"security_events"`
}

// RegistrationStats contains registration statistics
type RegistrationStats struct {
	TotalRegistrations     int64            `json:"total_registrations"`
	CompletedRegistrations int64            `json:"completed_registrations"`
	PendingRegistrations   int64            `json:"pending_registrations"`
	RegistrationsByDay     map[string]int64 `json:"registrations_by_day"`
	RegistrationsBySource  map[string]int64 `json:"registrations_by_source"`
	EmailVerificationRate  float64          `json:"email_verification_rate"`
}

// MFAUsageStats contains MFA usage statistics
type MFAUsageStats struct {
	TotalMFAAttempts      int64   `json:"total_mfa_attempts"`
	SuccessfulMFAAttempts int64   `json:"successful_mfa_attempts"`
	FailedMFAAttempts     int64   `json:"failed_mfa_attempts"`
	MFASuccessRate        float64 `json:"mfa_success_rate"`
	UsersWithMFA          int64   `json:"users_with_mfa"`
	MFAAdoptionRate       float64 `json:"mfa_adoption_rate"`
}

// SecurityEvent represents a security-related event
type SecurityEvent struct {
	ID          string    `json:"id"`
	UserID      string    `json:"user_id"`
	EventType   string    `json:"event_type"`
	Description string    `json:"description"`
	IPAddress   string    `json:"ip_address"`
	UserAgent   string    `json:"user_agent"`
	Location    string    `json:"location,omitempty"`
	RiskLevel   string    `json:"risk_level"`
	CreatedAt   time.Time `json:"created_at"`
}

// UserDataExport contains all user data for GDPR export
type UserDataExport struct {
	User         *entities.User `json:"user"`
	Sessions     []interface{}  `json:"sessions"`   // Session data
	AuditLogs    []interface{}  `json:"audit_logs"` // Audit log data
	LoginHistory []interface{}  `json:"login_history"`
	Preferences  interface{}    `json:"preferences,omitempty"`
	VPNUsage     interface{}    `json:"vpn_usage,omitempty"`
	ExportedAt   time.Time      `json:"exported_at"`
	RequestedBy  string         `json:"requested_by"`
}

// DataRetentionPolicy defines data retention rules
type DataRetentionPolicy struct {
	InactiveUserRetention time.Duration `json:"inactive_user_retention"`
	DeletedUserRetention  time.Duration `json:"deleted_user_retention"`
	LoginHistoryRetention time.Duration `json:"login_history_retention"`
	AuditLogRetention     time.Duration `json:"audit_log_retention"`
	SessionRetention      time.Duration `json:"session_retention"`
	AnonymizeAfter        time.Duration `json:"anonymize_after"`
	HardDeleteAfter       time.Duration `json:"hard_delete_after"`
}

// CacheRepository defines the contract for cache operations
type CacheRepository interface {
	Set(ctx context.Context, key string, value interface{}, expiration time.Duration) error
	Get(ctx context.Context, key string) (interface{}, error)
	Delete(ctx context.Context, key string) error
	Exists(ctx context.Context, key string) bool
	SetNX(ctx context.Context, key string, value interface{}, expiration time.Duration) (bool, error)
	Increment(ctx context.Context, key string) (int64, error)
	Expire(ctx context.Context, key string, expiration time.Duration) error
}

// TransactionManager defines the contract for transaction management
type TransactionManager interface {
	WithTransaction(ctx context.Context, fn func(ctx context.Context) error) error
}

// UserFilter defines filtering options for user queries
type UserFilter struct {
	Email    *string `json:"email,omitempty"`
	Username *string `json:"username,omitempty"`
	Status   *string `json:"status,omitempty"`
	RoleID   *string `json:"role_id,omitempty"`
}
