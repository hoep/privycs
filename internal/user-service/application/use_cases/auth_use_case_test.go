package use_cases

import (
	"context"
	"net"
	"os"
	"testing"

	"github.com/hoep/privycs/internal/user-service/domain/entities"
)

// getTestIP returns test IP from environment or RFC 5737 reserved range
func getTestIP() string {
	if ip := os.Getenv("TEST_IP"); ip != "" {
		return ip
	}
	return "203.0.113.1" // RFC 5737 TEST-NET-3
}

func TestAuthUseCase_Login(t *testing.T) {
	userRepo := NewMockUserRepository()
	sessionRepo := NewMockSessionRepository()
	auditRepo := NewMockAuditLogRepository()
	cacheRepo := NewMockCacheRepository()
	transactionMgr := NewMockTransactionManager()
	eventPublisher := &MockEventPublisher{}
	validator := &MockValidator{}
	mfaService := &MockMFAService{}
	geoService := &MockGeoLocationService{}

	authUseCase := NewAuthUseCase(
		userRepo, sessionRepo, auditRepo, cacheRepo, transactionMgr,
		eventPublisher, validator, mfaService, geoService,
	)

	user, _ := entities.NewUser(entities.UserCreation{
		Email:    "test@example.com",
		Username: "testuser",
	})
	user.SetPassword("password123")
	userRepo.AddUser(user)

	req := &LoginRequest{
		Email:    "test@example.com",
		Password: "password123",
		RequestContext: RequestContext{
			IPAddress: net.ParseIP(getTestIP()),
			UserAgent: "Test Agent",
		},
	}

	ctx := context.Background()
	result, err := authUseCase.Login(ctx, req)

	if err != nil {
		t.Fatalf("Login failed: %v", err)
	}
	if result == nil {
		t.Fatal("Login result is nil")
	}
	if result.User.Email != "test@example.com" {
		t.Errorf("Expected email test@example.com, got %s", result.User.Email)
	}
}

func TestAuthUseCase_LoginInvalidCredentials(t *testing.T) {
	userRepo := NewMockUserRepository()
	sessionRepo := NewMockSessionRepository()
	auditRepo := NewMockAuditLogRepository()
	cacheRepo := NewMockCacheRepository()
	transactionMgr := NewMockTransactionManager()
	eventPublisher := &MockEventPublisher{}
	validator := &MockValidator{}
	mfaService := &MockMFAService{}
	geoService := &MockGeoLocationService{}

	authUseCase := NewAuthUseCase(
		userRepo, sessionRepo, auditRepo, cacheRepo, transactionMgr,
		eventPublisher, validator, mfaService, geoService,
	)

	req := &LoginRequest{
		Email:    "nonexistent@example.com",
		Password: "wrongpassword",
		RequestContext: RequestContext{
			IPAddress: net.ParseIP(getTestIP()),
			UserAgent: "Test Agent",
		},
	}

	ctx := context.Background()
	result, err := authUseCase.Login(ctx, req)

	if err == nil {
		t.Fatal("Expected error for invalid credentials")
	}
	if result != nil {
		t.Fatal("Expected nil result for invalid credentials")
	}
}
