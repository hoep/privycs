package validation

import (
	"context"
	"fmt"
	"strings"

	"github.com/hoep/privycs/internal/api-gateway/domain/entities"
	"github.com/hoep/privycs/internal/api-gateway/domain/services"
)

// validationService implements ValidationService interface
type validationService struct {
	patternMatcher services.PatternMatcher
	valueProcessor services.ValueProcessor
}

// NewValidationService creates new validation service
func NewValidationService(
	patternMatcher services.PatternMatcher,
	valueProcessor services.ValueProcessor,
) services.ValidationService {
	return &validationService{
		patternMatcher: patternMatcher,
		valueProcessor: valueProcessor,
	}
}

// ValidateRequest validates data against rules
func (vs *validationService) ValidateRequest(
	ctx context.Context,
	data map[string]interface{},
	rules []entities.ValidationRule,
) (*entities.ValidationResult, error) {
	result := &entities.ValidationResult{
		Valid:  true,
		Errors: []entities.ValidationError{},
		Data:   make(map[string]interface{}),
	}

	for _, rule := range rules {
		if err := vs.processRule(ctx, data, rule, result); err != nil {
			return nil, fmt.Errorf("failed to process rule for field %s: %w", rule.Field, err)
		}
	}

	return result, nil
}

// ValidateField validates single field value
func (vs *validationService) ValidateField(
	ctx context.Context,
	fieldName string,
	value interface{},
	rule entities.ValidationRule,
) error {
	// Validate data type
	if err := vs.ValidateDataType(ctx, fieldName, value, rule.DataType); err != nil {
		return err
	}

	// Validate constraints based on data type
	switch rule.DataType {
	case "string":
		return vs.validateStringField(fieldName, value, rule)
	case "int", "float":
		return vs.validateNumericField(fieldName, value, rule)
	case "email":
		return vs.validateEmailField(fieldName, value)
	case "uuid":
		return vs.validateUUIDField(fieldName, value)
	case "ip":
		return vs.validateIPField(fieldName, value)
	default:
		return vs.validateGenericField(fieldName, value, rule)
	}
}

// ValidateDataType checks if value matches expected data type
func (vs *validationService) ValidateDataType(
	ctx context.Context,
	fieldName string,
	value interface{},
	dataType string,
) error {
	switch dataType {
	case "string":
		if _, ok := value.(string); !ok {
			return &entities.ValidationError{
				Field:   fieldName,
				Message: fmt.Sprintf("Field '%s' must be a string", fieldName),
				Value:   value,
			}
		}
	case "int":
		if !vs.valueProcessor.IsInteger(value) {
			return &entities.ValidationError{
				Field:   fieldName,
				Message: fmt.Sprintf("Field '%s' must be an integer", fieldName),
				Value:   value,
			}
		}
	case "float":
		if !vs.valueProcessor.IsNumeric(value) {
			return &entities.ValidationError{
				Field:   fieldName,
				Message: fmt.Sprintf("Field '%s' must be a number", fieldName),
				Value:   value,
			}
		}
	case "bool":
		if _, ok := value.(bool); !ok {
			return &entities.ValidationError{
				Field:   fieldName,
				Message: fmt.Sprintf("Field '%s' must be a boolean", fieldName),
				Value:   value,
			}
		}
	case "email":
		strValue, ok := value.(string)
		if !ok || !vs.patternMatcher.MatchEmail(strValue) {
			return &entities.ValidationError{
				Field:   fieldName,
				Message: fmt.Sprintf("Field '%s' must be a valid email address", fieldName),
				Value:   value,
			}
		}
	case "uuid":
		strValue, ok := value.(string)
		if !ok || !vs.patternMatcher.MatchUUID(strValue) {
			return &entities.ValidationError{
				Field:   fieldName,
				Message: fmt.Sprintf("Field '%s' must be a valid UUID", fieldName),
				Value:   value,
			}
		}
	case "ip":
		strValue, ok := value.(string)
		if !ok || !vs.patternMatcher.MatchIP(strValue) {
			return &entities.ValidationError{
				Field:   fieldName,
				Message: fmt.Sprintf("Field '%s' must be a valid IP address", fieldName),
				Value:   value,
			}
		}
	}

	return nil
}

// EvaluateCondition evaluates conditional validation rules
func (vs *validationService) EvaluateCondition(
	ctx context.Context,
	data map[string]interface{},
	condition string,
) (bool, error) {
	// Handle negation first (!=)
	if strings.Contains(condition, "!=") {
		parts := strings.SplitN(condition, "!=", 2)
		if len(parts) != 2 {
			return false, fmt.Errorf("invalid condition format: %s", condition)
		}

		field := strings.TrimSpace(parts[0])
		expectedValue := strings.TrimSpace(parts[1])

		actualValue, exists := data[field]
		if !exists {
			return false, nil
		}

		return fmt.Sprintf("%v", actualValue) != expectedValue, nil
	}

	// Handle equality (=)
	if strings.Contains(condition, "=") {
		parts := strings.SplitN(condition, "=", 2)
		if len(parts) != 2 {
			return false, fmt.Errorf("invalid condition format: %s", condition)
		}

		field := strings.TrimSpace(parts[0])
		expectedValue := strings.TrimSpace(parts[1])

		actualValue, exists := data[field]
		if !exists {
			return false, nil
		}

		return fmt.Sprintf("%v", actualValue) == expectedValue, nil
	}

	return false, fmt.Errorf("unsupported condition format: %s", condition)
}

// processRule processes individual validation rule
func (vs *validationService) processRule(
	ctx context.Context,
	data map[string]interface{},
	rule entities.ValidationRule,
	result *entities.ValidationResult,
) error {
	value, exists := data[rule.Field]

	// Handle required fields
	if rule.IsRequired() && (!exists || vs.valueProcessor.IsEmpty(value)) {
		result.AddError(rule.Field, fmt.Sprintf("Field '%s' is required", rule.Field), nil)
		return nil
	}

	// Handle conditional fields
	if rule.IsConditional() && rule.Condition != "" {
		conditionMet, err := vs.EvaluateCondition(ctx, data, rule.Condition)
		if err != nil {
			return err
		}
		if !conditionMet {
			return nil // Skip validation if condition not met
		}
	}

	// Set default value if not provided
	if !exists && rule.HasDefault() {
		result.AddData(rule.Field, rule.Default)
		return nil
	}

	// Skip optional fields if not provided
	if !exists && rule.IsOptional() {
		return nil
	}

	// Validate existing field
	if exists {
		if err := vs.ValidateField(ctx, rule.Field, value, rule); err != nil {
			if validationErr, ok := err.(*entities.ValidationError); ok {
				result.AddError(validationErr.Field, validationErr.Message, validationErr.Value)
			} else {
				result.AddError(rule.Field, err.Error(), value)
			}
		} else {
			result.AddData(rule.Field, value)
		}
	}

	return nil
}
