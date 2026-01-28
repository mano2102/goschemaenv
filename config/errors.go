package config

import "strings"

// Optional: reusable error type
type ConfigError struct {
	Errors []string
}

func (e *ConfigError) Error() string {
	return strings.Join(e.Errors, "; ")
}
