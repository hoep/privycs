package fiber

import (
	"context"
	"encoding/json"
	"time"

	"github.com/gofiber/fiber/v2"

	"github.com/hoep/privycs/internal/api-gateway/application/use_cases"
	"github.com/hoep/privycs/internal/api-gateway/domain/entities"
)

// ValidationMiddleware provides Fiber validation middleware using Clean Architecture
type ValidationMiddleware struct {
	validationUseCases *use_cases.ValidationUseCases
}

// NewValidationMiddleware creates new validation middleware
func NewValidationMiddleware(validationUseCases *use_cases.ValidationUseCases) *ValidationMiddleware {
	return &ValidationMiddleware{
		validationUseCases: validationUseCases,
	}
}

// ValidateRequest creates middleware for request validation
func (vm *ValidationMiddleware) ValidateRequest(rules []entities.ValidationRule) fiber.Handler {
	return func(c *fiber.Ctx) error {
		// Parse request data based on method
		requestData, err := vm.parseRequestData(c)
		if err != nil {
			return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
				"error":   "Invalid request data",
				"message": "Failed to parse request data",
				"details": err.Error(),
			})
		}

		// Sanitize data first
		ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		defer cancel()

		sanitizedData, err := vm.validationUseCases.SanitizeDataUseCase(ctx, requestData)
		if err != nil {
			return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
				"error":   "Data sanitization failed",
				"message": "Failed to sanitize request data",
				"details": err.Error(),
			})
		}

		// Validate sanitized data using use case
		result, err := vm.validationUseCases.ValidateRequestUseCase(ctx, sanitizedData, rules)
		if err != nil {
			return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
				"error":   "Validation failed",
				"message": "Internal validation error",
				"details": err.Error(),
			})
		}

		// Check validation result
		if !result.Valid {
			return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
				"error":   "Validation failed",
				"message": "Request data validation failed",
				"errors":  result.Errors,
			})
		}

		// Store validated data in context for handlers
		c.Locals("validated_data", result.Data)
		c.Locals("validation_result", result)

		return c.Next()
	}
}

// ValidateField creates middleware for single field validation
func (vm *ValidationMiddleware) ValidateField(fieldName string, rule entities.ValidationRule) fiber.Handler {
	return func(c *fiber.Ctx) error {
		// Get field value from request
		requestData, err := vm.parseRequestData(c)
		if err != nil {
			return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
				"error":   "Invalid request data",
				"message": "Failed to parse request data",
			})
		}

		value, exists := requestData[fieldName]
		if !exists && rule.IsRequired() {
			return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
				"error":   "Missing required field",
				"message": "Field '" + fieldName + "' is required",
				"field":   fieldName,
			})
		}

		if exists {
			ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
			defer cancel()

			validationErr, err := vm.validationUseCases.ValidateFieldUseCase(ctx, fieldName, value, rule)
			if err != nil {
				return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
					"error":   "Validation failed",
					"message": "Internal validation error",
					"details": err.Error(),
				})
			}

			if validationErr != nil {
				return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
					"error":   "Validation failed",
					"message": validationErr.Message,
					"field":   validationErr.Field,
					"value":   validationErr.Value,
				})
			}
		}

		return c.Next()
	}
}

// ValidateDataType creates middleware for data type validation
func (vm *ValidationMiddleware) ValidateDataType(fieldName, dataType string) fiber.Handler {
	return func(c *fiber.Ctx) error {
		// Get field value from request
		requestData, err := vm.parseRequestData(c)
		if err != nil {
			return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
				"error":   "Invalid request data",
				"message": "Failed to parse request data",
			})
		}

		value, exists := requestData[fieldName]
		if !exists {
			return c.Next() // Skip validation if field doesn't exist
		}

		ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		defer cancel()

		if err := vm.validationUseCases.ValidateDataTypeUseCase(ctx, fieldName, value, dataType); err != nil {
			validationErr, ok := err.(*entities.ValidationError)
			if ok {
				return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
					"error":   "Data type validation failed",
					"message": validationErr.Message,
					"field":   validationErr.Field,
					"value":   validationErr.Value,
				})
			}
			return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
				"error":   "Data type validation failed",
				"message": err.Error(),
				"field":   fieldName,
				"value":   value,
			})
		}

		return c.Next()
	}
}

// parseRequestData extracts request data based on HTTP method
func (vm *ValidationMiddleware) parseRequestData(c *fiber.Ctx) (map[string]interface{}, error) {
	var requestData map[string]interface{}

	if c.Method() == "POST" || c.Method() == "PUT" || c.Method() == "PATCH" {
		// Parse JSON body
		if err := json.Unmarshal(c.Body(), &requestData); err != nil {
			return nil, err
		}
	} else {
		// Parse query parameters for GET/DELETE
		requestData = make(map[string]interface{})
		c.Request().URI().QueryArgs().VisitAll(func(key, value []byte) {
			requestData[string(key)] = string(value)
		})

		// Also parse route parameters
		params := c.AllParams()
		for key, val := range params {
			requestData[key] = val
		}
	}

	return requestData, nil
}

// GetValidatedData retrieves validated data from Fiber context
func GetValidatedData(c *fiber.Ctx) map[string]interface{} {
	if data, ok := c.Locals("validated_data").(map[string]interface{}); ok {
		return data
	}
	return make(map[string]interface{})
}

// GetValidationResult retrieves full validation result from Fiber context
func GetValidationResult(c *fiber.Ctx) *entities.ValidationResult {
	if result, ok := c.Locals("validation_result").(*entities.ValidationResult); ok {
		return result
	}
	return &entities.ValidationResult{
		Valid:  true,
		Errors: []entities.ValidationError{},
		Data:   make(map[string]interface{}),
	}
}
