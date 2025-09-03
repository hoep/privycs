package repositories

import (
	"context"
	"net"
	"time"

	"github.com/hoep/privycs/internal/user-service/domain/entities"
)

// UserRepository defines the interface for user persistence
type UserRepository interface {
	// Create creates a new user
	Create(ctx context.Context, user *entities.User) error

	// GetByID retrieves a user by ID
	GetByID(ctx context.Context, id entities.UserID) (*entities.User, error)

	// GetByEmail retrieves a user by email
	GetByEmail(ctx context.Context, email string) (*entities.User, error)

	// GetByUsername retrieves a user by username
	GetByUsername(ctx context.Context, username string) (*entities.User, error)

	// Update updates an existing user
	Update(ctx context.Context, user *entities.User) error

	// Delete soft deletes a user
	Delete(ctx context.Context, id entities.UserID) error

	// HardDelete permanently deletes a user
	HardDelete(ctx context.Context, id entities.UserID) error

	// List retrieves users with pagination
	List(ctx context.Context, filter UserFilter, offset, limit int) ([]*entities.User, int64, error)

	// Search searches users
	Search(ctx context.Context, query string, offset, limit int) ([]*entities.User, int64, error)

	// ExistsByEmail checks if a user exists by email
	ExistsByEmail(ctx context.Context, email string) (bool, error)

	// ExistsByUsername checks if a user exists by username
	ExistsByUsername(ctx context.Context, username string) (bool, error)

	// GetByIDs retrieves multiple users by IDs
	GetByIDs(ctx context.Context, ids []entities.UserID) ([]*entities.User, error)

	// UpdateLastLogin updates last login information
	UpdateLastLogin(ctx context.Context, id entities.UserID, ip net.IP, device string) error

	// UpdatePassword updates user password
	UpdatePassword(ctx context.Context, id entities.UserID, passwordHash, salt string) error

	// UpdateMFAStatus updates MFA settings
	UpdateMFAStatus(ctx context.Context, id entities.UserID, enabled bool, mfaType entities.MFAType, secret string) error

	// GetUsersRequiringPasswordChange gets users that need password changes
	GetUsersRequiringPasswordChange(ctx context.Context, maxAge time.Duration) ([]*entities.User, error)

	// CountByStatus counts users by status
	CountByStatus(ctx context.Context, status entities.UserStatus) (int64, error)
}

// UserFilter represents filters for user queries
type UserFilter struct {
	Status         *entities.UserStatus
	EmailVerified  *bool
	MFAEnabled     *bool
	Role           *string
	CreatedAfter   *time.Time
	CreatedBefore  *time.Time
	LastLoginAfter *time.Time
	ExcludeDeleted bool
}

// RoleRepository defines the interface for role persistence
type RoleRepository interface {
	// Create creates a new role
	Create(ctx context.Context, role *entities.Role) error

	// GetByID retrieves a role by ID
	GetByID(ctx context.Context, id entities.RoleID) (*entities.Role, error)

	// GetByName retrieves a role by name
	GetByName(ctx context.Context, name string) (*entities.Role, error)

	// Update updates an existing role
	Update(ctx context.Context, role *entities.Role) error

	// Delete deletes a role
	Delete(ctx context.Context, id entities.RoleID) error

	// List retrieves all roles
	List(ctx context.Context) ([]*entities.Role, error)

	// ListByUser retrieves roles assigned to a user
	ListByUser(ctx context.Context, userID entities.UserID) ([]*entities.Role, error)

	// AssignToUser assigns a role to a user
	AssignToUser(ctx context.Context, roleID entities.RoleID, userID entities.UserID) error

	// RevokeFromUser revokes a role from a user
	RevokeFromUser(ctx context.Context, roleID entities.RoleID, userID entities.UserID) error

	// GetUsersByRole gets all users with a specific role
	GetUsersByRole(ctx context.Context, roleID entities.RoleID) ([]*entities.User, error)

	// GetDefaultRole gets the default role for new users
	GetDefaultRole(ctx context.Context) (*entities.Role, error)

	// GetSystemRoles gets all system roles
	GetSystemRoles(ctx context.Context) ([]*entities.Role, error)

	// CountUsersByRole counts users assigned to a role
	CountUsersByRole(ctx context.Context, roleID entities.RoleID) (int64, error)

	// CreateHierarchy creates role hierarchy relationship
	CreateHierarchy(ctx context.Context, hierarchy *entities.RoleHierarchy) error

	// GetHierarchy gets role hierarchy
	GetHierarchy(ctx context.Context, roleID entities.RoleID) ([]*entities.RoleHierarchy, error)
}

// SessionRepository defines the interface for session persistence
type SessionRepository interface {
	// Create creates a new session
	Create(ctx context.Context, session *entities.Session) error

	// GetByID retrieves a session by ID
	GetByID(ctx context.Context, id entities.SessionID) (*entities.Session, error)

	// GetByToken retrieves a session by token
	GetByToken(ctx context.Context, token string) (*entities.Session, error)

	// GetByRefreshToken retrieves a session by refresh token
	GetByRefreshToken(ctx context.Context, refreshToken string) (*entities.Session, error)

	// Update updates an existing session
	Update(ctx context.Context, session *entities.Session) error

	// Delete deletes a session
	Delete(ctx context.Context, id entities.SessionID) error

	// DeleteByUser deletes all sessions for a user
	DeleteByUser(ctx context.Context, userID entities.UserID) error

	// ListByUser retrieves all sessions for a user
	ListByUser(ctx context.Context, userID entities.UserID) ([]*entities.Session, error)

	// ListActive retrieves all active sessions
	ListActive(ctx context.Context, offset, limit int) ([]*entities.Session, int64, error)

	// Touch updates session last activity
	Touch(ctx context.Context, id entities.SessionID) error

	// RevokeAllByUser revokes all sessions for a user
	RevokeAllByUser(ctx context.Context, userID entities.UserID, reason string) error

	// CleanupExpired removes expired sessions
	CleanupExpired(ctx context.Context) (int64, error)

	// CountByUser counts sessions for a user
	CountByUser(ctx context.Context, userID entities.UserID) (int64, error)

	// CountActive counts active sessions
	CountActive(ctx context.Context) (int64, error)

	// GetActiveSessions gets sessions active within duration
	GetActiveSessions(ctx context.Context, since time.Duration) ([]*entities.Session, error)

	// UpdateSecurityMetadata updates session security metadata
	UpdateSecurityMetadata(ctx context.Context, id entities.SessionID, metadata entities.SecurityMetadata) error
}

// AuditLogRepository defines the interface for audit log persistence
type AuditLogRepository interface {
	// Create creates a new audit log entry
	Create(ctx context.Context, log *entities.AuditLog) error

	// GetByID retrieves an audit log by ID
	GetByID(ctx context.Context, id entities.AuditLogID) (*entities.AuditLog, error)

	// List retrieves audit logs with filtering
	List(ctx context.Context, filter AuditLogFilter, offset, limit int) ([]*entities.AuditLog, int64, error)

	// ListByUser retrieves audit logs for a specific user
	ListByUser(ctx context.Context, userID entities.UserID, offset, limit int) ([]*entities.AuditLog, int64, error)

	// ListByActor retrieves audit logs by actor
	ListByActor(ctx context.Context, actorID entities.UserID, offset, limit int) ([]*entities.AuditLog, int64, error)

	// ListByResource retrieves audit logs for a resource
	ListByResource(ctx context.Context, resource, resourceID string, offset, limit int) ([]*entities.AuditLog, int64, error)

	// ListByAction retrieves audit logs by action
	ListByAction(ctx context.Context, action entities.AuditAction, offset, limit int) ([]*entities.AuditLog, int64, error)

	// Search searches audit logs
	Search(ctx context.Context, query string, offset, limit int) ([]*entities.AuditLog, int64, error)

	// Archive archives old audit logs
	Archive(ctx context.Context, before time.Time) (int64, error)

	// Purge removes audit logs past retention
	Purge(ctx context.Context) (int64, error)

	// Anonymize anonymizes audit logs for a user
	Anonymize(ctx context.Context, userID entities.UserID) (int64, error)

	// Export exports audit logs for compliance
	Export(ctx context.Context, filter AuditLogFilter, format string) ([]byte, error)

	// GetStatistics gets audit log statistics
	GetStatistics(ctx context.Context, from, to time.Time) (*AuditStatistics, error)

	// GetComplianceReport generates compliance report
	GetComplianceReport(ctx context.Context, regulation string, from, to time.Time) (*ComplianceReport, error)
}

// AuditLogFilter represents filters for audit log queries
type AuditLogFilter struct {
	UserID        *entities.UserID
	ActorID       *entities.UserID
	SessionID     *entities.SessionID
	Action        *entities.AuditAction
	Resource      *string
	Severity      *entities.AuditSeverity
	Success       *bool
	IPAddress     *net.IP
	StartTime     *time.Time
	EndTime       *time.Time
	Anomalous     *bool
	Regulation    *string
	PersonalData  *bool
	SensitiveData *bool
}

// AuditStatistics represents audit log statistics
type AuditStatistics struct {
	TotalEntries    int64
	UniqueUsers     int64
	UniqueActors    int64
	FailedAttempts  int64
	SecurityAlerts  int64
	HighRiskEvents  int64
	AnomalousEvents int64
	TopActions      map[string]int64
	TopUsers        map[string]int64
	TopResources    map[string]int64
	HourlyBreakdown map[int]int64
	DailyBreakdown  map[string]int64
}

// ComplianceReport represents a compliance report
type ComplianceReport struct {
	Regulation         string
	Period             time.Duration
	TotalEvents        int64
	PersonalDataAccess int64
	DataModifications  int64
	DataDeletions      int64
	UserConsents       int64
	AccessRequests     int64
	DataBreaches       int64
	Violations         []ComplianceViolation
	Recommendations    []string
}

// ComplianceViolation represents a compliance violation
type ComplianceViolation struct {
	Timestamp   time.Time
	Type        string
	Description string
	Severity    string
	UserID      entities.UserID
	ResourceID  string
	Action      entities.AuditAction
}

// TransactionManager defines the interface for transaction management
type TransactionManager interface {
	// Begin starts a new transaction
	Begin(ctx context.Context) (Transaction, error)
}

// Transaction defines the interface for database transactions
type Transaction interface {
	// Commit commits the transaction
	Commit() error

	// Rollback rolls back the transaction
	Rollback() error

	// UserRepository returns user repository with transaction
	UserRepository() UserRepository

	// RoleRepository returns role repository with transaction
	RoleRepository() RoleRepository

	// SessionRepository returns session repository with transaction
	SessionRepository() SessionRepository

	// AuditLogRepository returns audit log repository with transaction
	AuditLogRepository() AuditLogRepository
}

// CacheRepository defines the interface for caching
type CacheRepository interface {
	// Get retrieves a value from cache
	Get(ctx context.Context, key string) (interface{}, error)

	// Set stores a value in cache
	Set(ctx context.Context, key string, value interface{}, expiration time.Duration) error

	// Delete removes a value from cache
	Delete(ctx context.Context, key string) error

	// Exists checks if a key exists
	Exists(ctx context.Context, key string) (bool, error)

	// Clear clears all cache entries
	Clear(ctx context.Context) error

	// GetMulti retrieves multiple values
	GetMulti(ctx context.Context, keys []string) (map[string]interface{}, error)

	// SetMulti stores multiple values
	SetMulti(ctx context.Context, items map[string]interface{}, expiration time.Duration) error

	// DeleteMulti removes multiple values
	DeleteMulti(ctx context.Context, keys []string) error

	// Increment increments a counter
	Increment(ctx context.Context, key string, delta int64) (int64, error)

	// Decrement decrements a counter
	Decrement(ctx context.Context, key string, delta int64) (int64, error)
}
