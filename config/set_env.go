package config

import (
	"fmt"
	"reflect"
	"strconv"
	"time"
)

// setFieldValue parses string into the correct type
func setFieldValue(field reflect.Value, raw string) error {
	// handle time.Duration first
	if field.Type() == reflect.TypeOf(time.Duration(0)) {
		if raw == "" {
			field.Set(reflect.ValueOf(time.Duration(0)))
			return nil
		}
		d, err := time.ParseDuration(raw)
		if err != nil {
			return fmt.Errorf("invalid duration: %v", err)
		}
		field.Set(reflect.ValueOf(d))
		return nil
	}

	switch field.Kind() {
	case reflect.String:
		field.SetString(raw)
	case reflect.Int, reflect.Int64:
		if raw == "" {
			field.SetInt(0)
			return nil
		}
		val, err := strconv.ParseInt(raw, 10, 64)
		if err != nil {
			return err
		}
		field.SetInt(val)
	case reflect.Bool:
		if raw == "" {
			field.SetBool(false)
			return nil
		}
		val, err := strconv.ParseBool(raw)
		if err != nil {
			return err
		}
		field.SetBool(val)
	case reflect.Float64:
		if raw == "" {
			field.SetFloat(0)
			return nil
		}
		val, err := strconv.ParseFloat(raw, 64)
		if err != nil {
			return err
		}
		field.SetFloat(val)
	default:
		return fmt.Errorf("unsupported type: %s", field.Kind())
	}
	return nil
}
