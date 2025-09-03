package validation

import (
	"fmt"
	"net/mail"
	"time"
)

// validateDataType performs efficient data type validation
func (v *Validator) validateDataType(fieldName string, value interface{}, dataType string) *ValidationError {
	switch dataType {
	case "string":
		return v.validateStringType(fieldName, value)
	case "int":
		return v.validateIntType(fieldName, value)
	case "float":
		return v.validateFloatType(fieldName, value)
	case "bool":
		return v.validateBoolType(fieldName, value)
	case "email":
		return v.validateEmailType(fieldName, value)
	case "uuid":
		return v.validateUUIDType(fieldName, value)
	case "ip":
		return v.validateIPType(fieldName, value)
	case "datetime":
		return v.validateDateTimeType(fieldName, value)
	}
	return nil
}

// validateStringType validates string type
func (v *Validator) validateStringType(fieldName string, value interface{}) *ValidationError {
	if _, ok := value.(string); !ok {
		return &ValidationError{
			Field:   fieldName,
			Message: fmt.Sprintf("Field '%s' must be a string", fieldName),
			Value:   value,
		}
	}
	return nil
}

// validateIntType validates integer type
func (v *Validator) validateIntType(fieldName string, value interface{}) *ValidationError {
	if !v.isInteger(value) {
		return &ValidationError{
			Field:   fieldName,
			Message: fmt.Sprintf("Field '%s' must be an integer", fieldName),
			Value:   value,
		}
	}
	return nil
}

// validateFloatType validates float type
func (v *Validator) validateFloatType(fieldName string, value interface{}) *ValidationError {
	if !v.isNumeric(value) {
		return &ValidationError{
			Field:   fieldName,
			Message: fmt.Sprintf("Field '%s' must be a number", fieldName),
			Value:   value,
		}
	}
	return nil
}

// validateBoolType validates boolean type
func (v *Validator) validateBoolType(fieldName string, value interface{}) *ValidationError {
	if _, ok := value.(bool); !ok {
		return &ValidationError{
			Field:   fieldName,
			Message: fmt.Sprintf("Field '%s' must be a boolean", fieldName),
			Value:   value,
		}
	}
	return nil
}

// validateEmailType validates email type
func (v *Validator) validateEmailType(fieldName string, value interface{}) *ValidationError {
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
	return nil
}

// validateUUIDType validates UUID type
func (v *Validator) validateUUIDType(fieldName string, value interface{}) *ValidationError {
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
	return nil
}

// validateIPType validates IP address type
func (v *Validator) validateIPType(fieldName string, value interface{}) *ValidationError {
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
	return nil
}

// validateDateTimeType validates datetime type
func (v *Validator) validateDateTimeType(fieldName string, value interface{}) *ValidationError {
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
	return nil
}

// isValidEmail validates email with both regex and Go's mail.ParseAddress
func (v *Validator) isValidEmail(email string) bool {
	if !v.emailRegex.MatchString(email) {
		return false
	}

	_, err := mail.ParseAddress(email)
	return err == nil
}
