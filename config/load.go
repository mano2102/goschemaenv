// Package config provides type-safe environment variable loading for Go applications.
//
// Features:
//   - Automatic type conversion (int, bool, float64, time.Duration, []string)
//   - Default values and required field validation
//   - Enum and regex validation for strings
//   - Min/max constraints for numeric types
//   - Dynamic environment variable collection
//   - .env file support via godotenv
//
// Basic usage:
//
//	type Config struct {
//	    Port    int    `env:"PORT" default:"8080" min:"1024" max:"65535"`
//	    DBUrl   string `env:"DB_URL" required:"true"`
//	    Debug   bool   `env:"DEBUG" default:"false"`
//	}
//
//	cfg := config.MustLoad[Config]()
//
// Supported struct tags:
//   - env: Environment variable name (required for fields to be loaded)
//   - default: Default value if env var is not set
//   - required: Set to "true" to enforce presence (panics if missing in MustLoad)
//   - enum: Comma-separated allowed values (e.g., "dev,prod,test")
//   - regex: Regular expression pattern for validation
//   - min/max: Minimum and maximum values for numeric fields
//   - dynamic: Set to "true" on a map[string]string field to capture unmapped env vars
//
// For more information, see the README.md file.
package config

import (
	"reflect"
)

// Load loads environment variables into the provided struct
func Load(cfg any) error {
	// Step 1: load .env files
	_ = LoadEnvFiles() // .env.local then .env

	// Step 2: decode struct fields
	mappedKeys, err := decodeEnv(cfg) // returns mapped app keys
	if err != nil {
		return err
	}

	// Step 3: populate DynamicEnv with only unmapped/dynamic envs
	v := reflect.ValueOf(cfg).Elem()
	t := v.Type()
	for i := 0; i < v.NumField(); i++ {
		field := t.Field(i)
		if field.Tag.Get("dynamic") == "true" {
			dynamicField := v.Field(i)
			if dynamicField.IsNil() {
				dynamicField.Set(reflect.MakeMap(dynamicField.Type()))
			}

			// separate envs - get unmapped (systemVars) for dynamic collection
			_, systemVars := SeparateEnvVars(mappedKeys)
			for k, val := range systemVars {
				dynamicField.SetMapIndex(reflect.ValueOf(k), reflect.ValueOf(val))
			}
			break
		}
	}

	// Step 4: validate struct
	if err := validateStruct(cfg); err != nil {
		return err
	}

	return nil
}

// MustLoad panics on error
func MustLoad[T any]() T {
	var cfg T
	if err := Load(&cfg); err != nil {
		panic(err)
	}
	return cfg
}
