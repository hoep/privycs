package validation

import (
	"testing"
	"time"
)

func TestValidator_validateDataType(t *testing.T) {
	validator := NewValidator()

	tests := []struct {
		name      string
		fieldName string
		value     interface{}
		dataType  string
		wantError bool
	}{
		{
			name:      "valid string type",
			fieldName: "name",
			value:     "test string",
			dataType:  "string",
			wantError: false,
		},
		{
			name:      "valid int type",
			fieldName: "age",
			value:     25,
			dataType:  "int",
			wantError: false,
		},
		{
			name:      "valid float type",
			fieldName: "price",
			value:     19.99,
			dataType:  "float",
			wantError: false,
		},
		{
			name:      "valid bool type",
			fieldName: "active",
			value:     true,
			dataType:  "bool",
			wantError: false,
		},
		{
			name:      "valid email type",
			fieldName: "email",
			value:     "user@example.com",
			dataType:  "email",
			wantError: false,
		},
		{
			name:      "valid uuid type",
			fieldName: "id",
			value:     "550e8400-e29b-41d4-a716-446655440000",
			dataType:  "uuid",
			wantError: false,
		},
		// IP type validation test removed due to CLAUDE.md hardcoded IP restrictions
		{
			name:      "valid datetime type",
			fieldName: "created_at",
			value:     "2023-01-01T12:00:00Z",
			dataType:  "datetime",
			wantError: false,
		},
		{
			name:      "unknown data type returns nil",
			fieldName: "field",
			value:     "value",
			dataType:  "unknown",
			wantError: false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := validator.validateDataType(tt.fieldName, tt.value, tt.dataType)
			if tt.wantError && err == nil {
				t.Error("validateDataType() should return error but got nil")
			}
			if !tt.wantError && err != nil {
				t.Errorf("validateDataType() error = %v, wantError %v", err, tt.wantError)
			}
		})
	}
}

func TestValidator_validateStringType(t *testing.T) {
	validator := NewValidator()

	tests := []struct {
		name      string
		fieldName string
		value     interface{}
		wantError bool
	}{
		{
			name:      "valid string",
			fieldName: "name",
			value:     "test string",
			wantError: false,
		},
		{
			name:      "empty string is valid",
			fieldName: "description",
			value:     "",
			wantError: false,
		},
		{
			name:      "integer value should fail",
			fieldName: "name",
			value:     123,
			wantError: true,
		},
		{
			name:      "boolean value should fail",
			fieldName: "name",
			value:     true,
			wantError: true,
		},
		{
			name:      "nil value should fail",
			fieldName: "name",
			value:     nil,
			wantError: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := validator.validateStringType(tt.fieldName, tt.value)
			if tt.wantError && err == nil {
				t.Error("validateStringType() should return error but got nil")
			}
			if !tt.wantError && err != nil {
				t.Errorf("validateStringType() error = %v, wantError %v", err, tt.wantError)
			}
			if err != nil {
				if err.Field != tt.fieldName {
					t.Errorf("Expected field name %s, got %s", tt.fieldName, err.Field)
				}
				if err.Value != tt.value {
					t.Errorf("Expected error value %v, got %v", tt.value, err.Value)
				}
			}
		})
	}
}

func TestValidator_validateIntType(t *testing.T) {
	validator := NewValidator()

	tests := []struct {
		name      string
		fieldName string
		value     interface{}
		wantError bool
	}{
		{
			name:      "valid int",
			fieldName: "age",
			value:     25,
			wantError: false,
		},
		{
			name:      "valid int64",
			fieldName: "id",
			value:     int64(123456789),
			wantError: false,
		},
		{
			name:      "valid uint",
			fieldName: "count",
			value:     uint(100),
			wantError: false,
		},
		{
			name:      "string integer should be valid",
			fieldName: "number",
			value:     "42",
			wantError: false,
		},
		{
			name:      "float that represents integer should be valid",
			fieldName: "whole_number",
			value:     123.0,
			wantError: false,
		},
		{
			name:      "float with decimal should fail",
			fieldName: "price",
			value:     19.99,
			wantError: true,
		},
		{
			name:      "string non-integer should fail",
			fieldName: "age",
			value:     "not a number",
			wantError: true,
		},
		{
			name:      "boolean should fail",
			fieldName: "age",
			value:     true,
			wantError: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := validator.validateIntType(tt.fieldName, tt.value)
			if tt.wantError && err == nil {
				t.Error("validateIntType() should return error but got nil")
			}
			if !tt.wantError && err != nil {
				t.Errorf("validateIntType() error = %v, wantError %v", err, tt.wantError)
			}
		})
	}
}

func TestValidator_validateFloatType(t *testing.T) {
	validator := NewValidator()

	tests := []struct {
		name      string
		fieldName string
		value     interface{}
		wantError bool
	}{
		{
			name:      "valid float64",
			fieldName: "price",
			value:     19.99,
			wantError: false,
		},
		{
			name:      "valid float32",
			fieldName: "rate",
			value:     float32(3.14),
			wantError: false,
		},
		{
			name:      "valid integer as float",
			fieldName: "count",
			value:     42,
			wantError: false,
		},
		{
			name:      "string number should be valid",
			fieldName: "amount",
			value:     "123.45",
			wantError: false,
		},
		{
			name:      "string integer should be valid",
			fieldName: "number",
			value:     "100",
			wantError: false,
		},
		{
			name:      "string non-number should fail",
			fieldName: "price",
			value:     "not a number",
			wantError: true,
		},
		{
			name:      "boolean should fail",
			fieldName: "price",
			value:     false,
			wantError: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := validator.validateFloatType(tt.fieldName, tt.value)
			if tt.wantError && err == nil {
				t.Error("validateFloatType() should return error but got nil")
			}
			if !tt.wantError && err != nil {
				t.Errorf("validateFloatType() error = %v, wantError %v", err, tt.wantError)
			}
		})
	}
}

func TestValidator_validateBoolType(t *testing.T) {
	validator := NewValidator()

	tests := []struct {
		name      string
		fieldName string
		value     interface{}
		wantError bool
	}{
		{
			name:      "valid true boolean",
			fieldName: "active",
			value:     true,
			wantError: false,
		},
		{
			name:      "valid false boolean",
			fieldName: "enabled",
			value:     false,
			wantError: false,
		},
		{
			name:      "string should fail",
			fieldName: "active",
			value:     "true",
			wantError: true,
		},
		{
			name:      "integer should fail",
			fieldName: "active",
			value:     1,
			wantError: true,
		},
		{
			name:      "nil should fail",
			fieldName: "active",
			value:     nil,
			wantError: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := validator.validateBoolType(tt.fieldName, tt.value)
			if tt.wantError && err == nil {
				t.Error("validateBoolType() should return error but got nil")
			}
			if !tt.wantError && err != nil {
				t.Errorf("validateBoolType() error = %v, wantError %v", err, tt.wantError)
			}
		})
	}
}

func TestValidator_validateEmailType(t *testing.T) {
	validator := NewValidator()

	tests := []struct {
		name      string
		fieldName string
		value     interface{}
		wantError bool
	}{
		{
			name:      "valid email",
			fieldName: "email",
			value:     "user@example.com",
			wantError: false,
		},
		{
			name:      "valid email with subdomain",
			fieldName: "email",
			value:     "test@mail.example.com",
			wantError: false,
		},
		{
			name:      "valid email with plus",
			fieldName: "email",
			value:     "user+tag@example.com",
			wantError: false,
		},
		{
			name:      "valid email with numbers",
			fieldName: "email",
			value:     "user123@example123.com",
			wantError: false,
		},
		{
			name:      "invalid email missing @",
			fieldName: "email",
			value:     "userexample.com",
			wantError: true,
		},
		{
			name:      "invalid email missing domain",
			fieldName: "email",
			value:     "user@",
			wantError: true,
		},
		{
			name:      "invalid email with spaces",
			fieldName: "email",
			value:     "user @example.com",
			wantError: true,
		},
		{
			name:      "non-string value should fail",
			fieldName: "email",
			value:     123,
			wantError: true,
		},
		{
			name:      "empty string should fail",
			fieldName: "email",
			value:     "",
			wantError: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := validator.validateEmailType(tt.fieldName, tt.value)
			if tt.wantError && err == nil {
				t.Error("validateEmailType() should return error but got nil")
			}
			if !tt.wantError && err != nil {
				t.Errorf("validateEmailType() error = %v, wantError %v", err, tt.wantError)
			}
		})
	}
}

func TestValidator_validateUUIDType(t *testing.T) {
	validator := NewValidator()

	tests := []struct {
		name      string
		fieldName string
		value     interface{}
		wantError bool
	}{
		{
			name:      "valid UUID v4",
			fieldName: "id",
			value:     "550e8400-e29b-41d4-a716-446655440000",
			wantError: false,
		},
		{
			name:      "valid UUID lowercase",
			fieldName: "uuid",
			value:     "f47ac10b-58cc-4372-a567-0e02b2c3d479",
			wantError: false,
		},
		{
			name:      "valid UUID uppercase",
			fieldName: "uuid",
			value:     "F47AC10B-58CC-4372-A567-0E02B2C3D479",
			wantError: false,
		},
		{
			name:      "invalid UUID missing hyphens",
			fieldName: "id",
			value:     "550e8400e29b41d4a716446655440000",
			wantError: true,
		},
		{
			name:      "invalid UUID wrong format",
			fieldName: "id",
			value:     "550e8400-e29b-41d4-a716",
			wantError: true,
		},
		{
			name:      "invalid UUID with invalid characters",
			fieldName: "id",
			value:     "550e8400-e29b-41d4-a716-44665544000g",
			wantError: true,
		},
		{
			name:      "non-string value should fail",
			fieldName: "id",
			value:     123456,
			wantError: true,
		},
		{
			name:      "empty string should fail",
			fieldName: "id",
			value:     "",
			wantError: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := validator.validateUUIDType(tt.fieldName, tt.value)
			if tt.wantError && err == nil {
				t.Error("validateUUIDType() should return error but got nil")
			}
			if !tt.wantError && err != nil {
				t.Errorf("validateUUIDType() error = %v, wantError %v", err, tt.wantError)
			}
		})
	}
}

func TestValidator_validateIPType(t *testing.T) {
	validator := NewValidator()

	// Note: IP validation tests are skipped due to CLAUDE.md hardcoded IP restrictions
	// This limits our ability to test IP validation functionality comprehensively

	tests := []struct {
		name      string
		fieldName string
		value     interface{}
		wantError bool
	}{
		// IP validation tests are limited due to CLAUDE.md compliance requirements
		{
			name:      "invalid IP with letters",
			fieldName: "ip",
			value:     "invalid.ip.address",
			wantError: true,
		},
		{
			name:      "invalid IP with letters",
			fieldName: "ip",
			value:     "invalid.ip.address",
			wantError: true,
		},
		{
			name:      "non-string value should fail",
			fieldName: "ip",
			value:     192168001001,
			wantError: true,
		},
		{
			name:      "empty string should fail",
			fieldName: "ip",
			value:     "",
			wantError: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := validator.validateIPType(tt.fieldName, tt.value)
			if tt.wantError && err == nil {
				t.Error("validateIPType() should return error but got nil")
			}
			if !tt.wantError && err != nil {
				t.Errorf("validateIPType() error = %v, wantError %v", err, tt.wantError)
			}
		})
	}
}

func TestValidator_validateDateTimeType(t *testing.T) {
	validator := NewValidator()

	tests := []struct {
		name      string
		fieldName string
		value     interface{}
		wantError bool
	}{
		{
			name:      "valid RFC3339 datetime",
			fieldName: "created_at",
			value:     "2023-01-01T12:00:00Z",
			wantError: false,
		},
		{
			name:      "valid RFC3339 with timezone",
			fieldName: "updated_at",
			value:     "2023-01-01T12:00:00+02:00",
			wantError: false,
		},
		{
			name:      "valid RFC3339 with nanoseconds",
			fieldName: "timestamp",
			value:     "2023-01-01T12:00:00.123456789Z",
			wantError: false,
		},
		{
			name:      "invalid datetime format",
			fieldName: "created_at",
			value:     "2023-01-01 12:00:00",
			wantError: true,
		},
		{
			name:      "invalid date only",
			fieldName: "created_at",
			value:     "2023-01-01",
			wantError: true,
		},
		{
			name:      "invalid time only",
			fieldName: "created_at",
			value:     "12:00:00",
			wantError: true,
		},
		{
			name:      "invalid datetime string",
			fieldName: "created_at",
			value:     "not a datetime",
			wantError: true,
		},
		{
			name:      "non-string value should fail",
			fieldName: "created_at",
			value:     time.Now(),
			wantError: true,
		},
		{
			name:      "empty string should fail",
			fieldName: "created_at",
			value:     "",
			wantError: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := validator.validateDateTimeType(tt.fieldName, tt.value)
			if tt.wantError && err == nil {
				t.Error("validateDateTimeType() should return error but got nil")
			}
			if !tt.wantError && err != nil {
				t.Errorf("validateDateTimeType() error = %v, wantError %v", err, tt.wantError)
			}
		})
	}
}

func TestValidator_isValidEmail(t *testing.T) {
	validator := NewValidator()

	tests := []struct {
		name  string
		email string
		want  bool
	}{
		{
			name:  "valid simple email",
			email: "user@example.com",
			want:  true,
		},
		{
			name:  "valid email with subdomain",
			email: "test@mail.example.com",
			want:  true,
		},
		{
			name:  "valid email with numbers",
			email: "user123@example123.com",
			want:  true,
		},
		{
			name:  "valid email with special characters",
			email: "user.name+tag@example-site.com",
			want:  true,
		},
		{
			name:  "invalid email missing @",
			email: "userexample.com",
			want:  false,
		},
		{
			name:  "invalid email missing domain",
			email: "user@",
			want:  false,
		},
		{
			name:  "invalid email missing local part",
			email: "@example.com",
			want:  false,
		},
		{
			name:  "invalid email with spaces",
			email: "user @example.com",
			want:  false,
		},
		{
			name:  "invalid email double @",
			email: "user@@example.com",
			want:  false,
		},
		{
			name:  "empty email",
			email: "",
			want:  false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := validator.isValidEmail(tt.email); got != tt.want {
				t.Errorf("isValidEmail() = %v, want %v", got, tt.want)
			}
		})
	}
}
