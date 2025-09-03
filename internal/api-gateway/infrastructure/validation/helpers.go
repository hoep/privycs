package validation

import (
	"crypto/rand"
	"fmt"
	"reflect"
	"strconv"
	"strings"
)

// Helper methods for high-performance validation

func (v *Validator) isEmpty(value interface{}) bool {
	if value == nil {
		return true
	}

	switch v := value.(type) {
	case string:
		return strings.TrimSpace(v) == ""
	case []interface{}:
		return len(v) == 0
	case map[string]interface{}:
		return len(v) == 0
	default:
		return reflect.ValueOf(value).IsZero()
	}
}

func (v *Validator) isInteger(value interface{}) bool {
	switch value.(type) {
	case int, int8, int16, int32, int64, uint, uint8, uint16, uint32, uint64:
		return true
	case float64:
		f := value.(float64)
		return f == float64(int64(f))
	case string:
		_, err := strconv.Atoi(value.(string))
		return err == nil
	default:
		return false
	}
}

func (v *Validator) isNumeric(value interface{}) bool {
	switch value.(type) {
	case int, int8, int16, int32, int64, uint, uint8, uint16, uint32, uint64, float32, float64:
		return true
	case string:
		_, err := strconv.ParseFloat(value.(string), 64)
		return err == nil
	default:
		return false
	}
}

func (v *Validator) getNumericValue(value interface{}) (float64, bool) {
	switch v := value.(type) {
	case int:
		return float64(v), true
	case int8:
		return float64(v), true
	case int16:
		return float64(v), true
	case int32:
		return float64(v), true
	case int64:
		return float64(v), true
	case uint:
		return float64(v), true
	case uint8:
		return float64(v), true
	case uint16:
		return float64(v), true
	case uint32:
		return float64(v), true
	case uint64:
		return float64(v), true
	case float32:
		return float64(v), true
	case float64:
		return v, true
	case string:
		if f, err := strconv.ParseFloat(v, 64); err == nil {
			return f, true
		}
	}
	return 0, false
}

func (v *Validator) evaluateCondition(data map[string]interface{}, condition string) bool {
	// Simple condition evaluation: "field=value" or "field!=value"
	if strings.Contains(condition, "!=") {
		// Handle negation first
		parts := strings.SplitN(condition, "!=", 2)
		if len(parts) != 2 {
			return false
		}

		field := strings.TrimSpace(parts[0])
		expectedValue := strings.TrimSpace(parts[1])

		actualValue, exists := data[field]
		if !exists {
			return false
		}

		return fmt.Sprintf("%v", actualValue) != expectedValue
	} else if strings.Contains(condition, "=") {
		parts := strings.SplitN(condition, "=", 2)
		if len(parts) != 2 {
			return false
		}

		field := strings.TrimSpace(parts[0])
		expectedValue := strings.TrimSpace(parts[1])

		actualValue, exists := data[field]
		if !exists {
			return false
		}

		return fmt.Sprintf("%v", actualValue) == expectedValue
	}

	return false
}

// generateSessionID generates a unique session ID
func generateSessionID() string {
	// Generate cryptographically secure session ID
	bytes := make([]byte, 32)
	rand.Read(bytes)
	return fmt.Sprintf("%x", bytes)
}
