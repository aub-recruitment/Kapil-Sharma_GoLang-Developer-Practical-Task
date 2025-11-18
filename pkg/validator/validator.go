/*
Package validator provides struct validation for request data.

This package implements a custom validation system that checks struct fields
based on validation tags. It supports common validations like:
  - required: Field must not be empty
  - email: Valid email format
  - password: Minimum 8 chars with uppercase, lowercase, and digit
  - phone: Valid phone number format
  - url: Valid URL format
  - min/max: String length constraints
  - gte: Minimum numeric value
  - oneof: Value must be one of the specified options

The validator is designed to be a lightweight alternative to external validation
libraries, providing clear error messages for API responses.
*/
package validator

import (
	"errors"
	"fmt"
	"reflect"
	"regexp"
	"strings"
)

// ValidationError represents a single validation error
type ValidationError struct {
	Field   string `json:"field"`
	Message string `json:"message"`
}

type ValidationErrors []ValidationError

func (v ValidationErrors) Error() string {
	var msgs []string
	for _, e := range v {
		msgs = append(msgs, fmt.Sprintf("%s: %s", e.Field, e.Message))
	}
	return strings.Join(msgs, "; ")
}

// Validator is a simple struct validator
type Validator struct{}

var defaultValidator = &Validator{}

func Get() *Validator {
	return defaultValidator
}

// Struct validates a struct based on struct tags
func (v *Validator) Struct(s interface{}) error {
	val := reflect.ValueOf(s)
	if val.Kind() == reflect.Ptr {
		val = val.Elem()
	}

	if val.Kind() != reflect.Struct {
		return errors.New("validation target must be a struct")
	}

	var validationErrors ValidationErrors

	for i := 0; i < val.NumField(); i++ {
		field := val.Type().Field(i)
		fieldValue := val.Field(i)
		tag := field.Tag.Get("validate")

		if tag == "" {
			continue
		}

		fieldName := field.Tag.Get("json")
		if fieldName == "" || fieldName == "-" {
			fieldName = strings.ToLower(field.Name)
		}
		// Remove omitempty and other options
		if idx := strings.Index(fieldName, ","); idx != -1 {
			fieldName = fieldName[:idx]
		}

		rules := strings.Split(tag, ",")
		isOmitempty := false
		for _, rule := range rules {
			if rule == "omitempty" {
				isOmitempty = true
				break
			}
		}

		// Skip validation if omitempty and field is zero
		if isOmitempty && isZero(fieldValue) {
			continue
		}

		for _, rule := range rules {
			if rule == "omitempty" {
				continue
			}
			if err := v.validateRule(fieldName, fieldValue, rule); err != nil {
				validationErrors = append(validationErrors, *err)
			}
		}
	}

	if len(validationErrors) > 0 {
		return validationErrors
	}
	return nil
}

func (v *Validator) validateRule(fieldName string, value reflect.Value, rule string) *ValidationError {
	parts := strings.Split(rule, "=")
	ruleName := parts[0]
	var ruleParam string
	if len(parts) > 1 {
		ruleParam = parts[1]
	}

	switch ruleName {
	case "required":
		if isRequiredEmpty(value) {
			return &ValidationError{Field: fieldName, Message: "This field is required"}
		}
	case "email":
		if !isZero(value) {
			str := value.String()
			if !isValidEmail(str) {
				return &ValidationError{Field: fieldName, Message: "Invalid email format"}
			}
		}
	case "min":
		if !isZero(value) && value.Kind() == reflect.String {
			if len(value.String()) < parseInt(ruleParam) {
				return &ValidationError{Field: fieldName, Message: "Value is too short"}
			}
		}
		if value.Kind() == reflect.Slice || value.Kind() == reflect.Array {
			if value.Len() < parseInt(ruleParam) {
				return &ValidationError{Field: fieldName, Message: "Must have at least " + ruleParam + " items"}
			}
		}
	case "max":
		if !isZero(value) && value.Kind() == reflect.String {
			if len(value.String()) > parseInt(ruleParam) {
				return &ValidationError{Field: fieldName, Message: "Value is too long"}
			}
		}
	case "gte":
		// For numeric types, always check gte (including when value is 0)
		switch value.Kind() {
		case reflect.Int, reflect.Int64:
			if value.Int() < int64(parseInt(ruleParam)) {
				return &ValidationError{Field: fieldName, Message: "Value must be greater than or equal to " + ruleParam}
			}
		case reflect.Float64:
			if value.Float() < float64(parseInt(ruleParam)) {
				return &ValidationError{Field: fieldName, Message: "Value must be greater than or equal to " + ruleParam}
			}
		}
	case "password":
		if !isZero(value) {
			str := value.String()
			if !isValidPassword(str) {
				return &ValidationError{Field: fieldName, Message: "Password must be at least 8 characters with uppercase, lowercase, and digit"}
			}
		}
	case "phone":
		if !isZero(value) {
			str := value.String()
			if !isValidPhone(str) {
				return &ValidationError{Field: fieldName, Message: "Invalid phone number format"}
			}
		}
	case "url":
		if !isZero(value) {
			str := value.String()
			if !isValidURL(str) {
				return &ValidationError{Field: fieldName, Message: "Invalid URL format"}
			}
		}
	case "oneof":
		if !isZero(value) {
			str := fmt.Sprintf("%v", value.Interface())
			options := strings.Split(ruleParam, " ")
			found := false
			for _, opt := range options {
				if str == opt {
					found = true
					break
				}
			}
			if !found {
				return &ValidationError{Field: fieldName, Message: "Invalid value, must be one of: " + ruleParam}
			}
		}
	}

	return nil
}

func isZero(v reflect.Value) bool {
	switch v.Kind() {
	case reflect.String:
		return v.String() == ""
	case reflect.Int, reflect.Int64:
		return v.Int() == 0
	case reflect.Float64:
		return v.Float() == 0
	case reflect.Slice, reflect.Array:
		return v.Len() == 0
	case reflect.Ptr, reflect.Interface:
		return v.IsNil()
	case reflect.Bool:
		return !v.Bool()
	case reflect.Struct:
		// Check if it's a zero value struct
		return reflect.DeepEqual(v.Interface(), reflect.Zero(v.Type()).Interface())
	}
	return false
}

// isRequiredEmpty checks if a value should be considered empty for 'required' validation
// Unlike isZero, this does NOT treat 0 as empty for numeric types
func isRequiredEmpty(v reflect.Value) bool {
	switch v.Kind() {
	case reflect.String:
		return v.String() == ""
	case reflect.Slice, reflect.Array:
		return v.Len() == 0
	case reflect.Ptr, reflect.Interface:
		return v.IsNil()
	case reflect.Struct:
		return reflect.DeepEqual(v.Interface(), reflect.Zero(v.Type()).Interface())
	}
	// For numeric types (int, float), 0 is a valid value, not "empty"
	return false
}

func parseInt(s string) int {
	var result int
	fmt.Sscanf(s, "%d", &result)
	return result
}

func isValidEmail(email string) bool {
	pattern := `^[a-zA-Z0-9._%+-]+@[a-zA-Z0-9.-]+\.[a-zA-Z]{2,}$`
	matched, _ := regexp.MatchString(pattern, email)
	return matched
}

func isValidPassword(password string) bool {
	if len(password) < 8 {
		return false
	}
	hasUpper := regexp.MustCompile(`[A-Z]`).MatchString(password)
	hasLower := regexp.MustCompile(`[a-z]`).MatchString(password)
	hasDigit := regexp.MustCompile(`[0-9]`).MatchString(password)
	return hasUpper && hasLower && hasDigit
}

func isValidPhone(phone string) bool {
	if phone == "" {
		return true
	}
	matched, _ := regexp.MatchString(`^\+?[1-9]\d{9,14}$`, phone)
	return matched
}

func isValidURL(url string) bool {
	matched, _ := regexp.MatchString(`^https?://[^\s/$.?#].[^\s]*$`, url)
	return matched
}

// FormatValidationErrors formats validation errors
func FormatValidationErrors(err error) []ValidationError {
	if ve, ok := err.(ValidationErrors); ok {
		return ve
	}
	return []ValidationError{{Field: "unknown", Message: err.Error()}}
}
