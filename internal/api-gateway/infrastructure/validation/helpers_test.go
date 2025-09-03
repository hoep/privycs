package validation

import (
	"testing"
)

func TestValidator_isEmpty(t *testing.T) {
	validator := NewValidator()

	tests := []struct {
		name  string
		value interface{}
		want  bool
	}{
		{
			name:  "nil value",
			value: nil,
			want:  true,
		},
		{
			name:  "empty string",
			value: "",
			want:  true,
		},
		{
			name:  "whitespace string",
			value: "   ",
			want:  true,
		},
		{
			name:  "tab and newline string",
			value: "\t\n ",
			want:  true,
		},
		{
			name:  "non-empty string",
			value: "hello",
			want:  false,
		},
		{
			name:  "string with content and whitespace",
			value: "  hello  ",
			want:  false,
		},
		{
			name:  "empty slice",
			value: []interface{}{},
			want:  true,
		},
		{
			name:  "non-empty slice",
			value: []interface{}{"item"},
			want:  false,
		},
		{
			name:  "empty map",
			value: map[string]interface{}{},
			want:  true,
		},
		{
			name:  "non-empty map",
			value: map[string]interface{}{"key": "value"},
			want:  false,
		},
		{
			name:  "zero int",
			value: 0,
			want:  true,
		},
		{
			name:  "non-zero int",
			value: 42,
			want:  false,
		},
		{
			name:  "zero float",
			value: 0.0,
			want:  true,
		},
		{
			name:  "non-zero float",
			value: 3.14,
			want:  false,
		},
		{
			name:  "false boolean",
			value: false,
			want:  true,
		},
		{
			name:  "true boolean",
			value: true,
			want:  false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := validator.isEmpty(tt.value); got != tt.want {
				t.Errorf("isEmpty() = %v, want %v", got, tt.want)
			}
		})
	}
}

func TestValidator_isInteger(t *testing.T) {
	validator := NewValidator()

	tests := []struct {
		name  string
		value interface{}
		want  bool
	}{
		{
			name:  "int",
			value: 42,
			want:  true,
		},
		{
			name:  "int8",
			value: int8(127),
			want:  true,
		},
		{
			name:  "int16",
			value: int16(32767),
			want:  true,
		},
		{
			name:  "int32",
			value: int32(2147483647),
			want:  true,
		},
		{
			name:  "int64",
			value: int64(9223372036854775807),
			want:  true,
		},
		{
			name:  "uint",
			value: uint(42),
			want:  true,
		},
		{
			name:  "uint8",
			value: uint8(255),
			want:  true,
		},
		{
			name:  "uint16",
			value: uint16(65535),
			want:  true,
		},
		{
			name:  "uint32",
			value: uint32(4294967295),
			want:  true,
		},
		{
			name:  "uint64",
			value: uint64(18446744073709551615),
			want:  true,
		},
		{
			name:  "float64 that represents integer",
			value: 123.0,
			want:  true,
		},
		{
			name:  "float64 with decimal",
			value: 123.45,
			want:  false,
		},
		{
			name:  "negative float that represents integer",
			value: -456.0,
			want:  true,
		},
		{
			name:  "string integer",
			value: "123",
			want:  true,
		},
		{
			name:  "string negative integer",
			value: "-456",
			want:  true,
		},
		{
			name:  "string float",
			value: "123.45",
			want:  false,
		},
		{
			name:  "string non-numeric",
			value: "not a number",
			want:  false,
		},
		{
			name:  "empty string",
			value: "",
			want:  false,
		},
		{
			name:  "boolean",
			value: true,
			want:  false,
		},
		{
			name:  "nil",
			value: nil,
			want:  false,
		},
		{
			name:  "slice",
			value: []int{1, 2, 3},
			want:  false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := validator.isInteger(tt.value); got != tt.want {
				t.Errorf("isInteger() = %v, want %v for value %v (%T)", got, tt.want, tt.value, tt.value)
			}
		})
	}
}

func TestValidator_isNumeric(t *testing.T) {
	validator := NewValidator()

	tests := []struct {
		name  string
		value interface{}
		want  bool
	}{
		{
			name:  "int",
			value: 42,
			want:  true,
		},
		{
			name:  "int8",
			value: int8(127),
			want:  true,
		},
		{
			name:  "int16",
			value: int16(32767),
			want:  true,
		},
		{
			name:  "int32",
			value: int32(2147483647),
			want:  true,
		},
		{
			name:  "int64",
			value: int64(9223372036854775807),
			want:  true,
		},
		{
			name:  "uint",
			value: uint(42),
			want:  true,
		},
		{
			name:  "uint8",
			value: uint8(255),
			want:  true,
		},
		{
			name:  "uint16",
			value: uint16(65535),
			want:  true,
		},
		{
			name:  "uint32",
			value: uint32(4294967295),
			want:  true,
		},
		{
			name:  "uint64",
			value: uint64(18446744073709551615),
			want:  true,
		},
		{
			name:  "float32",
			value: float32(3.14),
			want:  true,
		},
		{
			name:  "float64",
			value: 3.14159,
			want:  true,
		},
		{
			name:  "negative float64",
			value: -2.718,
			want:  true,
		},
		{
			name:  "string integer",
			value: "123",
			want:  true,
		},
		{
			name:  "string negative integer",
			value: "-456",
			want:  true,
		},
		{
			name:  "string float",
			value: "123.45",
			want:  true,
		},
		{
			name:  "string negative float",
			value: "-67.89",
			want:  true,
		},
		{
			name:  "string scientific notation",
			value: "1.23e+10",
			want:  true,
		},
		{
			name:  "string non-numeric",
			value: "not a number",
			want:  false,
		},
		{
			name:  "empty string",
			value: "",
			want:  false,
		},
		{
			name:  "string with spaces",
			value: " 123 ",
			want:  false, // strconv.ParseFloat doesn't handle spaces
		},
		{
			name:  "boolean",
			value: true,
			want:  false,
		},
		{
			name:  "nil",
			value: nil,
			want:  false,
		},
		{
			name:  "slice",
			value: []int{1, 2, 3},
			want:  false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := validator.isNumeric(tt.value); got != tt.want {
				t.Errorf("isNumeric() = %v, want %v for value %v (%T)", got, tt.want, tt.value, tt.value)
			}
		})
	}
}

func TestValidator_getNumericValue(t *testing.T) {
	validator := NewValidator()

	tests := []struct {
		name       string
		value      interface{}
		wantValue  float64
		wantExists bool
	}{
		{
			name:       "int",
			value:      42,
			wantValue:  42.0,
			wantExists: true,
		},
		{
			name:       "int8",
			value:      int8(-127),
			wantValue:  -127.0,
			wantExists: true,
		},
		{
			name:       "int16",
			value:      int16(32767),
			wantValue:  32767.0,
			wantExists: true,
		},
		{
			name:       "int32",
			value:      int32(-2147483647),
			wantValue:  -2147483647.0,
			wantExists: true,
		},
		{
			name:       "int64",
			value:      int64(9223372036854775000), // Use smaller number to avoid precision issues
			wantValue:  9223372036854775000.0,
			wantExists: true,
		},
		{
			name:       "uint",
			value:      uint(42),
			wantValue:  42.0,
			wantExists: true,
		},
		{
			name:       "uint8",
			value:      uint8(255),
			wantValue:  255.0,
			wantExists: true,
		},
		{
			name:       "uint16",
			value:      uint16(65535),
			wantValue:  65535.0,
			wantExists: true,
		},
		{
			name:       "uint32",
			value:      uint32(4294967295),
			wantValue:  4294967295.0,
			wantExists: true,
		},
		{
			name:       "uint64",
			value:      uint64(18446744073709551000), // Use smaller number to avoid precision issues
			wantValue:  18446744073709551000.0,
			wantExists: true,
		},
		{
			name:       "float32",
			value:      float32(3.14),
			wantValue:  3.140000104904175, // float32 precision
			wantExists: true,
		},
		{
			name:       "float64",
			value:      3.14159,
			wantValue:  3.14159,
			wantExists: true,
		},
		{
			name:       "negative float64",
			value:      -2.718,
			wantValue:  -2.718,
			wantExists: true,
		},
		{
			name:       "string integer",
			value:      "123",
			wantValue:  123.0,
			wantExists: true,
		},
		{
			name:       "string negative integer",
			value:      "-456",
			wantValue:  -456.0,
			wantExists: true,
		},
		{
			name:       "string float",
			value:      "123.45",
			wantValue:  123.45,
			wantExists: true,
		},
		{
			name:       "string negative float",
			value:      "-67.89",
			wantValue:  -67.89,
			wantExists: true,
		},
		{
			name:       "string scientific notation",
			value:      "1.23e+2",
			wantValue:  123.0,
			wantExists: true,
		},
		{
			name:       "string non-numeric",
			value:      "not a number",
			wantValue:  0,
			wantExists: false,
		},
		{
			name:       "empty string",
			value:      "",
			wantValue:  0,
			wantExists: false,
		},
		{
			name:       "boolean",
			value:      true,
			wantValue:  0,
			wantExists: false,
		},
		{
			name:       "nil",
			value:      nil,
			wantValue:  0,
			wantExists: false,
		},
		{
			name:       "slice",
			value:      []int{1, 2, 3},
			wantValue:  0,
			wantExists: false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			gotValue, gotExists := validator.getNumericValue(tt.value)
			if gotExists != tt.wantExists {
				t.Errorf("getNumericValue() exists = %v, want %v", gotExists, tt.wantExists)
				return
			}
			if tt.wantExists && gotValue != tt.wantValue {
				t.Errorf("getNumericValue() value = %v, want %v", gotValue, tt.wantValue)
			}
		})
	}
}

func TestValidator_evaluateCondition(t *testing.T) {
	validator := NewValidator()

	tests := []struct {
		name      string
		data      map[string]interface{}
		condition string
		want      bool
	}{
		{
			name: "simple equality true",
			data: map[string]interface{}{
				"status": "active",
			},
			condition: "status=active",
			want:      true,
		},
		{
			name: "simple equality false",
			data: map[string]interface{}{
				"status": "inactive",
			},
			condition: "status=active",
			want:      false,
		},
		{
			name: "equality with number",
			data: map[string]interface{}{
				"count": 42,
			},
			condition: "count=42",
			want:      true,
		},
		{
			name: "equality with boolean",
			data: map[string]interface{}{
				"enabled": true,
			},
			condition: "enabled=true",
			want:      true,
		},
		{
			name: "field not exists",
			data: map[string]interface{}{
				"other": "value",
			},
			condition: "status=active",
			want:      false,
		},
		{
			name: "negation with exclamation",
			data: map[string]interface{}{
				"status": "inactive",
			},
			condition: "status!=active",
			want:      true,
		},
		{
			name: "negation false case",
			data: map[string]interface{}{
				"status": "active",
			},
			condition: "status!=active",
			want:      false,
		},
		{
			name: "negation field not exists",
			data: map[string]interface{}{
				"other": "value",
			},
			condition: "status!=active",
			want:      false,
		},
		{
			name: "condition without equals sign",
			data: map[string]interface{}{
				"status": "active",
			},
			condition: "status",
			want:      false,
		},
		{
			name: "malformed condition",
			data: map[string]interface{}{
				"status": "active",
			},
			condition: "status=",
			want:      false,
		},
		{
			name: "multiple equals signs (takes first)",
			data: map[string]interface{}{
				"formula": "a=b",
			},
			condition: "formula=a=b",
			want:      true,
		},
		{
			name: "whitespace handling",
			data: map[string]interface{}{
				"status": "active",
			},
			condition: " status = active ",
			want:      true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := validator.evaluateCondition(tt.data, tt.condition); got != tt.want {
				t.Errorf("evaluateCondition() = %v, want %v", got, tt.want)
			}
		})
	}
}

func TestGenerateSessionID(t *testing.T) {
	sessionID1 := generateSessionID()
	sessionID2 := generateSessionID()

	// Test that session ID is not empty
	if len(sessionID1) == 0 {
		t.Error("generateSessionID() returned empty string")
	}

	// Test that session ID has expected length (32 bytes * 2 chars per byte = 64 chars)
	if len(sessionID1) != 64 {
		t.Errorf("generateSessionID() returned ID with length %d, expected 64", len(sessionID1))
	}

	// Test that multiple calls return different IDs
	if sessionID1 == sessionID2 {
		t.Error("generateSessionID() returned same ID twice, should be unique")
	}

	// Test that session ID contains only hex characters
	for _, char := range sessionID1 {
		if !((char >= '0' && char <= '9') || (char >= 'a' && char <= 'f')) {
			t.Errorf("generateSessionID() returned ID with invalid character: %c", char)
		}
	}

	// Test multiple generations to ensure uniqueness
	sessionIDs := make(map[string]bool)
	for i := 0; i < 1000; i++ {
		id := generateSessionID()
		if sessionIDs[id] {
			t.Errorf("generateSessionID() generated duplicate ID: %s", id)
			break
		}
		sessionIDs[id] = true
	}
}
