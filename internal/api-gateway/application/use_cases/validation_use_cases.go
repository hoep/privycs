package use_cases

import (
	"context"
	"fmt"

	"github.com/hoep/privycs/internal/api-gateway/domain/entities"
	"github.com/hoep/privycs/internal/api-gateway/domain/services"
)

// ValidationUseCases handles request validation business logic
type ValidationUseCases struct {
	validationService services.ValidationService
	valueProcessor    services.ValueProcessor
	patternMatcher    services.PatternMatcher
}

// NewValidationUseCases creates new validation use cases
func NewValidationUseCases(
	validationService services.ValidationService,
	valueProcessor services.ValueProcessor,
	patternMatcher services.PatternMatcher,
) *ValidationUseCases {
	return &ValidationUseCases{
		validationService: validationService,
		valueProcessor:    valueProcessor,
		patternMatcher:    patternMatcher,
	}
}

// ValidateRequestUseCase validates incoming request data
func (uc *ValidationUseCases) ValidateRequestUseCase(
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
		if err := uc.processValidationRule(ctx, data, rule, result); err != nil {
			return nil, fmt.Errorf("validation processing failed for field %s: %w", rule.Field, err)
		}
	}

	return result, nil
}

// ValidateFieldUseCase validates a single field
func (uc *ValidationUseCases) ValidateFieldUseCase(
	ctx context.Context,
	fieldName string,
	value interface{},
	rule entities.ValidationRule,
) (*entities.ValidationError, error) {
	if err := uc.validationService.ValidateField(ctx, fieldName, value, rule); err != nil {
		validationErr, ok := err.(*entities.ValidationError)
		if !ok {
			return &entities.ValidationError{
				Field:   fieldName,
				Message: err.Error(),
				Value:   value,
			}, nil
		}
		return validationErr, nil
	}
	return nil, nil
}

// processValidationRule processes individual validation rule
func (uc *ValidationUseCases) processValidationRule(
	ctx context.Context,
	data map[string]interface{},
	rule entities.ValidationRule,
	result *entities.ValidationResult,
) error {
	value, exists := data[rule.Field]

	// Handle required fields
	if uc.isRequiredFieldMissing(rule, exists, value) {
		result.AddError(rule.Field, fmt.Sprintf("Field '%s' is required", rule.Field), nil)
		return nil
	}

	// Handle conditional fields
	if uc.shouldSkipConditionalField(ctx, data, rule) {
		return nil
	}

	// Set default value if needed
	if uc.shouldSetDefaultValue(exists, rule) {
		result.AddData(rule.Field, rule.Default)
		return nil
	}

	// Skip optional fields if not provided
	if uc.shouldSkipOptionalField(exists, rule) {
		return nil
	}

	// Validate existing field
	if exists {
		return uc.validateExistingField(ctx, rule.Field, value, rule, result)
	}

	return nil
}

// isRequiredFieldMissing checks if required field is missing
func (uc *ValidationUseCases) isRequiredFieldMissing(rule entities.ValidationRule, exists bool, value interface{}) bool {
	return rule.IsRequired() && (!exists || uc.valueProcessor.IsEmpty(value))
}

// shouldSkipConditionalField checks if conditional field should be skipped
func (uc *ValidationUseCases) shouldSkipConditionalField(
	ctx context.Context,
	data map[string]interface{},
	rule entities.ValidationRule,
) bool {
	if !rule.IsConditional() || rule.Condition == "" {
		return false
	}

	conditionMet, err := uc.validationService.EvaluateCondition(ctx, data, rule.Condition)
	if err != nil {
		return true // Skip on condition evaluation error
	}

	return !conditionMet
}

// shouldSetDefaultValue checks if default value should be set
func (uc *ValidationUseCases) shouldSetDefaultValue(exists bool, rule entities.ValidationRule) bool {
	return !exists && rule.HasDefault()
}

// shouldSkipOptionalField checks if optional field should be skipped
func (uc *ValidationUseCases) shouldSkipOptionalField(exists bool, rule entities.ValidationRule) bool {
	return !exists && rule.IsOptional()
}

// validateExistingField validates existing field value
func (uc *ValidationUseCases) validateExistingField(
	ctx context.Context,
	fieldName string,
	value interface{},
	rule entities.ValidationRule,
	result *entities.ValidationResult,
) error {
	validationErr, err := uc.ValidateFieldUseCase(ctx, fieldName, value, rule)
	if err != nil {
		return err
	}

	if validationErr != nil {
		result.AddError(validationErr.Field, validationErr.Message, validationErr.Value)
	} else {
		result.AddData(fieldName, value)
	}

	return nil
}

// ValidateDataTypeUseCase validates data type for field
func (uc *ValidationUseCases) ValidateDataTypeUseCase(
	ctx context.Context,
	fieldName string,
	value interface{},
	dataType string,
) error {
	return uc.validationService.ValidateDataType(ctx, fieldName, value, dataType)
}

// SanitizeDataUseCase sanitizes request data
func (uc *ValidationUseCases) SanitizeDataUseCase(
	ctx context.Context,
	data map[string]interface{},
) (map[string]interface{}, error) {
	sanitized := make(map[string]interface{})

	for key, value := range data {
		if strValue, ok := value.(string); ok {
			sanitized[key] = uc.valueProcessor.SanitizeString(strValue)
		} else {
			sanitized[key] = value
		}
	}

	return sanitized, nil
}
