package config

import (
	"fmt"
	"reflect"
	"strings"
)

// decodeEnv populates struct fields from env and defaults
// Returns mappedKeys of all fields that were mapped from env
func decodeEnv(cfg any) (map[string]struct{}, error) {
	v := reflect.ValueOf(cfg).Elem()
	t := v.Type()

	mappedKeys := make(map[string]struct{})

	// map fields
	for i := 0; i < v.NumField(); i++ {
		field := t.Field(i)
		value := v.Field(i)
		envKey := GetEnvTag(field)
		if envKey == "" {
			continue
		}
		mappedKeys[envKey] = struct{}{}
		raw := GetEnv(envKey)
		if raw == "" {
			raw = GetDefaultTag(field)
		}

		// slice support
		if IsSlice(field, value) && raw != "" {
			parts := strings.Split(raw, ",")
			slice := reflect.MakeSlice(value.Type(), len(parts), len(parts))
			for i, p := range parts {
				p = strings.TrimSpace(p)
				if err := setFieldValue(slice.Index(i), p); err != nil {
					return nil, fmt.Errorf("invalid slice value for %s: %v", envKey, err)
				}
			}
			value.Set(slice)
			continue
		}

		if err := setFieldValue(value, raw); err != nil {
			return nil, fmt.Errorf("invalid value for %s: %v", envKey, err)
		}
	}

	return mappedKeys, nil
}
