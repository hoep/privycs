package container

import (
	"context"
	"testing"
	"time"

	"github.com/hoep/privycs/internal/api-gateway/domain/entities"
	"github.com/hoep/privycs/internal/api-gateway/domain/services"
)

func TestNewContainer(t *testing.T) {
	securityConfig := CreateDefaultSecurityConfig()
	container := NewContainer(securityConfig)

	if container == nil {
		t.Fatal("NewContainer() returned nil")
	}

	// Test that all dependencies are wired
	if container.KeyRepository == nil {
		t.Error("KeyRepository not wired")
	}
	if container.KeyManager == nil {
		t.Error("KeyManager not wired")
	}
	if container.TokenService == nil {
		t.Error("TokenService not wired")
	}
	if container.ValidationService == nil {
		t.Error("ValidationService not wired")
	}
	if container.AuthUseCases == nil {
		t.Error("AuthUseCases not wired")
	}
	if container.ValidationUseCases == nil {
		t.Error("ValidationUseCases not wired")
	}
	if container.AuthMiddleware == nil {
		t.Error("AuthMiddleware not wired")
	}
	if container.ValidationMiddleware == nil {
		t.Error("ValidationMiddleware not wired")
	}
}

func TestContainerTokenGeneration(t *testing.T) {
	securityConfig := CreateDefaultSecurityConfig()
	container := NewContainer(securityConfig)

	if err := container.InitializeServices(); err != nil {
		t.Fatalf("Failed to initialize services: %v", err)
	}

	// Test token generation through use case
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	tokenRequest := services.TokenRequest{
		UserID:      "user123",
		Username:    "testuser",
		Email:       "test@example.com",
		Roles:       []string{"user"},
		Permissions: []string{"read"},
		MFAVerified: true,
	}

	token, err := container.GetAuthUseCases().GenerateTokenUseCase(ctx, tokenRequest)
	if err != nil {
		t.Fatalf("Failed to generate token: %v", err)
	}

	if token == nil {
		t.Error("Generated token is nil")
	}

	if token.Value == "" {
		t.Error("Generated token value is empty")
	}

	if token.UserID != tokenRequest.UserID {
		t.Error("Token user ID doesn't match request")
	}
}

func TestContainerTokenValidation(t *testing.T) {
	securityConfig := CreateDefaultSecurityConfig()
	container := NewContainer(securityConfig)

	if err := container.InitializeServices(); err != nil {
		t.Fatalf("Failed to initialize services: %v", err)
	}

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	// Generate token first
	tokenRequest := services.TokenRequest{
		UserID:      "user123",
		Username:    "testuser",
		Email:       "test@example.com",
		Roles:       []string{"user"},
		Permissions: []string{"read"},
		MFAVerified: true,
	}

	token, err := container.GetAuthUseCases().GenerateTokenUseCase(ctx, tokenRequest)
	if err != nil {
		t.Fatalf("Failed to generate token: %v", err)
	}

	// Validate token
	claims, err := container.GetAuthUseCases().ValidateTokenUseCase(ctx, token.Value)
	if err != nil {
		t.Fatalf("Failed to validate token: %v", err)
	}

	if claims.UserID != tokenRequest.UserID {
		t.Error("Validated claims user ID doesn't match")
	}

	if claims.Username != tokenRequest.Username {
		t.Error("Validated claims username doesn't match")
	}
}

func TestContainerValidation(t *testing.T) {
	securityConfig := CreateDefaultSecurityConfig()
	container := NewContainer(securityConfig)

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	// Test validation use case
	data := map[string]interface{}{
		"name":  "test user",
		"email": "test@example.com",
		"age":   25,
	}

	rules := []entities.ValidationRule{
		{
			Field:    "name",
			Type:     "required",
			DataType: "string",
			Constraints: entities.Constraints{
				MinLength: 2,
				MaxLength: 100,
			},
		},
		{
			Field:    "email",
			Type:     "required",
			DataType: "email",
		},
		{
			Field:    "age",
			Type:     "optional",
			DataType: "int",
			Constraints: entities.Constraints{
				Min: 18,
				Max: 120,
			},
		},
	}

	result, err := container.GetValidationUseCases().ValidateRequestUseCase(ctx, data, rules)
	if err != nil {
		t.Fatalf("Validation failed with error: %v", err)
	}

	if !result.Valid {
		t.Error("Validation should have passed")
		for _, err := range result.Errors {
			t.Errorf("Validation error: %s - %s", err.Field, err.Message)
		}
	}

	if len(result.Data) == 0 {
		t.Error("Validated data should not be empty")
	}
}

func TestContainerValidationFailure(t *testing.T) {
	securityConfig := CreateDefaultSecurityConfig()
	container := NewContainer(securityConfig)

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	// Test validation with invalid data
	data := map[string]interface{}{
		"name":  "",              // Empty name should fail
		"email": "invalid-email", // Invalid email should fail
		"age":   15,              // Age below minimum should fail
	}

	rules := []entities.ValidationRule{
		{
			Field:    "name",
			Type:     "required",
			DataType: "string",
			Constraints: entities.Constraints{
				MinLength: 2,
			},
		},
		{
			Field:    "email",
			Type:     "required",
			DataType: "email",
		},
		{
			Field:    "age",
			Type:     "required",
			DataType: "int",
			Constraints: entities.Constraints{
				Min: 18,
			},
		},
	}

	result, err := container.GetValidationUseCases().ValidateRequestUseCase(ctx, data, rules)
	if err != nil {
		t.Fatalf("Validation failed with error: %v", err)
	}

	if result.Valid {
		t.Error("Validation should have failed")
	}

	if len(result.Errors) == 0 {
		t.Error("Should have validation errors")
	}

	// Check that we have errors for all three fields
	expectedErrors := []string{"name", "email", "age"}
	errorFields := make(map[string]bool)
	for _, err := range result.Errors {
		errorFields[err.Field] = true
	}

	for _, expectedField := range expectedErrors {
		if !errorFields[expectedField] {
			t.Errorf("Expected validation error for field: %s", expectedField)
		}
	}
}

func TestCreateDefaultSecurityConfig(t *testing.T) {
	config := CreateDefaultSecurityConfig()

	if config == nil {
		t.Fatal("CreateDefaultSecurityConfig() returned nil")
	}

	if config.JWT.Secret == "" {
		t.Error("JWTSecret should not be empty")
	}

	if config.JWT.KeyPath == "" {
		t.Error("JWTKeyPath should not be empty")
	}

	if config.JWT.TokenExpiry == 0 {
		t.Error("TokenExpiry should not be zero")
	}

	if config.HTTPSecurity.Headers == nil {
		t.Error("Headers map should be initialized")
	}
}

func TestContainerGetters(t *testing.T) {
	securityConfig := CreateDefaultSecurityConfig()
	container := NewContainer(securityConfig)

	// Test all getter methods
	if container.GetAuthMiddleware() == nil {
		t.Error("GetAuthMiddleware() returned nil")
	}

	if container.GetValidationMiddleware() == nil {
		t.Error("GetValidationMiddleware() returned nil")
	}

	if container.GetAuthUseCases() == nil {
		t.Error("GetAuthUseCases() returned nil")
	}

	if container.GetValidationUseCases() == nil {
		t.Error("GetValidationUseCases() returned nil")
	}

	if container.GetTokenService() == nil {
		t.Error("GetTokenService() returned nil")
	}

	if container.GetValidationService() == nil {
		t.Error("GetValidationService() returned nil")
	}
}
