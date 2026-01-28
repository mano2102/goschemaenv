package config

import (
	"fmt"
	"reflect"
	"regexp"
	"strings"
	"time"
)

// ConfigValidationError aggregates multiple errors
type ConfigValidationError struct {
	Errors []string
}

func (e *ConfigValidationError) Error() string {
	return strings.Join(e.Errors, "; ")
}

func validateStruct(cfg any) error {
	var validationErrors []string
	v := reflect.ValueOf(cfg).Elem()
	t := v.Type()

	for i := 0; i < v.NumField(); i++ {
		field := t.Field(i)
		value := v.Field(i)

		// Required
		if IsRequired(field) && isEmptyValue(value) {
			validationErrors = append(validationErrors, fmt.Sprintf("%s is required", field.Name))
		}

		// Skip other validations if value is empty and not required
		if isEmptyValue(value) && !IsRequired(field) {
			continue
		}

		// Min/Max
		if value.Kind() == reflect.Int {
			min, max, _ := GetMinMax(field)
			val := value.Int()
			if min != 0 && val < min {
				validationErrors = append(validationErrors, fmt.Sprintf("%s must be >= %d", field.Name, min))
			}
			if max != 0 && val > max {
				validationErrors = append(validationErrors, fmt.Sprintf("%s must be <= %d", field.Name, max))
			}
		}

		// Regex - only validate non-empty strings
		if regex := GetRegex(field); regex != "" && value.Kind() == reflect.String && value.String() != "" {
			match, _ := regexp.MatchString(regex, value.String())
			if !match {
				validationErrors = append(validationErrors, fmt.Sprintf("%s does not match regex %s", field.Name, regex))
			}
		}

		// Enum - only validate non-empty strings
		if enum := GetEnum(field); len(enum) > 0 && value.Kind() == reflect.String && value.String() != "" {
			valid := false
			for _, v := range enum {
				if v == value.String() {
					valid = true
					break
				}
			}
			if !valid {
				validationErrors = append(validationErrors, fmt.Sprintf("%s must be one of %v", field.Name, enum))
			}
		}

		// Nested struct
		if value.Kind() == reflect.Struct && value.Type() != reflect.TypeOf(time.Duration(0)) {
			if err := validateStruct(value.Addr().Interface()); err != nil {
				if ve, ok := err.(*ConfigValidationError); ok {
					validationErrors = append(validationErrors, ve.Errors...)
				} else {
					validationErrors = append(validationErrors, err.Error())
				}
			}
		}
	}

	if len(validationErrors) > 0 {
		return &ConfigValidationError{Errors: validationErrors}
	}
	return nil
}

func isEmptyValue(v reflect.Value) bool {
	switch v.Kind() {
	case reflect.String:
		return v.String() == ""
	case reflect.Int, reflect.Int8, reflect.Int16, reflect.Int32, reflect.Int64:
		return v.Int() == 0
	case reflect.Float32, reflect.Float64:
		return v.Float() == 0
	case reflect.Bool:
		return false
	case reflect.Slice, reflect.Map:
		return v.Len() == 0
	case reflect.Struct:
		return false
	default:
		return v.IsZero()
	}

}
