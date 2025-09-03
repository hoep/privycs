package services

import (
	"context"

	"github.com/hoep/privycs/internal/api-gateway/domain/entities"
)

// ValidationService defines interface for request validation
type ValidationService interface {
	// ValidateRequest validates data against rules
	ValidateRequest(ctx context.Context, data map[string]interface{}, rules []entities.ValidationRule) (*entities.ValidationResult, error)

	// ValidateField validates a single field value
	ValidateField(ctx context.Context, fieldName string, value interface{}, rule entities.ValidationRule) error

	// ValidateDataType checks if value matches expected data type
	ValidateDataType(ctx context.Context, fieldName string, value interface{}, dataType string) error

	// EvaluateCondition evaluates conditional validation rules
	EvaluateCondition(ctx context.Context, data map[string]interface{}, condition string) (bool, error)
}

// ValueProcessor defines interface for value processing
type ValueProcessor interface {
	// IsEmpty checks if value is empty
	IsEmpty(value interface{}) bool

	// IsNumeric checks if value is numeric
	IsNumeric(value interface{}) bool

	// IsInteger checks if value is integer
	IsInteger(value interface{}) bool

	// GetNumericValue converts value to float64
	GetNumericValue(value interface{}) (float64, bool)

	// SanitizeString sanitizes string input
	SanitizeString(input string) string
}

// PatternMatcher defines interface for pattern matching
type PatternMatcher interface {
	// MatchEmail validates email format
	MatchEmail(email string) bool

	// MatchUUID validates UUID format
	MatchUUID(uuid string) bool

	// MatchIP validates IP address format
	MatchIP(ip string) bool

	// MatchPattern validates against custom pattern
	MatchPattern(value, pattern string) (bool, error)
}
