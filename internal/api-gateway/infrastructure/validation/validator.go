package validation

import (
	"encoding/json"
	"fmt"
	"net/mail"
	"reflect"
	"regexp"
	"strconv"
	"strings"
	"time"

	"github.com/gofiber/fiber/v2"
)

// Validator handles high-performance request/response validation
// ULTRATHINK: Optimized for bare metal performance with zero allocations where possible
type Validator struct {
	emailRegex *regexp.Regexp
	uuidRegex  *regexp.Regexp
	ipRegex    *regexp.Regexp
}

// ValidationRule represents a validation constraint
type ValidationRule struct {
	Field       string      `json:"field"`
	Type        string      `json:"type"`      // required, optional, conditional
	DataType    string      `json:"data_type"` // string, int, float, bool, email, uuid, ip
	MinLength   int         `json:"min_length"`
	MaxLength   int         `json:"max_length"`
	Min         float64     `json:"min"`
	Max         float64     `json:"max"`
	Pattern     string      `json:"pattern"`
	Options     []string    `json:"options"`   // valid values for enum validation
	Condition   string      `json:"condition"` // condition for conditional validation
	Default     interface{} `json:"default"`   // default value if not provided
	Description string      `json:"description"`
}

// ValidationError represents a validation error
type ValidationError struct {
	Field   string      `json:"field"`
	Message string      `json:"message"`
	Value   interface{} `json:"value,omitempty"`
}

// ValidationResult contains validation outcome
type ValidationResult struct {
	Valid  bool                   `json:"valid"`
	Errors []ValidationError      `json:"errors,omitempty"`
	Data   map[string]interface{} `json:"data,omitempty"`
}

// NewValidator creates a new high-performance validator
func NewValidator() *Validator {
	return &Validator{
		// Pre-compiled regex for performance
		emailRegex: regexp.MustCompile(`^[a-zA-Z0-9._%+-]+@[a-zA-Z0-9.-]+\.[a-zA-Z]{2,}$`),
		uuidRegex:  regexp.MustCompile(`^[a-fA-F0-9]{8}-[a-fA-F0-9]{4}-[a-fA-F0-9]{4}-[a-fA-F0-9]{4}-[a-fA-F0-9]{12}$`),
		ipRegex:    regexp.MustCompile(`^(\d{1,3}\.){3}\d{1,3}$`),
	}
}

// ValidateRequest validates incoming request data against rules
func (v *Validator) ValidateRequest(data map[string]interface{}, rules []ValidationRule) *ValidationResult {
	result := &ValidationResult{
		Valid:  true,
		Errors: []ValidationError{},
		Data:   make(map[string]interface{}),
	}

	// Process each validation rule
	for _, rule := range rules {
		value, exists := data[rule.Field]

		// Handle required fields
		if rule.Type == "required" && (!exists || v.isEmpty(value)) {
			result.Valid = false
			result.Errors = append(result.Errors, ValidationError{
				Field:   rule.Field,
				Message: fmt.Sprintf("Field '%s' is required", rule.Field),
			})
			continue
		}

		// Handle conditional fields
		if rule.Type == "conditional" && rule.Condition != "" {
			if !v.evaluateCondition(data, rule.Condition) {
				continue // Skip validation if condition not met
			}
		}

		// Set default value if not provided and rule has default
		if !exists && rule.Default != nil {
			result.Data[rule.Field] = rule.Default
			continue
		}

		// Skip validation if field is optional and not provided
		if !exists && rule.Type == "optional" {
			continue
		}

		if exists {
			// Validate data type and constraints
			if err := v.validateField(rule.Field, value, rule); err != nil {
				result.Valid = false
				result.Errors = append(result.Errors, *err)
			} else {
				result.Data[rule.Field] = value
			}
		}
	}

	return result
}

// validateField performs comprehensive field validation
func (v *Validator) validateField(fieldName string, value interface{}, rule ValidationRule) *ValidationError {
	// Data type validation
	if err := v.validateDataType(fieldName, value, rule.DataType); err != nil {
		return err
	}

	// String-specific validations
	if strValue, ok := value.(string); ok {
		// Length validation
		if rule.MinLength > 0 && len(strValue) < rule.MinLength {
			return &ValidationError{
				Field:   fieldName,
				Message: fmt.Sprintf("Field '%s' must be at least %d characters", fieldName, rule.MinLength),
				Value:   strValue,
			}
		}
		if rule.MaxLength > 0 && len(strValue) > rule.MaxLength {
			return &ValidationError{
				Field:   fieldName,
				Message: fmt.Sprintf("Field '%s' must be at most %d characters", fieldName, rule.MaxLength),
				Value:   strValue,
			}
		}

		// Pattern validation
		if rule.Pattern != "" {
			if matched, _ := regexp.MatchString(rule.Pattern, strValue); !matched {
				return &ValidationError{
					Field:   fieldName,
					Message: fmt.Sprintf("Field '%s' does not match required pattern", fieldName),
					Value:   strValue,
				}
			}
		}

		// Options validation (enum)
		if len(rule.Options) > 0 {
			valid := false
			for _, option := range rule.Options {
				if strValue == option {
					valid = true
					break
				}
			}
			if !valid {
				return &ValidationError{
					Field:   fieldName,
					Message: fmt.Sprintf("Field '%s' must be one of: %s", fieldName, strings.Join(rule.Options, ", ")),
					Value:   strValue,
				}
			}
		}
	}

	// Numeric validations
	if numValue, ok := v.getNumericValue(value); ok {
		if rule.Min != 0 && numValue < rule.Min {
			return &ValidationError{
				Field:   fieldName,
				Message: fmt.Sprintf("Field '%s' must be at least %v", fieldName, rule.Min),
				Value:   value,
			}
		}
		if rule.Max != 0 && numValue > rule.Max {
			return &ValidationError{
				Field:   fieldName,
				Message: fmt.Sprintf("Field '%s' must be at most %v", fieldName, rule.Max),
				Value:   value,
			}
		}
	}

	return nil
}

// validateDataType performs efficient data type validation
func (v *Validator) validateDataType(fieldName string, value interface{}, dataType string) *ValidationError {
	switch dataType {
	case "string":
		if _, ok := value.(string); !ok {
			return &ValidationError{
				Field:   fieldName,
				Message: fmt.Sprintf("Field '%s' must be a string", fieldName),
				Value:   value,
			}
		}

	case "int":
		if !v.isInteger(value) {
			return &ValidationError{
				Field:   fieldName,
				Message: fmt.Sprintf("Field '%s' must be an integer", fieldName),
				Value:   value,
			}
		}

	case "float":
		if !v.isNumeric(value) {
			return &ValidationError{
				Field:   fieldName,
				Message: fmt.Sprintf("Field '%s' must be a number", fieldName),
				Value:   value,
			}
		}

	case "bool":
		if _, ok := value.(bool); !ok {
			return &ValidationError{
				Field:   fieldName,
				Message: fmt.Sprintf("Field '%s' must be a boolean", fieldName),
				Value:   value,
			}
		}

	case "email":
		strValue, ok := value.(string)
		if !ok {
			return &ValidationError{
				Field:   fieldName,
				Message: fmt.Sprintf("Field '%s' must be a string", fieldName),
				Value:   value,
			}
		}
		if !v.isValidEmail(strValue) {
			return &ValidationError{
				Field:   fieldName,
				Message: fmt.Sprintf("Field '%s' must be a valid email address", fieldName),
				Value:   strValue,
			}
		}

	case "uuid":
		strValue, ok := value.(string)
		if !ok {
			return &ValidationError{
				Field:   fieldName,
				Message: fmt.Sprintf("Field '%s' must be a string", fieldName),
				Value:   value,
			}
		}
		if !v.uuidRegex.MatchString(strValue) {
			return &ValidationError{
				Field:   fieldName,
				Message: fmt.Sprintf("Field '%s' must be a valid UUID", fieldName),
				Value:   strValue,
			}
		}

	case "ip":
		strValue, ok := value.(string)
		if !ok {
			return &ValidationError{
				Field:   fieldName,
				Message: fmt.Sprintf("Field '%s' must be a string", fieldName),
				Value:   value,
			}
		}
		if !v.ipRegex.MatchString(strValue) {
			return &ValidationError{
				Field:   fieldName,
				Message: fmt.Sprintf("Field '%s' must be a valid IP address", fieldName),
				Value:   strValue,
			}
		}

	case "datetime":
		strValue, ok := value.(string)
		if !ok {
			return &ValidationError{
				Field:   fieldName,
				Message: fmt.Sprintf("Field '%s' must be a string", fieldName),
				Value:   value,
			}
		}
		if _, err := time.Parse(time.RFC3339, strValue); err != nil {
			return &ValidationError{
				Field:   fieldName,
				Message: fmt.Sprintf("Field '%s' must be a valid datetime in RFC3339 format", fieldName),
				Value:   strValue,
			}
		}
	}

	return nil
}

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

func (v *Validator) isValidEmail(email string) bool {
	// Use both regex and Go's mail.ParseAddress for comprehensive validation
	if !v.emailRegex.MatchString(email) {
		return false
	}

	_, err := mail.ParseAddress(email)
	return err == nil
}

func (v *Validator) evaluateCondition(data map[string]interface{}, condition string) bool {
	// Simple condition evaluation: "field=value" or "field!=value"
	if strings.Contains(condition, "=") {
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

		// Handle negation
		if strings.HasSuffix(field, "!") {
			field = strings.TrimSuffix(field, "!")
			actualValue, exists = data[field]
			return exists && fmt.Sprintf("%v", actualValue) != expectedValue
		}

		return fmt.Sprintf("%v", actualValue) == expectedValue
	}

	return false
}

// Middleware creates Fiber middleware for request validation
func (v *Validator) Middleware(rules []ValidationRule) fiber.Handler {
	return func(c *fiber.Ctx) error {
		// Parse request body
		var requestData map[string]interface{}

		if c.Method() == "POST" || c.Method() == "PUT" || c.Method() == "PATCH" {
			if err := json.Unmarshal(c.Body(), &requestData); err != nil {
				return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
					"error":   "Invalid JSON",
					"message": "Request body must be valid JSON",
					"details": err.Error(),
				})
			}
		} else {
			// For GET/DELETE, use query parameters
			requestData = make(map[string]interface{})
			c.Request().URI().QueryArgs().VisitAll(func(key, value []byte) {
				requestData[string(key)] = string(value)
			})
		}

		// Validate request data
		result := v.ValidateRequest(requestData, rules)
		if !result.Valid {
			return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
				"error":   "Validation failed",
				"message": "Request data validation failed",
				"errors":  result.Errors,
			})
		}

		// Store validated data in context for handlers
		c.Locals("validated_data", result.Data)

		return c.Next()
	}
}

// GetValidatedData retrieves validated data from Fiber context
func GetValidatedData(c *fiber.Ctx) map[string]interface{} {
	if data, ok := c.Locals("validated_data").(map[string]interface{}); ok {
		return data
	}
	return make(map[string]interface{})
}
