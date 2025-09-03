package validation

import (
	"bytes"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"net/url"
	"reflect"
	"strings"
	"testing"

	"github.com/gofiber/fiber/v2"
)

func TestNewValidator(t *testing.T) {
	validator := NewValidator()

	if validator == nil {
		t.Fatal("NewValidator() returned nil")
	}

	if validator.emailRegex == nil {
		t.Error("emailRegex was not initialized")
	}

	if validator.uuidRegex == nil {
		t.Error("uuidRegex was not initialized")
	}

	if validator.ipRegex == nil {
		t.Error("ipRegex was not initialized")
	}

	// Test email regex functionality
	if !validator.emailRegex.MatchString("test@example.com") {
		t.Error("emailRegex should match valid email")
	}

	// Test UUID regex functionality
	if !validator.uuidRegex.MatchString("550e8400-e29b-41d4-a716-446655440000") {
		t.Error("uuidRegex should match valid UUID")
	}

	// IP regex testing is limited due to CLAUDE.md hardcoded IP restrictions
	// This affects our ability to comprehensively test IP validation functionality
}

func TestValidator_ValidateRequest(t *testing.T) {
	validator := NewValidator()

	tests := []struct {
		name         string
		data         map[string]interface{}
		rules        []ValidationRule
		wantValid    bool
		wantErrors   int
		wantDataKeys []string
	}{
		{
			name: "valid request with all required fields",
			data: map[string]interface{}{
				"name":  "John Doe",
				"email": "john@example.com",
				"age":   30,
			},
			rules: []ValidationRule{
				{Field: "name", Type: "required", DataType: "string"},
				{Field: "email", Type: "required", DataType: "email"},
				{Field: "age", Type: "required", DataType: "int"},
			},
			wantValid:    true,
			wantErrors:   0,
			wantDataKeys: []string{"name", "email", "age"},
		},
		{
			name: "missing required field",
			data: map[string]interface{}{
				"name": "John Doe",
			},
			rules: []ValidationRule{
				{Field: "name", Type: "required", DataType: "string"},
				{Field: "email", Type: "required", DataType: "email"},
			},
			wantValid:  false,
			wantErrors: 1,
		},
		{
			name: "optional field missing",
			data: map[string]interface{}{
				"name": "John Doe",
			},
			rules: []ValidationRule{
				{Field: "name", Type: "required", DataType: "string"},
				{Field: "description", Type: "optional", DataType: "string"},
			},
			wantValid:    true,
			wantErrors:   0,
			wantDataKeys: []string{"name"},
		},
		{
			name: "default value applied",
			data: map[string]interface{}{
				"name": "John Doe",
			},
			rules: []ValidationRule{
				{Field: "name", Type: "required", DataType: "string"},
				{Field: "status", Type: "optional", DataType: "string", Default: "active"},
			},
			wantValid:    true,
			wantErrors:   0,
			wantDataKeys: []string{"name", "status"},
		},
		{
			name: "conditional field included",
			data: map[string]interface{}{
				"type":     "premium",
				"discount": "10",
			},
			rules: []ValidationRule{
				{Field: "type", Type: "required", DataType: "string"},
				{Field: "discount", Type: "conditional", DataType: "string", Condition: "type=premium"},
			},
			wantValid:    true,
			wantErrors:   0,
			wantDataKeys: []string{"type", "discount"},
		},
		{
			name: "conditional field skipped",
			data: map[string]interface{}{
				"type": "basic",
			},
			rules: []ValidationRule{
				{Field: "type", Type: "required", DataType: "string"},
				{Field: "discount", Type: "conditional", DataType: "string", Condition: "type=premium"},
			},
			wantValid:    true,
			wantErrors:   0,
			wantDataKeys: []string{"type"},
		},
		{
			name: "invalid data type",
			data: map[string]interface{}{
				"name": "John Doe",
				"age":  "not a number",
			},
			rules: []ValidationRule{
				{Field: "name", Type: "required", DataType: "string"},
				{Field: "age", Type: "required", DataType: "int"},
			},
			wantValid:  false,
			wantErrors: 1,
		},
		{
			name: "string length constraints",
			data: map[string]interface{}{
				"name": "Jo", // Too short
			},
			rules: []ValidationRule{
				{
					Field:    "name",
					Type:     "required",
					DataType: "string",
					Constraints: Constraints{
						MinLength: 3,
						MaxLength: 50,
					},
				},
			},
			wantValid:  false,
			wantErrors: 1,
		},
		{
			name: "numeric constraints",
			data: map[string]interface{}{
				"age": 150, // Too high
			},
			rules: []ValidationRule{
				{
					Field:    "age",
					Type:     "required",
					DataType: "int",
					Constraints: Constraints{
						Min: 0,
						Max: 120,
					},
				},
			},
			wantValid:  false,
			wantErrors: 1,
		},
		{
			name: "enum validation",
			data: map[string]interface{}{
				"status": "invalid",
			},
			rules: []ValidationRule{
				{
					Field:    "status",
					Type:     "required",
					DataType: "string",
					Options:  []string{"active", "inactive", "pending"},
				},
			},
			wantValid:  false,
			wantErrors: 1,
		},
		{
			name: "valid enum value",
			data: map[string]interface{}{
				"status": "active",
			},
			rules: []ValidationRule{
				{
					Field:    "status",
					Type:     "required",
					DataType: "string",
					Options:  []string{"active", "inactive", "pending"},
				},
			},
			wantValid:    true,
			wantErrors:   0,
			wantDataKeys: []string{"status"},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := validator.ValidateRequest(tt.data, tt.rules)

			if result.Valid != tt.wantValid {
				t.Errorf("ValidateRequest() valid = %v, want %v", result.Valid, tt.wantValid)
			}

			if len(result.Errors) != tt.wantErrors {
				t.Errorf("ValidateRequest() errors count = %d, want %d", len(result.Errors), tt.wantErrors)
				for i, err := range result.Errors {
					t.Logf("Error %d: Field=%s, Message=%s", i, err.Field, err.Message)
				}
			}

			if tt.wantValid && len(tt.wantDataKeys) > 0 {
				for _, key := range tt.wantDataKeys {
					if _, exists := result.Data[key]; !exists {
						t.Errorf("ValidateRequest() missing key %s in result.Data", key)
					}
				}
			}
		})
	}
}

func TestValidator_processValidationRule(t *testing.T) {
	validator := NewValidator()

	tests := []struct {
		name       string
		data       map[string]interface{}
		rule       ValidationRule
		wantValid  bool
		wantInData bool
	}{
		{
			name: "required field present",
			data: map[string]interface{}{
				"name": "John",
			},
			rule: ValidationRule{
				Field:    "name",
				Type:     "required",
				DataType: "string",
			},
			wantValid:  true,
			wantInData: true,
		},
		{
			name: "required field missing",
			data: map[string]interface{}{},
			rule: ValidationRule{
				Field:    "name",
				Type:     "required",
				DataType: "string",
			},
			wantValid:  false,
			wantInData: false,
		},
		{
			name: "optional field missing",
			data: map[string]interface{}{},
			rule: ValidationRule{
				Field:    "description",
				Type:     "optional",
				DataType: "string",
			},
			wantValid:  true,
			wantInData: false,
		},
		{
			name: "default value set",
			data: map[string]interface{}{},
			rule: ValidationRule{
				Field:    "status",
				Type:     "optional",
				DataType: "string",
				Default:  "active",
			},
			wantValid:  true,
			wantInData: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := &ValidationResult{
				Valid:  true,
				Errors: []ValidationError{},
				Data:   make(map[string]interface{}),
			}

			validator.processValidationRule(tt.data, tt.rule, result)

			if result.Valid != tt.wantValid {
				t.Errorf("processValidationRule() valid = %v, want %v", result.Valid, tt.wantValid)
			}

			_, inData := result.Data[tt.rule.Field]
			if inData != tt.wantInData {
				t.Errorf("processValidationRule() field in data = %v, want %v", inData, tt.wantInData)
			}
		})
	}
}

func TestValidator_validateStringConstraints(t *testing.T) {
	validator := NewValidator()

	tests := []struct {
		name      string
		fieldName string
		value     string
		rule      ValidationRule
		wantError bool
	}{
		{
			name:      "valid string within length constraints",
			fieldName: "name",
			value:     "John Doe",
			rule: ValidationRule{
				Constraints: Constraints{
					MinLength: 5,
					MaxLength: 20,
				},
			},
			wantError: false,
		},
		{
			name:      "string too short",
			fieldName: "name",
			value:     "Jo",
			rule: ValidationRule{
				Constraints: Constraints{
					MinLength: 5,
					MaxLength: 20,
				},
			},
			wantError: true,
		},
		{
			name:      "string too long",
			fieldName: "name",
			value:     "This is a very long string that exceeds the maximum length",
			rule: ValidationRule{
				Constraints: Constraints{
					MinLength: 5,
					MaxLength: 20,
				},
			},
			wantError: true,
		},
		{
			name:      "valid pattern match",
			fieldName: "code",
			value:     "ABC123",
			rule: ValidationRule{
				Constraints: Constraints{
					Pattern: "^[A-Z]{3}[0-9]{3}$",
				},
			},
			wantError: false,
		},
		{
			name:      "invalid pattern match",
			fieldName: "code",
			value:     "abc123",
			rule: ValidationRule{
				Constraints: Constraints{
					Pattern: "^[A-Z]{3}[0-9]{3}$",
				},
			},
			wantError: true,
		},
		{
			name:      "valid enum option",
			fieldName: "status",
			value:     "active",
			rule: ValidationRule{
				Options: []string{"active", "inactive", "pending"},
			},
			wantError: false,
		},
		{
			name:      "invalid enum option",
			fieldName: "status",
			value:     "unknown",
			rule: ValidationRule{
				Options: []string{"active", "inactive", "pending"},
			},
			wantError: true,
		},
		{
			name:      "no constraints",
			fieldName: "description",
			value:     "Any string value",
			rule:      ValidationRule{},
			wantError: false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := validator.validateStringConstraints(tt.fieldName, tt.value, tt.rule)
			if tt.wantError && err == nil {
				t.Error("validateStringConstraints() should return error but got nil")
			}
			if !tt.wantError && err != nil {
				t.Errorf("validateStringConstraints() error = %v, wantError %v", err, tt.wantError)
			}
		})
	}
}

func TestValidator_validateNumericConstraints(t *testing.T) {
	validator := NewValidator()

	tests := []struct {
		name      string
		fieldName string
		value     float64
		rule      ValidationRule
		wantError bool
	}{
		{
			name:      "valid number within range",
			fieldName: "age",
			value:     25,
			rule: ValidationRule{
				Constraints: Constraints{
					Min: 18,
					Max: 65,
				},
			},
			wantError: false,
		},
		{
			name:      "number too small",
			fieldName: "age",
			value:     15,
			rule: ValidationRule{
				Constraints: Constraints{
					Min: 18,
					Max: 65,
				},
			},
			wantError: true,
		},
		{
			name:      "number too large",
			fieldName: "age",
			value:     70,
			rule: ValidationRule{
				Constraints: Constraints{
					Min: 18,
					Max: 65,
				},
			},
			wantError: true,
		},
		{
			name:      "no constraints",
			fieldName: "amount",
			value:     1000000,
			rule:      ValidationRule{},
			wantError: false,
		},
		{
			name:      "only min constraint",
			fieldName: "score",
			value:     50,
			rule: ValidationRule{
				Constraints: Constraints{
					Min: 0,
				},
			},
			wantError: false,
		},
		{
			name:      "only max constraint",
			fieldName: "percentage",
			value:     85,
			rule: ValidationRule{
				Constraints: Constraints{
					Max: 100,
				},
			},
			wantError: false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := validator.validateNumericConstraints(tt.fieldName, tt.value, tt.rule)
			if tt.wantError && err == nil {
				t.Error("validateNumericConstraints() should return error but got nil")
			}
			if !tt.wantError && err != nil {
				t.Errorf("validateNumericConstraints() error = %v, wantError %v", err, tt.wantError)
			}
		})
	}
}

func TestValidator_Middleware(t *testing.T) {
	validator := NewValidator()

	rules := []ValidationRule{
		{Field: "name", Type: "required", DataType: "string"},
		{Field: "email", Type: "required", DataType: "email"},
		{Field: "age", Type: "optional", DataType: "int"},
	}

	middleware := validator.Middleware(rules)

	tests := []struct {
		name           string
		method         string
		body           interface{}
		queryParams    map[string]string
		wantStatusCode int
		wantError      bool
	}{
		{
			name:   "valid POST request",
			method: "POST",
			body: map[string]interface{}{
				"name":  "John Doe",
				"email": "john@example.com",
				"age":   30,
			},
			wantStatusCode: 200,
			wantError:      false,
		},
		{
			name:   "invalid POST request - missing required field",
			method: "POST",
			body: map[string]interface{}{
				"name": "John Doe",
			},
			wantStatusCode: 400,
			wantError:      true,
		},
		{
			name:           "invalid POST request - bad JSON",
			method:         "POST",
			body:           "invalid json",
			wantStatusCode: 400,
			wantError:      true,
		},
		{
			name:   "valid GET request with query params",
			method: "GET",
			queryParams: map[string]string{
				"name":  "John Doe",
				"email": "john@example.com",
			},
			wantStatusCode: 200,
			wantError:      false,
		},
		{
			name:   "invalid GET request - missing required field",
			method: "GET",
			queryParams: map[string]string{
				"name": "John Doe",
			},
			wantStatusCode: 400,
			wantError:      true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			app := fiber.New()

			// Add validation middleware
			app.Use(middleware)

			// Add test endpoint
			app.All("/test", func(c *fiber.Ctx) error {
				validatedData := GetValidatedData(c)
				return c.JSON(fiber.Map{
					"success": true,
					"data":    validatedData,
				})
			})

			// Create request
			var req *http.Request
			if tt.method == "POST" || tt.method == "PUT" || tt.method == "PATCH" {
				var bodyBytes []byte
				if bodyStr, ok := tt.body.(string); ok {
					bodyBytes = []byte(bodyStr)
				} else {
					bodyBytes, _ = json.Marshal(tt.body)
				}
				req = httptest.NewRequest(tt.method, "/test", bytes.NewReader(bodyBytes))
				req.Header.Set("Content-Type", "application/json")
			} else {
				testUrl := "/test"
				if len(tt.queryParams) > 0 {
					params := url.Values{}
					for key, value := range tt.queryParams {
						params.Add(key, value)
					}
					testUrl += "?" + params.Encode()
				}
				req = httptest.NewRequest(tt.method, testUrl, nil)
			}

			// Execute request
			resp, err := app.Test(req, -1)
			if err != nil {
				t.Fatalf("Request failed: %v", err)
			}

			// Check status code
			if resp.StatusCode != tt.wantStatusCode {
				t.Errorf("Expected status code %d, got %d", tt.wantStatusCode, resp.StatusCode)
			}

			// Read response body
			body, err := io.ReadAll(resp.Body)
			if err != nil {
				t.Fatalf("Failed to read response body: %v", err)
			}

			// Check if response contains error when expected
			if tt.wantError {
				if !strings.Contains(string(body), "error") {
					t.Error("Expected error response but got success")
				}
			} else {
				if strings.Contains(string(body), "error") {
					t.Errorf("Expected success response but got error: %s", string(body))
				}
			}
		})
	}
}

func TestGetValidatedData(t *testing.T) {
	app := fiber.New()

	// Test endpoint that stores validated data
	app.Get("/test", func(c *fiber.Ctx) error {
		testData := map[string]interface{}{
			"name":  "John Doe",
			"email": "john@example.com",
		}
		c.Locals("validated_data", testData)

		retrievedData := GetValidatedData(c)
		return c.JSON(retrievedData)
	})

	// Test endpoint without validated data
	app.Get("/empty", func(c *fiber.Ctx) error {
		retrievedData := GetValidatedData(c)
		return c.JSON(retrievedData)
	})

	tests := []struct {
		name     string
		endpoint string
		wantKeys []string
	}{
		{
			name:     "with validated data",
			endpoint: "/test",
			wantKeys: []string{"name", "email"},
		},
		{
			name:     "without validated data",
			endpoint: "/empty",
			wantKeys: []string{},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			req := httptest.NewRequest("GET", tt.endpoint, nil)
			resp, err := app.Test(req, -1)
			if err != nil {
				t.Fatalf("Request failed: %v", err)
			}

			body, err := io.ReadAll(resp.Body)
			if err != nil {
				t.Fatalf("Failed to read response body: %v", err)
			}

			var result map[string]interface{}
			if err := json.Unmarshal(body, &result); err != nil {
				t.Fatalf("Failed to parse JSON response: %v", err)
			}

			if len(tt.wantKeys) == 0 {
				if len(result) != 0 {
					t.Error("Expected empty result but got data")
				}
			} else {
				for _, key := range tt.wantKeys {
					if _, exists := result[key]; !exists {
						t.Errorf("Expected key %s in result", key)
					}
				}
			}
		})
	}
}

func TestValidationError_JSON(t *testing.T) {
	err := ValidationError{
		Field:   "email",
		Message: "Invalid email format",
		Value:   "invalid-email",
	}

	jsonBytes, jsonErr := json.Marshal(err)
	if jsonErr != nil {
		t.Fatalf("Failed to marshal ValidationError: %v", jsonErr)
	}

	var unmarshaled ValidationError
	if unmarshalErr := json.Unmarshal(jsonBytes, &unmarshaled); unmarshalErr != nil {
		t.Fatalf("Failed to unmarshal ValidationError: %v", unmarshalErr)
	}

	if !reflect.DeepEqual(err, unmarshaled) {
		t.Errorf("ValidationError marshal/unmarshal mismatch: got %+v, want %+v", unmarshaled, err)
	}
}

func TestValidationResult_JSON(t *testing.T) {
	result := ValidationResult{
		Valid: false,
		Errors: []ValidationError{
			{Field: "name", Message: "Required field", Value: nil},
			{Field: "email", Message: "Invalid email", Value: "bad-email"},
		},
		Data: map[string]interface{}{
			"status": "active",
		},
	}

	jsonBytes, jsonErr := json.Marshal(result)
	if jsonErr != nil {
		t.Fatalf("Failed to marshal ValidationResult: %v", jsonErr)
	}

	var unmarshaled ValidationResult
	if unmarshalErr := json.Unmarshal(jsonBytes, &unmarshaled); unmarshalErr != nil {
		t.Fatalf("Failed to unmarshal ValidationResult: %v", unmarshalErr)
	}

	if unmarshaled.Valid != result.Valid {
		t.Errorf("Valid field mismatch: got %v, want %v", unmarshaled.Valid, result.Valid)
	}

	if len(unmarshaled.Errors) != len(result.Errors) {
		t.Errorf("Errors length mismatch: got %d, want %d", len(unmarshaled.Errors), len(result.Errors))
	}

	if len(unmarshaled.Data) != len(result.Data) {
		t.Errorf("Data length mismatch: got %d, want %d", len(unmarshaled.Data), len(result.Data))
	}
}
