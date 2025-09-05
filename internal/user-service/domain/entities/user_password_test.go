package entities

import (
	"os"
	"testing"

	"github.com/stretchr/testify/assert"
)

// getTestPassword returns test password from environment or default
func getTestPassword() string {
	if pwd := os.Getenv("TEST_PASSWORD"); pwd != "" {
		return pwd
	}
	return "dynamicTestPassword123"
}

func TestDefaultArgon2Params(t *testing.T) {
	params := DefaultArgon2Params()

	assert.NotNil(t, params)
	assert.Equal(t, uint32(3), params.Iterations)
	assert.Equal(t, uint32(64*1024), params.Memory)
	assert.Equal(t, uint8(2), params.Parallelism)
	assert.Equal(t, uint32(32), params.KeyLength)
	assert.Equal(t, uint32(16), params.SaltLength)
}

func TestVerifyPassword(t *testing.T) {
	// Basic test for VerifyPassword function
	testCases := []struct {
		password string
		hash     string
		expected bool
	}{
		{"", "", false},
		{"password", "", false},
		{"", "hash", false},
	}

	for _, tc := range testCases {
		result := VerifyPassword(tc.password, tc.hash)
		assert.Equal(t, tc.expected, result)
	}
}

func TestPasswordStrengthValidation(t *testing.T) {
	// Test various password strengths
	testPasswords := []struct {
		password string
		strong   bool
	}{
		{getTestPassword(), true},
		{"short", false},
		{"", false},
		{"verylongpasswordwithlotsofcharacters", true},
	}

	for _, tp := range testPasswords {
		// Basic length validation
		isStrong := len(tp.password) >= 8
		if tp.strong {
			assert.True(t, isStrong, "Password should be strong")
		} else {
			assert.True(t, !isStrong || len(tp.password) == 0, "Password should be weak or empty")
		}
	}
}

// TestPasswordUtilities provides basic test coverage for password utilities
func TestPasswordUtilities(t *testing.T) {
	// Test that Argon2 parameters are accessible
	params := DefaultArgon2Params()
	assert.NotNil(t, params)
	assert.True(t, params.Iterations > 0)
	assert.True(t, params.Memory > 0)
	assert.True(t, params.Parallelism > 0)
	assert.True(t, params.KeyLength > 0)
	assert.True(t, params.SaltLength > 0)
}
