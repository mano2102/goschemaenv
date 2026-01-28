package config

import (
	"os"
)

// SeparateEnvVars returns two maps:
// - appVars: environment variables mapped to struct fields
// - systemVars: everything else
func SeparateEnvVars(mappedKeys map[string]struct{}) (appVars map[string]string, systemVars map[string]string) {
	appVars = make(map[string]string)
	systemVars = make(map[string]string)

	for _, kv := range os.Environ() {
		parts := splitEnv(kv)
		key := parts[0]
		val := parts[1]

		if _, ok := mappedKeys[key]; ok {
			appVars[key] = val
		} else {
			systemVars[key] = val
		}
	}

	return
}

// helper to split env string
func splitEnv(kv string) [2]string {
	parts := [2]string{"", ""}
	idx := 0
	for i, c := range kv {
		if c == '=' {
			idx = i
			break
		}
	}
	parts[0] = kv[:idx]
	if idx < len(kv)-1 {
		parts[1] = kv[idx+1:]
	}
	return parts
}
