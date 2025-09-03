package validation

import (
	"strconv"
	"strings"

	"github.com/hoep/privycs/internal/api-gateway/domain/services"
)

// valueProcessor implements ValueProcessor interface
type valueProcessor struct{}

// NewValueProcessor creates new value processor
func NewValueProcessor() services.ValueProcessor {
	return &valueProcessor{}
}

// IsEmpty checks if value is empty
func (vp *valueProcessor) IsEmpty(value interface{}) bool {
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
		return false
	}
}

// IsNumeric checks if value is numeric
func (vp *valueProcessor) IsNumeric(value interface{}) bool {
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

// IsInteger checks if value is integer
func (vp *valueProcessor) IsInteger(value interface{}) bool {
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

// GetNumericValue converts value to float64
func (vp *valueProcessor) GetNumericValue(value interface{}) (float64, bool) {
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

// SanitizeString sanitizes string input
func (vp *valueProcessor) SanitizeString(input string) string {
	// Basic sanitization - remove control characters and trim whitespace
	sanitized := strings.TrimSpace(input)
	// Remove any control characters (ASCII 0-31 except tab, newline, carriage return)
	result := make([]rune, 0, len(sanitized))
	for _, r := range sanitized {
		if r >= 32 || r == '\t' || r == '\n' || r == '\r' {
			result = append(result, r)
		}
	}
	return string(result)
}
