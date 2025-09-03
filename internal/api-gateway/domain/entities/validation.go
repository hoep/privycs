package entities

import "fmt"

// ValidationRule represents a validation constraint entity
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

// ValidationError represents a validation error entity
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

// Error implements error interface for ValidationError
func (ve ValidationError) Error() string {
	return fmt.Sprintf("%s: %s", ve.Field, ve.Message)
}

// IsRequired checks if field is required
func (vr ValidationRule) IsRequired() bool {
	return vr.Type == "required"
}

// IsOptional checks if field is optional
func (vr ValidationRule) IsOptional() bool {
	return vr.Type == "optional"
}

// IsConditional checks if field is conditional
func (vr ValidationRule) IsConditional() bool {
	return vr.Type == "conditional"
}

// HasConstraints checks if rule has validation constraints
func (vr ValidationRule) HasConstraints() bool {
	return vr.Constraints.MinLength > 0 ||
		vr.Constraints.MaxLength > 0 ||
		vr.Constraints.Min != 0 ||
		vr.Constraints.Max != 0 ||
		vr.Constraints.Pattern != ""
}

// HasOptions checks if rule has enum options
func (vr ValidationRule) HasOptions() bool {
	return len(vr.Options) > 0
}

// HasDefault checks if rule has default value
func (vr ValidationRule) HasDefault() bool {
	return vr.Default != nil
}

// AddError adds validation error to result
func (vr *ValidationResult) AddError(field, message string, value interface{}) {
	vr.Valid = false
	vr.Errors = append(vr.Errors, ValidationError{
		Field:   field,
		Message: message,
		Value:   value,
	})
}

// AddData adds validated data to result
func (vr *ValidationResult) AddData(field string, value interface{}) {
	if vr.Data == nil {
		vr.Data = make(map[string]interface{})
	}
	vr.Data[field] = value
}
