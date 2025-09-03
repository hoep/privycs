package validation

import (
	"encoding/json"
	"fmt"
	"regexp"
	"strings"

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
	Constraints Constraints `json:"constraints"`
	Options     []string    `json:"options"`   // valid values for enum validation
	Condition   string      `json:"condition"` // condition for conditional validation
	Default     interface{} `json:"default"`   // default value if not provided
	Description string      `json:"description"`
}

// Constraints holds validation constraint values
type Constraints struct {
	MinLength int     `json:"min_length"`
	MaxLength int     `json:"max_length"`
	Min       float64 `json:"min"`
	Max       float64 `json:"max"`
	Pattern   string  `json:"pattern"`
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

	for _, rule := range rules {
		v.processValidationRule(data, rule, result)
	}

	return result
}

// processValidationRule processes a single validation rule
func (v *Validator) processValidationRule(data map[string]interface{}, rule ValidationRule, result *ValidationResult) {
	value, exists := data[rule.Field]

	// Handle required fields
	if v.isRequiredFieldMissing(rule, exists, value) {
		result.Valid = false
		result.Errors = append(result.Errors, ValidationError{
			Field:   rule.Field,
			Message: fmt.Sprintf("Field '%s' is required", rule.Field),
		})
		return
	}

	// Handle conditional fields
	if v.shouldSkipConditionalField(data, rule) {
		return
	}

	// Set default value if not provided and rule has default
	if v.shouldSetDefaultValue(exists, rule) {
		result.Data[rule.Field] = rule.Default
		return
	}

	// Skip validation if field is optional and not provided
	if v.shouldSkipOptionalField(exists, rule) {
		return
	}

	// Validate existing field
	if exists {
		v.validateExistingField(rule.Field, value, rule, result)
	}
}

// isRequiredFieldMissing checks if required field is missing or empty
func (v *Validator) isRequiredFieldMissing(rule ValidationRule, exists bool, value interface{}) bool {
	return rule.Type == "required" && (!exists || v.isEmpty(value))
}

// shouldSkipConditionalField checks if conditional field should be skipped
func (v *Validator) shouldSkipConditionalField(data map[string]interface{}, rule ValidationRule) bool {
	return rule.Type == "conditional" && rule.Condition != "" && !v.evaluateCondition(data, rule.Condition)
}

// shouldSetDefaultValue checks if default value should be set
func (v *Validator) shouldSetDefaultValue(exists bool, rule ValidationRule) bool {
	return !exists && rule.Default != nil
}

// shouldSkipOptionalField checks if optional field should be skipped
func (v *Validator) shouldSkipOptionalField(exists bool, rule ValidationRule) bool {
	return !exists && rule.Type == "optional"
}

// validateExistingField validates an existing field value
func (v *Validator) validateExistingField(fieldName string, value interface{}, rule ValidationRule, result *ValidationResult) {
	if err := v.validateField(fieldName, value, rule); err != nil {
		result.Valid = false
		result.Errors = append(result.Errors, *err)
	} else {
		result.Data[fieldName] = value
	}
}

// validateField performs comprehensive field validation
func (v *Validator) validateField(fieldName string, value interface{}, rule ValidationRule) *ValidationError {
	// Data type validation
	if err := v.validateDataType(fieldName, value, rule.DataType); err != nil {
		return err
	}

	// String-specific validations
	if strValue, ok := value.(string); ok {
		return v.validateStringConstraints(fieldName, strValue, rule)
	}

	// Numeric validations
	if numValue, ok := v.getNumericValue(value); ok {
		return v.validateNumericConstraints(fieldName, numValue, rule)
	}

	return nil
}

// validateStringConstraints validates string-specific constraints
func (v *Validator) validateStringConstraints(fieldName, strValue string, rule ValidationRule) *ValidationError {
	// Length validation
	if rule.Constraints.MinLength > 0 && len(strValue) < rule.Constraints.MinLength {
		return &ValidationError{
			Field:   fieldName,
			Message: fmt.Sprintf("Field '%s' must be at least %d characters", fieldName, rule.Constraints.MinLength),
			Value:   strValue,
		}
	}
	if rule.Constraints.MaxLength > 0 && len(strValue) > rule.Constraints.MaxLength {
		return &ValidationError{
			Field:   fieldName,
			Message: fmt.Sprintf("Field '%s' must be at most %d characters", fieldName, rule.Constraints.MaxLength),
			Value:   strValue,
		}
	}

	// Pattern validation
	if rule.Constraints.Pattern != "" {
		if matched, _ := regexp.MatchString(rule.Constraints.Pattern, strValue); !matched {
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

	return nil
}

// validateNumericConstraints validates numeric constraints
func (v *Validator) validateNumericConstraints(fieldName string, numValue float64, rule ValidationRule) *ValidationError {
	if rule.Constraints.Min != 0 && numValue < rule.Constraints.Min {
		return &ValidationError{
			Field:   fieldName,
			Message: fmt.Sprintf("Field '%s' must be at least %v", fieldName, rule.Constraints.Min),
			Value:   numValue,
		}
	}
	if rule.Constraints.Max != 0 && numValue > rule.Constraints.Max {
		return &ValidationError{
			Field:   fieldName,
			Message: fmt.Sprintf("Field '%s' must be at most %v", fieldName, rule.Constraints.Max),
			Value:   numValue,
		}
	}
	return nil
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
