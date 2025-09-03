package use_cases

import (
	"context"
	"fmt"
	"net"
	"strings"
	"time"

	"github.com/hoep/privycs/internal/user-service/domain/entities"
	"github.com/hoep/privycs/internal/user-service/domain/repositories"
)

// RiskAssessment represents a risk assessment for an authentication attempt
type RiskAssessment struct {
	Level       entities.RiskLevel
	Score       float64
	Reasons     []string
	RequiresMFA bool
}

// OAuth2SecurityManager handles security-related OAuth2 operations
type OAuth2SecurityManager struct {
	geoLocationService GeoLocationService
	auditRepo          repositories.AuditLogRepository
	cacheRepo          repositories.CacheRepository
}

// NewOAuth2SecurityManager creates a new security manager
func NewOAuth2SecurityManager(
	geoLocationService GeoLocationService,
	auditRepo repositories.AuditLogRepository,
	cacheRepo repositories.CacheRepository,
) *OAuth2SecurityManager {
	return &OAuth2SecurityManager{
		geoLocationService: geoLocationService,
		auditRepo:          auditRepo,
		cacheRepo:          cacheRepo,
	}
}

// AnalyzeLoginRisk performs comprehensive risk analysis for OAuth2 login
func (sm *OAuth2SecurityManager) AnalyzeLoginRisk(ctx context.Context, userID string, ipAddress net.IP, userAgent string) (*RiskAssessment, error) {
	// Get geolocation data
	locationData, err := sm.geoLocationService.GetLocationData(ctx, ipAddress)
	if err != nil {
		return nil, fmt.Errorf("failed to get location data: %w", err)
	}

	// Analyze location-based risk
	riskAssessment, err := sm.geoLocationService.AnalyzeLocationRisk(ctx, userID, locationData)
	if err != nil {
		return nil, fmt.Errorf("failed to analyze location risk: %w", err)
	}

	// Check for VPN/Proxy usage
	isVPN, err := sm.geoLocationService.IsVPNOrProxy(ctx, ipAddress)
	if err == nil && isVPN {
		riskAssessment.Factors = append(riskAssessment.Factors, "VPN/Proxy detected")
		riskAssessment.Score += 0.3
	}

	// Analyze user agent patterns
	if sm.isAnomalousUserAgent(userAgent) {
		riskAssessment.Factors = append(riskAssessment.Factors, "Anomalous user agent")
		riskAssessment.Score += 0.2
	}

	// Determine risk level
	riskAssessment.RiskLevel = sm.calculateRiskLevel(riskAssessment.Score)

	return riskAssessment, nil
}

// LogSecurityEvent logs security-related events with comprehensive audit trail
func (sm *OAuth2SecurityManager) LogSecurityEvent(ctx context.Context, eventType, userID string, data map[string]interface{}) error {
	auditLog := &entities.AuditLog{
		Action:     eventType,
		EntityType: "oauth2_security",
		EntityID:   userID,
		UserID:     userID,
		Timestamp:  time.Now(),
		IPAddress:  getIPFromContext(ctx),
		UserAgent:  getUserAgentFromContext(ctx),
		Changes:    data,
		Risk:       sm.assessEventRisk(eventType, data),
	}

	return sm.auditRepo.Create(ctx, auditLog)
}

// ValidateOAuth2Request performs comprehensive validation of OAuth2 requests
func (sm *OAuth2SecurityManager) ValidateOAuth2Request(ctx context.Context, provider, state, redirectURI string) error {
	// Validate provider
	if !sm.isValidProvider(provider) {
		return fmt.Errorf("unsupported OAuth2 provider: %s", provider)
	}

	// Validate state parameter (CSRF protection)
	if state == "" {
		return fmt.Errorf("state parameter is required for CSRF protection")
	}

	// Validate redirect URI
	if !sm.isValidRedirectURI(redirectURI) {
		return fmt.Errorf("invalid redirect URI: %s", redirectURI)
	}

	return nil
}

// OAuth2UserManager handles user-related OAuth2 operations
type OAuth2UserManager struct {
	userRepo       repositories.UserRepository
	sessionRepo    repositories.SessionRepository
	transactionMgr repositories.TransactionManager
	eventPublisher EventPublisher
}

// NewOAuth2UserManager creates a new user manager
func NewOAuth2UserManager(
	userRepo repositories.UserRepository,
	sessionRepo repositories.SessionRepository,
	transactionMgr repositories.TransactionManager,
	eventPublisher EventPublisher,
) *OAuth2UserManager {
	return &OAuth2UserManager{
		userRepo:       userRepo,
		sessionRepo:    sessionRepo,
		transactionMgr: transactionMgr,
		eventPublisher: eventPublisher,
	}
}

// FindOrCreateUser finds existing user or creates new one from OAuth2 info
func (um *OAuth2UserManager) FindOrCreateUser(ctx context.Context, userInfo *OAuth2UserInfo, provider string) (*entities.User, bool, error) {
	// Try to find existing user by email
	existingUser, err := um.userRepo.GetByEmail(ctx, userInfo.Email)
	if err == nil {
		// User exists, link OAuth2 provider if not already linked
		return existingUser, false, um.linkOAuth2Provider(ctx, existingUser, userInfo, provider)
	}

	// Create new user
	newUser, err := um.createUserFromOAuth2(ctx, userInfo, provider)
	if err != nil {
		return nil, false, fmt.Errorf("failed to create user from OAuth2: %w", err)
	}

	return newUser, true, nil
}

// CreateSessionFromOAuth2 creates a new session for OAuth2 authenticated user
func (um *OAuth2UserManager) CreateSessionFromOAuth2(ctx context.Context, user *entities.User, request *OAuth2LoginRequest, riskAssessment *RiskAssessment) (*entities.Session, error) {
	session := &entities.Session{
		UserID:       user.ID,
		Type:         entities.SessionTypeWeb,
		Status:       entities.SessionStatusActive,
		IPAddress:    request.IPAddress,
		UserAgent:    request.UserAgent,
		ExpiresAt:    time.Now().Add(24 * time.Hour), // 24-hour session
		LastActivity: time.Now(),
		CreatedAt:    time.Now(),
	}

	// Set security metadata based on risk assessment
	session.SetSecurityMetadata(map[string]interface{}{
		"oauth2_provider": request.Provider,
		"risk_score":      riskAssessment.Score,
		"risk_level":      riskAssessment.RiskLevel,
		"geolocation":     riskAssessment.Geolocation,
		"device_info":     request.DeviceInfo,
	})

	// Create session in database
	if err := um.sessionRepo.Create(ctx, session); err != nil {
		return nil, fmt.Errorf("failed to create session: %w", err)
	}

	// Publish login event
	um.eventPublisher.PublishUserLoggedIn(ctx, user.ID.String(), map[string]interface{}{
		"session_id":      session.ID,
		"oauth2_provider": request.Provider,
		"ip_address":      request.IPAddress.String(),
		"user_agent":      request.UserAgent,
		"risk_assessment": riskAssessment,
	})

	return session, nil
}

// LinkOAuth2Provider links an OAuth2 provider to existing user
func (um *OAuth2UserManager) LinkOAuth2Provider(ctx context.Context, userID, provider string, userInfo *OAuth2UserInfo) error {
	return um.transactionMgr.ExecuteInTransaction(ctx, func(ctx context.Context) error {
		user, err := um.userRepo.GetByID(ctx, userID)
		if err != nil {
			return fmt.Errorf("user not found: %w", err)
		}

		// Add OAuth2 provider to user
		if err := user.LinkOAuth2Provider(provider, userInfo.ID, userInfo.Email); err != nil {
			return fmt.Errorf("failed to link OAuth2 provider: %w", err)
		}

		// Update user in database
		if err := um.userRepo.Update(ctx, user); err != nil {
			return fmt.Errorf("failed to update user: %w", err)
		}

		// Publish linking event
		return um.eventPublisher.PublishOAuth2Linked(ctx, userID, provider, map[string]interface{}{
			"provider_id": userInfo.ID,
			"email":       userInfo.Email,
		})
	})
}

// UnlinkOAuth2Provider removes OAuth2 provider from user
func (um *OAuth2UserManager) UnlinkOAuth2Provider(ctx context.Context, userID, provider string) error {
	return um.transactionMgr.ExecuteInTransaction(ctx, func(ctx context.Context) error {
		user, err := um.userRepo.GetByID(ctx, userID)
		if err != nil {
			return fmt.Errorf("user not found: %w", err)
		}

		// Check if user has password or other auth methods
		if !user.CanUnlinkOAuth2Provider(provider) {
			return fmt.Errorf("cannot unlink OAuth2 provider - no alternative authentication method")
		}

		// Remove OAuth2 provider from user
		if err := user.UnlinkOAuth2Provider(provider); err != nil {
			return fmt.Errorf("failed to unlink OAuth2 provider: %w", err)
		}

		// Update user in database
		if err := um.userRepo.Update(ctx, user); err != nil {
			return fmt.Errorf("failed to update user: %w", err)
		}

		// Publish unlinking event
		return um.eventPublisher.PublishOAuth2Unlinked(ctx, userID, provider, map[string]interface{}{
			"provider": provider,
		})
	})
}

// Helper methods for security manager

func (sm *OAuth2SecurityManager) isAnomalousUserAgent(userAgent string) bool {
	// Simple heuristics for anomalous user agents
	if userAgent == "" {
		return true
	}

	// Check for common bot patterns
	botPatterns := []string{"bot", "crawler", "spider", "scraper"}
	lowerUA := strings.ToLower(userAgent)
	for _, pattern := range botPatterns {
		if strings.Contains(lowerUA, pattern) {
			return true
		}
	}

	return false
}

func (sm *OAuth2SecurityManager) calculateRiskLevel(score float64) string {
	switch {
	case score >= 0.8:
		return "HIGH"
	case score >= 0.5:
		return "MEDIUM"
	case score >= 0.2:
		return "LOW"
	default:
		return "MINIMAL"
	}
}

func (sm *OAuth2SecurityManager) assessEventRisk(eventType string, data map[string]interface{}) entities.RiskLevel {
	// Assess risk based on event type and data
	switch eventType {
	case "oauth2_login_failed", "oauth2_suspicious_activity":
		return entities.RiskHigh
	case "oauth2_new_device", "oauth2_location_change":
		return entities.RiskMedium
	case "oauth2_login_success", "oauth2_provider_linked":
		return entities.RiskLow
	default:
		return entities.RiskMinimal
	}
}

func (sm *OAuth2SecurityManager) isValidProvider(provider string) bool {
	validProviders := []string{"google", "github", "microsoft", "discord", "slack"}
	for _, valid := range validProviders {
		if provider == valid {
			return true
		}
	}
	return false
}

func (sm *OAuth2SecurityManager) isValidRedirectURI(uri string) bool {
	// Implement redirect URI validation logic
	// For now, just check it's not empty and starts with https
	return uri != "" && strings.HasPrefix(uri, "https://")
}

// Helper methods for user manager

func (um *OAuth2UserManager) createUserFromOAuth2(ctx context.Context, userInfo *OAuth2UserInfo, provider string) (*entities.User, error) {
	return um.transactionMgr.ExecuteInTransaction(ctx, func(ctx context.Context) (*entities.User, error) {
		// Create new user entity
		user, err := entities.NewUser(
			userInfo.Email,
			userInfo.Username,
			"", // No password for OAuth2-only users
			entities.UserStatusActive,
		)
		if err != nil {
			return nil, fmt.Errorf("failed to create user entity: %w", err)
		}

		// Set additional user information from OAuth2
		user.FirstName = userInfo.FirstName
		user.LastName = userInfo.LastName
		user.DisplayName = userInfo.DisplayName
		user.Avatar = userInfo.Avatar
		user.EmailVerified = userInfo.Verified

		// Link OAuth2 provider
		if err := user.LinkOAuth2Provider(provider, userInfo.ID, userInfo.Email); err != nil {
			return nil, fmt.Errorf("failed to link OAuth2 provider: %w", err)
		}

		// Create user in database
		if err := um.userRepo.Create(ctx, user); err != nil {
			return nil, fmt.Errorf("failed to create user in database: %w", err)
		}

		// Publish user registration event
		um.eventPublisher.PublishUserRegistered(ctx, user.ID.String(), map[string]interface{}{
			"oauth2_provider": provider,
			"email":           userInfo.Email,
			"username":        userInfo.Username,
		})

		return user, nil
	})
}

func (um *OAuth2UserManager) linkOAuth2Provider(ctx context.Context, user *entities.User, userInfo *OAuth2UserInfo, provider string) error {
	// Check if provider is already linked
	if user.HasOAuth2Provider(provider) {
		return nil // Already linked, nothing to do
	}

	// Link the provider
	if err := user.LinkOAuth2Provider(provider, userInfo.ID, userInfo.Email); err != nil {
		return fmt.Errorf("failed to link OAuth2 provider: %w", err)
	}

	// Update user in database
	return um.userRepo.Update(ctx, user)
}

// Context helper functions
func getIPFromContext(ctx context.Context) net.IP {
	if ip, ok := ctx.Value("ip_address").(net.IP); ok {
		return ip
	}
	return nil
}

func getUserAgentFromContext(ctx context.Context) string {
	if ua, ok := ctx.Value("user_agent").(string); ok {
		return ua
	}
	return ""
}
