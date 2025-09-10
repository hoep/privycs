package container

import (
	"time"

	"github.com/hoep/privycs/internal/api-gateway/application/use_cases"
	"github.com/hoep/privycs/internal/api-gateway/config"
	"github.com/hoep/privycs/internal/api-gateway/domain/repositories"
	"github.com/hoep/privycs/internal/api-gateway/domain/services"
	"github.com/hoep/privycs/internal/api-gateway/infrastructure/crypto"
	fiberInfra "github.com/hoep/privycs/internal/api-gateway/infrastructure/fiber"
	"github.com/hoep/privycs/internal/api-gateway/infrastructure/persistence"
	"github.com/hoep/privycs/internal/api-gateway/infrastructure/validation"
)

// Container holds all application dependencies
type Container struct {
	// Configuration
	SecurityConfig *config.SecurityConfig

	// Repositories
	KeyRepository     repositories.KeyRepository
	SessionRepository repositories.SessionRepository

	// Services
	KeyManager        services.KeyManager
	TokenService      services.TokenService
	ValidationService services.ValidationService
	PatternMatcher    services.PatternMatcher
	ValueProcessor    services.ValueProcessor

	// Use Cases
	AuthUseCases       *use_cases.AuthUseCases
	ValidationUseCases *use_cases.ValidationUseCases

	// Middleware
	AuthMiddleware       *fiberInfra.AuthMiddleware
	ValidationMiddleware *fiberInfra.ValidationMiddleware
}

// NewContainer creates and wires all dependencies using Clean Architecture
func NewContainer(securityConfig *config.SecurityConfig) *Container {
	container := &Container{
		SecurityConfig: securityConfig,
	}

	// Wire dependencies layer by layer
	container.wireRepositories()
	container.wireServices()
	container.wireUseCases()
	container.wireMiddleware()

	return container
}

// wireRepositories initializes repository implementations
func (c *Container) wireRepositories() {
	// File-based key repository for RSA key storage
	c.KeyRepository = persistence.NewFileKeyRepository()

	// In-memory session repository for testing/demo
	c.SessionRepository = persistence.NewMemorySessionRepository()
}

// wireServices initializes service implementations
func (c *Container) wireServices() {
	// Cryptographic services
	c.KeyManager = crypto.NewKeyManager(c.KeyRepository, c.SecurityConfig.JWT.KeyPath)
	c.TokenService = crypto.NewTokenService(c.KeyManager, c.SecurityConfig.JWT.TokenExpiry)

	// Validation services
	c.PatternMatcher = validation.NewPatternMatcher()
	c.ValueProcessor = validation.NewValueProcessor()
	c.ValidationService = validation.NewValidationService(c.PatternMatcher, c.ValueProcessor)
}

// wireUseCases initializes use case implementations
func (c *Container) wireUseCases() {
	// Authentication use cases
	c.AuthUseCases = use_cases.NewAuthUseCases(
		c.TokenService,
		c.SessionRepository,
		c.KeyManager,
		c.SecurityConfig.JWT.TokenExpiry,
		c.SecurityConfig.Authentication.MFARequired,
	)

	// Validation use cases
	c.ValidationUseCases = use_cases.NewValidationUseCases(
		c.ValidationService,
		c.ValueProcessor,
		c.PatternMatcher,
	)
}

// wireMiddleware initializes Fiber middleware
func (c *Container) wireMiddleware() {
	// Authentication middleware
	c.AuthMiddleware = fiberInfra.NewAuthMiddleware(c.AuthUseCases)

	// Validation middleware
	c.ValidationMiddleware = fiberInfra.NewValidationMiddleware(c.ValidationUseCases)
}

// GetAuthMiddleware returns authentication middleware for Fiber
func (c *Container) GetAuthMiddleware() *fiberInfra.AuthMiddleware {
	return c.AuthMiddleware
}

// GetValidationMiddleware returns validation middleware for Fiber
func (c *Container) GetValidationMiddleware() *fiberInfra.ValidationMiddleware {
	return c.ValidationMiddleware
}

// GetAuthUseCases returns authentication use cases
func (c *Container) GetAuthUseCases() *use_cases.AuthUseCases {
	return c.AuthUseCases
}

// GetValidationUseCases returns validation use cases
func (c *Container) GetValidationUseCases() *use_cases.ValidationUseCases {
	return c.ValidationUseCases
}

// GetTokenService returns token service for manual token operations
func (c *Container) GetTokenService() services.TokenService {
	return c.TokenService
}

// GetValidationService returns validation service for manual validation
func (c *Container) GetValidationService() services.ValidationService {
	return c.ValidationService
}

// InitializeServices initializes all services (loads keys, etc.)
func (c *Container) InitializeServices() error {
	// Initialize key manager (load or generate keys)
	return c.KeyManager.LoadKeys(nil) // TODO: pass proper context
}

// CreateDefaultSecurityConfig creates default security configuration for testing
func CreateDefaultSecurityConfig() *config.SecurityConfig {
	return &config.SecurityConfig{
		JWT: config.JWTConfig{
			Secret:      "default-jwt-secret-key",
			KeyPath:     "/tmp/privycs-keys",
			TokenExpiry: 15 * time.Minute,
		},
		Authentication: config.AuthenticationConfig{
			MFARequired: false,
		},
		HTTPSecurity: config.HTTPSecurityConfig{
			Headers: make(map[string]string),
		},
	}
}
