package auth

import (
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/hoep/privycs/internal/api-gateway/config"
)

func TestNewJWTManager(t *testing.T) {
	tempDir := t.TempDir()

	securityConfig := &config.SecurityConfig{
		JWT: config.JWTConfig{
			Secret:      "test-secret-key",
			KeyPath:     tempDir,
			TokenExpiry: 15 * time.Minute,
		},
		Authentication: config.AuthenticationConfig{
			MFARequired: false,
		},
	}

	manager, err := NewJWTManager(securityConfig)
	if err != nil {
		t.Fatalf("NewJWTManager() error = %v", err)
	}

	if manager == nil {
		t.Fatal("NewJWTManager() returned nil")
	}

	// Verify RSA keys were generated
	if manager.privateKey == nil {
		t.Error("Private key was not generated")
	}
	if manager.publicKey == nil {
		t.Error("Public key was not generated")
	}

	// Verify key files exist
	privateKeyPath := filepath.Join(tempDir, "private.pem")
	publicKeyPath := filepath.Join(tempDir, "public.pem")

	if _, err := os.Stat(privateKeyPath); os.IsNotExist(err) {
		t.Error("Private key file was not created")
	}
	if _, err := os.Stat(publicKeyPath); os.IsNotExist(err) {
		t.Error("Public key file was not created")
	}
}

func TestGenerateToken(t *testing.T) {
	tempDir := t.TempDir()

	securityConfig := &config.SecurityConfig{
		JWT: config.JWTConfig{
			Secret:      "test-secret",
			KeyPath:     tempDir,
			TokenExpiry: 15 * time.Minute,
		},
		Authentication: config.AuthenticationConfig{
			MFARequired: false,
		},
	}

	manager, err := NewJWTManager(securityConfig)
	if err != nil {
		t.Fatalf("NewJWTManager() error = %v", err)
	}

	tests := []struct {
		name    string
		request TokenRequest
		wantErr bool
	}{
		{
			name: "valid token request",
			request: TokenRequest{
				UserID:      "user123",
				Username:    "testuser",
				Email:       "test@example.com",
				Roles:       []string{"user", "admin"},
				Permissions: []string{"read", "write"},
				MFAVerified: true,
			},
			wantErr: false,
		},
		{
			name: "empty user ID - JWT still generates (no validation)",
			request: TokenRequest{
				UserID:   "",
				Username: "testuser",
				Email:    "test@example.com",
			},
			wantErr: false, // JWT manager doesn't validate input
		},
		{
			name: "empty username - JWT still generates (no validation)",
			request: TokenRequest{
				UserID:   "user123",
				Username: "",
				Email:    "test@example.com",
			},
			wantErr: false, // JWT manager doesn't validate input
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			token, err := manager.GenerateToken(tt.request)
			if (err != nil) != tt.wantErr {
				t.Errorf("GenerateToken() error = %v, wantErr %v", err, tt.wantErr)
				return
			}
			if !tt.wantErr && len(token) == 0 {
				t.Error("GenerateToken() returned empty token")
			}
		})
	}
}

func TestValidateToken(t *testing.T) {
	tempDir := t.TempDir()

	securityConfig := &config.SecurityConfig{
		JWT: config.JWTConfig{
			Secret:      "test-secret",
			KeyPath:     tempDir,
			TokenExpiry: 15 * time.Minute,
		},
		Authentication: config.AuthenticationConfig{
			MFARequired: false,
		},
	}

	manager, err := NewJWTManager(securityConfig)
	if err != nil {
		t.Fatalf("NewJWTManager() error = %v", err)
	}

	// Generate a valid token first
	request := TokenRequest{
		UserID:      "user123",
		Username:    "testuser",
		Email:       "test@example.com",
		Roles:       []string{"user"},
		Permissions: []string{"read"},
		MFAVerified: true,
	}

	token, err := manager.GenerateToken(request)
	if err != nil {
		t.Fatalf("Failed to generate token for test: %v", err)
	}

	tests := []struct {
		name       string
		token      string
		wantErr    bool
		wantClaims bool
	}{
		{
			name:       "valid token",
			token:      token,
			wantErr:    false,
			wantClaims: true,
		},
		{
			name:       "empty token",
			token:      "",
			wantErr:    true,
			wantClaims: false,
		},
		{
			name:       "invalid token",
			token:      "invalid.token.here",
			wantErr:    true,
			wantClaims: false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			claims, err := manager.ValidateToken(tt.token)
			if (err != nil) != tt.wantErr {
				t.Errorf("ValidateToken() error = %v, wantErr %v", err, tt.wantErr)
				return
			}
			if tt.wantClaims && claims == nil {
				t.Error("ValidateToken() should return claims but got nil")
			}
			if !tt.wantClaims && claims != nil {
				t.Error("ValidateToken() should not return claims")
			}
		})
	}
}

// RefreshToken functionality is not implemented in the current JWT manager

// generateRSAKeys is a private method and key generation is tested through NewJWTManager

func TestMiddleware(t *testing.T) {
	tempDir := t.TempDir()

	securityConfig := &config.SecurityConfig{
		JWT: config.JWTConfig{
			Secret:      "test-secret",
			KeyPath:     tempDir,
			TokenExpiry: 15 * time.Minute,
		},
		Authentication: config.AuthenticationConfig{
			MFARequired: false,
		},
	}

	manager, err := NewJWTManager(securityConfig)
	if err != nil {
		t.Fatalf("NewJWTManager() error = %v", err)
	}

	middleware := manager.Middleware()
	if middleware == nil {
		t.Error("Middleware() returned nil")
	}

	// More detailed middleware testing would require Fiber context mocking
	// which is complex for this basic test suite
}

// TokenRequest validation is handled internally by GenerateToken method
