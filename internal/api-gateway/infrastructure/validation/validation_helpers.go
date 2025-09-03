package validation

import (
	"fmt"
	"strings"

	"github.com/hoep/privycs/internal/api-gateway/domain/entities"
)

// validateStringField validates string-specific constraints
func (vs *validationService) validateStringField(fieldName string, value interface{}, rule entities.ValidationRule) error {
	strValue, ok := value.(string)
	if !ok {
		return &entities.ValidationError{
			Field:   fieldName,
			Message: fmt.Sprintf("Field '%s' must be a string", fieldName),
			Value:   value,
		}
	}

	// Length validation
	if rule.Constraints.MinLength > 0 && len(strValue) < rule.Constraints.MinLength {
		return &entities.ValidationError{
			Field:   fieldName,
			Message: fmt.Sprintf("Field '%s' must be at least %d characters", fieldName, rule.Constraints.MinLength),
			Value:   strValue,
		}
	}
	if rule.Constraints.MaxLength > 0 && len(strValue) > rule.Constraints.MaxLength {
		return &entities.ValidationError{
			Field:   fieldName,
			Message: fmt.Sprintf("Field '%s' must be at most %d characters", fieldName, rule.Constraints.MaxLength),
			Value:   strValue,
		}
	}

	// Pattern validation
	if rule.Constraints.Pattern != "" {
		matched, err := vs.patternMatcher.MatchPattern(strValue, rule.Constraints.Pattern)
		if err != nil {
			return &entities.ValidationError{
				Field:   fieldName,
				Message: fmt.Sprintf("Field '%s' pattern validation failed: %s", fieldName, err.Error()),
				Value:   strValue,
			}
		}
		if !matched {
			return &entities.ValidationError{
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
			return &entities.ValidationError{
				Field:   fieldName,
				Message: fmt.Sprintf("Field '%s' must be one of: %s", fieldName, strings.Join(rule.Options, ", ")),
				Value:   strValue,
			}
		}
	}

	return nil
}

// validateNumericField validates numeric constraints
func (vs *validationService) validateNumericField(fieldName string, value interface{}, rule entities.ValidationRule) error {
	numValue, ok := vs.valueProcessor.GetNumericValue(value)
	if !ok {
		return &entities.ValidationError{
			Field:   fieldName,
			Message: fmt.Sprintf("Field '%s' must be a valid number", fieldName),
			Value:   value,
		}
	}

	if rule.Constraints.Min != 0 && numValue < rule.Constraints.Min {
		return &entities.ValidationError{
			Field:   fieldName,
			Message: fmt.Sprintf("Field '%s' must be at least %v", fieldName, rule.Constraints.Min),
			Value:   numValue,
		}
	}
	if rule.Constraints.Max != 0 && numValue > rule.Constraints.Max {
		return &entities.ValidationError{
			Field:   fieldName,
			Message: fmt.Sprintf("Field '%s' must be at most %v", fieldName, rule.Constraints.Max),
			Value:   numValue,
		}
	}

	return nil
}

// validateEmailField validates email format
func (vs *validationService) validateEmailField(fieldName string, value interface{}) error {
	strValue, ok := value.(string)
	if !ok {
		return &entities.ValidationError{
			Field:   fieldName,
			Message: fmt.Sprintf("Field '%s' must be a string", fieldName),
			Value:   value,
		}
	}

	if !vs.patternMatcher.MatchEmail(strValue) {
		return &entities.ValidationError{
			Field:   fieldName,
			Message: fmt.Sprintf("Field '%s' must be a valid email address", fieldName),
			Value:   strValue,
		}
	}

	return nil
}

// validateUUIDField validates UUID format
func (vs *validationService) validateUUIDField(fieldName string, value interface{}) error {
	strValue, ok := value.(string)
	if !ok {
		return &entities.ValidationError{
			Field:   fieldName,
			Message: fmt.Sprintf("Field '%s' must be a string", fieldName),
			Value:   value,
		}
	}

	if !vs.patternMatcher.MatchUUID(strValue) {
		return &entities.ValidationError{
			Field:   fieldName,
			Message: fmt.Sprintf("Field '%s' must be a valid UUID", fieldName),
			Value:   strValue,
		}
	}

	return nil
}

// validateIPField validates IP address format
func (vs *validationService) validateIPField(fieldName string, value interface{}) error {
	strValue, ok := value.(string)
	if !ok {
		return &entities.ValidationError{
			Field:   fieldName,
			Message: fmt.Sprintf("Field '%s' must be a string", fieldName),
			Value:   value,
		}
	}

	if !vs.patternMatcher.MatchIP(strValue) {
		return &entities.ValidationError{
			Field:   fieldName,
			Message: fmt.Sprintf("Field '%s' must be a valid IP address", fieldName),
			Value:   strValue,
		}
	}

	return nil
}

// validateGenericField validates generic field constraints
func (vs *validationService) validateGenericField(fieldName string, value interface{}, rule entities.ValidationRule) error {
	// For generic fields, only validate options if present
	if len(rule.Options) > 0 {
		valueStr := fmt.Sprintf("%v", value)
		for _, option := range rule.Options {
			if valueStr == option {
				return nil
			}
		}
		return &entities.ValidationError{
			Field:   fieldName,
			Message: fmt.Sprintf("Field '%s' must be one of: %s", fieldName, strings.Join(rule.Options, ", ")),
			Value:   value,
		}
	}

	return nil
}
