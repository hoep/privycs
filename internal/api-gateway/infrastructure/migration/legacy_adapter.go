package migration

import (
	"context"
	"time"

	"github.com/gofiber/fiber/v2"

	"github.com/hoep/privycs/internal/api-gateway/config"
	"github.com/hoep/privycs/internal/api-gateway/domain/entities"
	"github.com/hoep/privycs/internal/api-gateway/domain/services"
	"github.com/hoep/privycs/internal/api-gateway/infrastructure/auth"
	"github.com/hoep/privycs/internal/api-gateway/infrastructure/container"
	"github.com/hoep/privycs/internal/api-gateway/infrastructure/validation"
)

// LegacyJWTManagerAdapter adapts old JWTManager to new Clean Architecture
// DEPRECATED: Use container.Container with proper dependency injection instead
type LegacyJWTManagerAdapter struct {
	legacyJWTManager *auth.JWTManager
	container        *container.Container
}

// NewLegacyJWTManagerAdapter creates adapter for gradual migration
// DEPRECATED: Use container.NewContainer() directly
func NewLegacyJWTManagerAdapter(securityConfig *config.SecurityConfig) (*LegacyJWTManagerAdapter, error) {
	// Create legacy JWT manager
	legacyManager, err := auth.NewJWTManager(securityConfig)
	if err != nil {
		return nil, err
	}

	// Create new container-based architecture
	container := container.NewContainer(securityConfig)
	if err := container.InitializeServices(); err != nil {
		return nil, err
	}

	return &LegacyJWTManagerAdapter{
		legacyJWTManager: legacyManager,
		container:        container,
	}, nil
}

// GenerateToken generates JWT token using new architecture
func (adapter *LegacyJWTManagerAdapter) GenerateToken(req auth.TokenRequest) (string, error) {
	// Convert legacy request to new format
	newReq := services.TokenRequest{
		UserID:      req.UserID,
		Username:    req.Username,
		Email:       req.Email,
		Roles:       req.Roles,
		Permissions: req.Permissions,
		MFAVerified: req.MFAVerified,
	}

	// Use new use case
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	token, err := adapter.container.GetAuthUseCases().GenerateTokenUseCase(ctx, newReq)
	if err != nil {
		return "", err
	}

	return token.Value, nil
}

// ValidateToken validates JWT token using new architecture
func (adapter *LegacyJWTManagerAdapter) ValidateToken(tokenString string) (*auth.Claims, error) {
	// Use new use case
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	claims, err := adapter.container.GetAuthUseCases().ValidateTokenUseCase(ctx, tokenString)
	if err != nil {
		return nil, err
	}

	// Convert new claims to legacy format
	return &auth.Claims{
		UserID:      claims.UserID,
		Username:    claims.Username,
		Email:       claims.Email,
		Roles:       claims.Roles,
		Permissions: claims.Permissions,
		MFAVerified: claims.MFAVerified,
		SessionID:   claims.SessionID,
	}, nil
}

// Middleware returns new Clean Architecture middleware
func (adapter *LegacyJWTManagerAdapter) Middleware() fiber.Handler {
	return adapter.container.GetAuthMiddleware().RequiredAuth()
}

// OptionalMiddleware returns optional authentication middleware
func (adapter *LegacyJWTManagerAdapter) OptionalMiddleware() fiber.Handler {
	return adapter.container.GetAuthMiddleware().OptionalAuth()
}

// RequirePermission returns permission-based middleware
func (adapter *LegacyJWTManagerAdapter) RequirePermission(permission string) fiber.Handler {
	return adapter.container.GetAuthMiddleware().RequirePermission(permission)
}

// RequireRole returns role-based middleware
func (adapter *LegacyJWTManagerAdapter) RequireRole(role string) fiber.Handler {
	return adapter.container.GetAuthMiddleware().RequireRole(role)
}

// GetContainer returns the new Clean Architecture container
func (adapter *LegacyJWTManagerAdapter) GetContainer() *container.Container {
	return adapter.container
}

// LegacyValidatorAdapter adapts old Validator to new Clean Architecture
// DEPRECATED: Use container.Container with proper dependency injection instead
type LegacyValidatorAdapter struct {
	legacyValidator *validation.Validator
	container       *container.Container
}

// NewLegacyValidatorAdapter creates adapter for gradual migration
// DEPRECATED: Use container.NewContainer() directly
func NewLegacyValidatorAdapter(securityConfig *config.SecurityConfig) *LegacyValidatorAdapter {
	// Create legacy validator
	legacyValidator := validation.NewValidator()

	// Create new container-based architecture
	container := container.NewContainer(securityConfig)

	return &LegacyValidatorAdapter{
		legacyValidator: legacyValidator,
		container:       container,
	}
}

// ValidateRequest validates request using new architecture
func (adapter *LegacyValidatorAdapter) ValidateRequest(
	data map[string]interface{},
	rules []validation.ValidationRule,
) *validation.ValidationResult {
	// Convert legacy rules to new format
	newRules := make([]entities.ValidationRule, len(rules))
	for i, rule := range rules {
		newRules[i] = entities.ValidationRule{
			Field:    rule.Field,
			Type:     rule.Type,
			DataType: rule.DataType,
			Constraints: entities.Constraints{
				MinLength: rule.Constraints.MinLength,
				MaxLength: rule.Constraints.MaxLength,
				Min:       rule.Constraints.Min,
				Max:       rule.Constraints.Max,
				Pattern:   rule.Constraints.Pattern,
			},
			Options:     rule.Options,
			Condition:   rule.Condition,
			Default:     rule.Default,
			Description: rule.Description,
		}
	}

	// Use new use case
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	result, err := adapter.container.GetValidationUseCases().ValidateRequestUseCase(ctx, data, newRules)
	if err != nil {
		// Return error result
		return &validation.ValidationResult{
			Valid: false,
			Errors: []validation.ValidationError{{
				Field:   "validation",
				Message: err.Error(),
			}},
			Data: make(map[string]interface{}),
		}
	}

	// Convert new result to legacy format
	legacyErrors := make([]validation.ValidationError, len(result.Errors))
	for i, err := range result.Errors {
		legacyErrors[i] = validation.ValidationError{
			Field:   err.Field,
			Message: err.Message,
			Value:   err.Value,
		}
	}

	return &validation.ValidationResult{
		Valid:  result.Valid,
		Errors: legacyErrors,
		Data:   result.Data,
	}
}

// Middleware returns new Clean Architecture validation middleware
func (adapter *LegacyValidatorAdapter) Middleware(rules []validation.ValidationRule) fiber.Handler {
	// Convert legacy rules to new format
	newRules := make([]entities.ValidationRule, len(rules))
	for i, rule := range rules {
		newRules[i] = entities.ValidationRule{
			Field:    rule.Field,
			Type:     rule.Type,
			DataType: rule.DataType,
			Constraints: entities.Constraints{
				MinLength: rule.Constraints.MinLength,
				MaxLength: rule.Constraints.MaxLength,
				Min:       rule.Constraints.Min,
				Max:       rule.Constraints.Max,
				Pattern:   rule.Constraints.Pattern,
			},
			Options:     rule.Options,
			Condition:   rule.Condition,
			Default:     rule.Default,
			Description: rule.Description,
		}
	}

	return adapter.container.GetValidationMiddleware().ValidateRequest(newRules)
}

// GetContainer returns the new Clean Architecture container
func (adapter *LegacyValidatorAdapter) GetContainer() *container.Container {
	return adapter.container
}

// MIGRATION GUIDE:
//
// OLD CODE:
//   jwtManager, _ := auth.NewJWTManager(securityConfig)
//   app.Use("/protected", jwtManager.Middleware())
//   validator := validation.NewValidator()
//   app.Use(validator.Middleware(rules))
//
// NEW CODE:
//   container := container.NewContainer(securityConfig)
//   container.InitializeServices()
//   authMiddleware := container.GetAuthMiddleware()
//   validationMiddleware := container.GetValidationMiddleware()
//   app.Use("/protected", authMiddleware.RequiredAuth())
//   app.Use(validationMiddleware.ValidateRequest(rules))
//
// GRADUAL MIGRATION:
//   adapter, _ := migration.NewLegacyJWTManagerAdapter(securityConfig)
//   app.Use("/protected", adapter.Middleware()) // Uses new architecture internally
//   // Later: container := adapter.GetContainer() // Access to full new architecture
