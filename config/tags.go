package config

import (
	"reflect"
	"strconv"
	"strings"
)

// Tag helpers
func GetEnvTag(field reflect.StructField) string {
	return field.Tag.Get("env")
}

func GetDefaultTag(field reflect.StructField) string {
	return field.Tag.Get("default")
}

func IsRequired(field reflect.StructField) bool {
	return field.Tag.Get("required") == "true"
}

func GetMinMax(field reflect.StructField) (int64, int64, error) {
	var minVal, maxVal int64
	var err error
	if minTag := field.Tag.Get("min"); minTag != "" {
		minVal, err = strconv.ParseInt(minTag, 10, 64)
		if err != nil {
			return 0, 0, err
		}
	}
	if maxTag := field.Tag.Get("max"); maxTag != "" {
		maxVal, err = strconv.ParseInt(maxTag, 10, 64)
		if err != nil {
			return 0, 0, err
		}
	}
	return minVal, maxVal, nil
}

func GetRegex(field reflect.StructField) string {
	return field.Tag.Get("regex")
}

func GetEnum(field reflect.StructField) []string {
	val := field.Tag.Get("enum")
	if val == "" {
		return nil
	}
	parts := strings.Split(val, ",")
	for i := range parts {
		parts[i] = strings.TrimSpace(parts[i])
	}
	return parts
}

func IsSlice(field reflect.StructField, value reflect.Value) bool {
	return value.Kind() == reflect.Slice
}
