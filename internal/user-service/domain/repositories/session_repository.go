package repositories

import (
	"context"
	"time"

	"github.com/hoep/privycs/internal/user-service/domain/entities"
)

// SessionRepository defines the contract for session data persistence
// ULTRATHINK: Enterprise session management with security and analytics
type SessionRepository interface {
	// Basic CRUD operations
	Create(ctx context.Context, session *entities.Session) error
	GetByID(ctx context.Context, id entities.SessionID) (*entities.Session, error)
	GetByToken(ctx context.Context, token string) (*entities.Session, error)
	Update(ctx context.Context, session *entities.Session) error
	Delete(ctx context.Context, id entities.SessionID) error

	// User session management
	GetUserSessions(ctx context.Context, userID entities.UserID) ([]*entities.Session, error)
	GetActiveUserSessions(ctx context.Context, userID entities.UserID) ([]*entities.Session, error)
	DeleteUserSessions(ctx context.Context, userID entities.UserID) error
	DeleteUserSessionsExcept(ctx context.Context, userID, keepSessionID string) error
	CountUserActiveSessions(ctx context.Context, userID entities.UserID) (int, error)

	// Session validation and security
	ValidateSession(ctx context.Context, token string) (*entities.Session, error)
	RefreshSession(ctx context.Context, sessionID entities.SessionID, expiresAt time.Time) error
	ExtendSession(ctx context.Context, sessionID entities.SessionID, duration time.Duration) error
	RevokeSession(ctx context.Context, sessionID entities.SessionID) error
	RevokeAllUserSessions(ctx context.Context, userID entities.UserID) error
	RevokeAllByUser(ctx context.Context, userID entities.UserID) error

	// Session activity tracking
	UpdateLastActivity(ctx context.Context, sessionID entities.SessionID, timestamp time.Time) error
	RecordActivity(ctx context.Context, sessionID entities.SessionID, activity *SessionActivity) error
	GetSessionActivities(ctx context.Context, sessionID entities.SessionID, limit int) ([]*SessionActivity, error)

	// Query and filtering
	List(ctx context.Context, opts SessionListOptions) (*SessionListResult, error)
	Search(ctx context.Context, query string, opts SessionSearchOptions) ([]*entities.Session, error)
	Count(ctx context.Context, opts SessionCountOptions) (int64, error)

	// Session types and devices
	GetSessionsByType(ctx context.Context, sessionType entities.SessionType) ([]*entities.Session, error)
	GetSessionsByDevice(ctx context.Context, deviceID string) ([]*entities.Session, error)
	GetSessionsByIPAddress(ctx context.Context, ipAddress string) ([]*entities.Session, error)
	GetSessionsByLocation(ctx context.Context, country, city string) ([]*entities.Session, error)

	// Cleanup and maintenance
	DeleteExpiredSessions(ctx context.Context) (int64, error)
	DeleteInactiveSessions(ctx context.Context, inactiveAfter time.Duration) (int64, error)
	ArchiveOldSessions(ctx context.Context, olderThan time.Time) (int64, error)
	CleanupSessionActivities(ctx context.Context, olderThan time.Time) (int64, error)

	// Security and fraud detection
	GetSuspiciousSessions(ctx context.Context, criteria SuspiciousSessionCriteria) ([]*entities.Session, error)
	GetSessionsByRiskScore(ctx context.Context, minRiskScore float64) ([]*entities.Session, error)
	RecordSecurityEvent(ctx context.Context, sessionID entities.SessionID, event *SecurityEvent) error
	GetSessionSecurityEvents(ctx context.Context, sessionID entities.SessionID) ([]*SecurityEvent, error)

	// Analytics and reporting
	GetSessionStats(ctx context.Context, from, to time.Time) (*SessionStats, error)
	GetUserSessionHistory(ctx context.Context, userID entities.UserID, limit int) ([]*SessionSummary, error)
	GetConcurrentSessionStats(ctx context.Context) (*ConcurrentSessionStats, error)
	GetSessionMetrics(ctx context.Context, opts SessionMetricsOptions) (*SessionMetrics, error)

	// Token management
	GetByRefreshToken(ctx context.Context, refreshToken string) (*entities.Session, error)
	UpdateTokens(ctx context.Context, sessionID, accessToken, refreshToken string) error
	RevokeTokens(ctx context.Context, sessionID entities.SessionID) error
	ValidateRefreshToken(ctx context.Context, refreshToken string) (*entities.Session, error)

	// Multi-factor authentication integration
	UpdateMFAVerification(ctx context.Context, sessionID entities.SessionID, verified bool) error
	GetPendingMFASessions(ctx context.Context, userID entities.UserID) ([]*entities.Session, error)

	// Device and location tracking
	UpdateDeviceInfo(ctx context.Context, sessionID entities.SessionID, deviceInfo *DeviceInfo) error
	UpdateLocationInfo(ctx context.Context, sessionID entities.SessionID, location *LocationInfo) error
	GetDeviceFingerprint(ctx context.Context, sessionID entities.SessionID) (string, error)
}

// Session query options

type SessionListOptions struct {
	Limit        int                     `json:"limit"`
	Offset       int                     `json:"offset"`
	SortBy       string                  `json:"sort_by"`
	SortOrder    string                  `json:"sort_order"`
	UserID       string                  `json:"user_id,omitempty"`
	SessionType  *entities.SessionType   `json:"session_type,omitempty"`
	Status       *entities.SessionStatus `json:"status,omitempty"`
	IsActive     *bool                   `json:"is_active,omitempty"`
	IPAddress    string                  `json:"ip_address,omitempty"`
	Country      string                  `json:"country,omitempty"`
	DeviceType   string                  `json:"device_type,omitempty"`
	CreatedFrom  *time.Time              `json:"created_from,omitempty"`
	CreatedTo    *time.Time              `json:"created_to,omitempty"`
	ExpiresFrom  *time.Time              `json:"expires_from,omitempty"`
	ExpiresTo    *time.Time              `json:"expires_to,omitempty"`
	MinRiskScore *float64                `json:"min_risk_score,omitempty"`
	MaxRiskScore *float64                `json:"max_risk_score,omitempty"`
}

type SessionListResult struct {
	Sessions   []*entities.Session `json:"sessions"`
	Total      int64               `json:"total"`
	Limit      int                 `json:"limit"`
	Offset     int                 `json:"offset"`
	HasMore    bool                `json:"has_more"`
	NextCursor string              `json:"next_cursor,omitempty"`
}

type SessionSearchOptions struct {
	Limit       int                   `json:"limit"`
	Offset      int                   `json:"offset"`
	Fields      []string              `json:"fields,omitempty"`
	DateRange   *DateRange            `json:"date_range,omitempty"`
	UserID      string                `json:"user_id,omitempty"`
	SessionType *entities.SessionType `json:"session_type,omitempty"`
}

type SessionCountOptions struct {
	UserID      string                  `json:"user_id,omitempty"`
	SessionType *entities.SessionType   `json:"session_type,omitempty"`
	Status      *entities.SessionStatus `json:"status,omitempty"`
	IsActive    *bool                   `json:"is_active,omitempty"`
	CreatedFrom *time.Time              `json:"created_from,omitempty"`
	CreatedTo   *time.Time              `json:"created_to,omitempty"`
}

// Session activity tracking

type SessionActivity struct {
	ID           string                 `json:"id"`
	SessionID    string                 `json:"session_id"`
	ActivityType string                 `json:"activity_type"`
	Description  string                 `json:"description"`
	IPAddress    string                 `json:"ip_address"`
	UserAgent    string                 `json:"user_agent"`
	Metadata     map[string]interface{} `json:"metadata,omitempty"`
	Timestamp    time.Time              `json:"timestamp"`
	RiskScore    float64                `json:"risk_score"`
}

type DateRange struct {
	From time.Time `json:"from"`
	To   time.Time `json:"to"`
}

// Security and fraud detection

type SuspiciousSessionCriteria struct {
	MinRiskScore        float64       `json:"min_risk_score"`
	MultipleLocations   bool          `json:"multiple_locations"`
	UnusualTimes        bool          `json:"unusual_times"`
	FailedMFAAttempts   int           `json:"failed_mfa_attempts"`
	SuspiciousUserAgent bool          `json:"suspicious_user_agent"`
	VPNOrProxyDetection bool          `json:"vpn_or_proxy_detection"`
	AnomalousActivity   bool          `json:"anomalous_activity"`
	TimeWindow          time.Duration `json:"time_window"`
}

type DeviceInfo struct {
	DeviceID         string `json:"device_id"`
	DeviceType       string `json:"device_type"` // "desktop", "mobile", "tablet"
	Platform         string `json:"platform"`    // "windows", "macos", "ios", "android", "linux"
	Browser          string `json:"browser"`     // "chrome", "firefox", "safari", "edge"
	BrowserVersion   string `json:"browser_version"`
	ScreenResolution string `json:"screen_resolution"`
	Timezone         string `json:"timezone"`
	Language         string `json:"language"`
	Fingerprint      string `json:"fingerprint"`
}

type LocationInfo struct {
	IPAddress   string  `json:"ip_address"`
	Country     string  `json:"country"`
	CountryCode string  `json:"country_code"`
	City        string  `json:"city"`
	Region      string  `json:"region"`
	Latitude    float64 `json:"latitude,omitempty"`
	Longitude   float64 `json:"longitude,omitempty"`
	ISP         string  `json:"isp,omitempty"`
	VPN         bool    `json:"vpn"`
	Proxy       bool    `json:"proxy"`
	Tor         bool    `json:"tor"`
}

// Analytics and reporting structures

type SessionStats struct {
	Period                 string                         `json:"period"`
	TotalSessions          int64                          `json:"total_sessions"`
	ActiveSessions         int64                          `json:"active_sessions"`
	ExpiredSessions        int64                          `json:"expired_sessions"`
	RevokedSessions        int64                          `json:"revoked_sessions"`
	UniqueUsers            int64                          `json:"unique_users"`
	AverageSessionDuration time.Duration                  `json:"average_session_duration"`
	SessionsByType         map[entities.SessionType]int64 `json:"sessions_by_type"`
	SessionsByDevice       map[string]int64               `json:"sessions_by_device"`
	SessionsByCountry      map[string]int64               `json:"sessions_by_country"`
	SessionsByHour         map[int]int64                  `json:"sessions_by_hour"`
	MFAAdoptionRate        float64                        `json:"mfa_adoption_rate"`
	SecurityEvents         int64                          `json:"security_events"`
	SuspiciousSessions     int64                          `json:"suspicious_sessions"`
}

type SessionSummary struct {
	SessionID    string                 `json:"session_id"`
	SessionType  entities.SessionType   `json:"session_type"`
	Status       entities.SessionStatus `json:"status"`
	CreatedAt    time.Time              `json:"created_at"`
	ExpiresAt    time.Time              `json:"expires_at"`
	LastActivity time.Time              `json:"last_activity"`
	Duration     time.Duration          `json:"duration"`
	IPAddress    string                 `json:"ip_address"`
	Location     string                 `json:"location"`
	DeviceType   string                 `json:"device_type"`
	Browser      string                 `json:"browser"`
	RiskScore    float64                `json:"risk_score"`
	MFAVerified  bool                   `json:"mfa_verified"`
	Activities   int                    `json:"activities"`
}

type ConcurrentSessionStats struct {
	CurrentConcurrentSessions  int                          `json:"current_concurrent_sessions"`
	MaxConcurrentSessions      int                          `json:"max_concurrent_sessions"`
	AverageConcurrentSessions  float64                      `json:"average_concurrent_sessions"`
	ConcurrentSessionsByType   map[entities.SessionType]int `json:"concurrent_sessions_by_type"`
	ConcurrentSessionsByDevice map[string]int               `json:"concurrent_sessions_by_device"`
	PeakHours                  []int                        `json:"peak_hours"`
	Timestamp                  time.Time                    `json:"timestamp"`
}

type SessionMetrics struct {
	CreationRate       float64                `json:"creation_rate"`   // sessions per minute
	ExpirationRate     float64                `json:"expiration_rate"` // sessions per minute
	AverageLifetime    time.Duration          `json:"average_lifetime"`
	MedianLifetime     time.Duration          `json:"median_lifetime"`
	SessionsByDuration map[string]int64       `json:"sessions_by_duration"` // <1h, 1-4h, 4-12h, >12h
	RetentionRate      float64                `json:"retention_rate"`       // % of sessions lasting >1h
	BounceRate         float64                `json:"bounce_rate"`          // % of sessions lasting <5min
	ActiveSessionRatio float64                `json:"active_session_ratio"`
	SecurityMetrics    SessionSecurityMetrics `json:"security_metrics"`
}

type SessionMetricsOptions struct {
	From        time.Time             `json:"from"`
	To          time.Time             `json:"to"`
	UserID      string                `json:"user_id,omitempty"`
	SessionType *entities.SessionType `json:"session_type,omitempty"`
	Granularity string                `json:"granularity"` // "hour", "day", "week", "month"
}

type SessionSecurityMetrics struct {
	MFAVerificationRate      float64 `json:"mfa_verification_rate"`
	SuspiciousSessionRate    float64 `json:"suspicious_session_rate"`
	AverageRiskScore         float64 `json:"average_risk_score"`
	HighRiskSessions         int64   `json:"high_risk_sessions"`
	SecurityEventsPerSession float64 `json:"security_events_per_session"`
	BruteForceAttempts       int64   `json:"brute_force_attempts"`
	AnomalousLocations       int64   `json:"anomalous_locations"`
}
