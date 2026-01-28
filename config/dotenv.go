package config

import (
	"os"
	"path/filepath"

	"github.com/joho/godotenv"
)

// LoadEnvFiles loads .env.local first, then .env
func LoadEnvFiles() error {
	localPath := filepath.Join(".", ".env.local")
	defaultPath := filepath.Join(".", ".env")

	_ = godotenv.Load(localPath)
	_ = godotenv.Load(defaultPath)

	return nil
}

// GetEnv returns a single env variable
func GetEnv(key string) string {
	return os.Getenv(key)
}

// // GetAllEnv returns all environment variables as map
// func GetAllEnv() map[string]string {
// 	m := make(map[string]string)
// 	for _, e := range os.Environ() {
// 		parts := strings.SplitN(e, "=", 2)
// 		if len(parts) == 2 {
// 			m[parts[0]] = parts[1]
// 		}
// 	}
// 	return m
// }
