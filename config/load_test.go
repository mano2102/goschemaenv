package config

import (
	"os"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

type TestConfig struct {
	Port       int               `env:"PORT" default:"8080" min:"1024" max:"65535"`
	DBURL      string            `env:"DB_URL" required:"true"`
	Debug      bool              `env:"DEBUG" default:"false"`
	Timeout    time.Duration     `env:"TIMEOUT" default:"5s"`
	Threshold  float64           `env:"THRESHOLD" default:"0.5"`
	Features   []string          `env:"FEATURES" default:"a,b,c"`
	Mode       string            `env:"MODE" enum:"dev,prod,test"`
	Email      string            `env:"EMAIL" regex:"^[\\w._%+-]+@[\\w.-]+\\.\\w+$"`
	DynamicEnv map[string]string `dynamic:"true"`
}

// setupTestEnv sets environment variables for testing
func setupTestEnv(t *testing.T, env map[string]string) {
	for k, v := range env {
		require.NoError(t, os.Setenv(k, v))
	}
}

// cleanupTestEnv removes environment variables set during testing
func cleanupTestEnv(t *testing.T, env map[string]string) {
	for k := range env {
		require.NoError(t, os.Unsetenv(k))
	}
}

// TestMustLoad_WithDefaultsAndRequired tests that MustLoad applies default values and loads required fields
func TestMustLoad_WithDefaultsAndRequired(t *testing.T) {
	env := map[string]string{
		"DB_URL": "postgres://localhost:5432/app",
	}
	setupTestEnv(t, env)
	defer cleanupTestEnv(t, env)

	cfg := MustLoad[TestConfig]()

	assert.Equal(t, 8080, cfg.Port, "Port should use default value")
	assert.Equal(t, false, cfg.Debug, "Debug should use default value")
	assert.Equal(t, 5*time.Second, cfg.Timeout, "Timeout should use default value")
	assert.Equal(t, 0.5, cfg.Threshold, "Threshold should use default value")
	assert.Equal(t, []string{"a", "b", "c"}, cfg.Features, "Features should use default value")
	assert.Equal(t, "postgres://localhost:5432/app", cfg.DBURL, "DBURL should match set env var")
}

// TestMustLoad_WithOverrides tests that environment variables override default values
func TestMustLoad_WithOverrides(t *testing.T) {
	env := map[string]string{
		"PORT":      "9000",
		"DB_URL":    "postgres://localhost:5432/test",
		"DEBUG":     "true",
		"TIMEOUT":   "10s",
		"THRESHOLD": "0.95",
		"FEATURES":  "auth,cache,notifications",
		"MODE":      "prod",
		"EMAIL":     "test.user@example.com",
		"EXTRA_VAR": "dynamic_value",
	}
	setupTestEnv(t, env)
	defer cleanupTestEnv(t, env)

	cfg := MustLoad[TestConfig]()

	assert.Equal(t, 9000, cfg.Port, "Port should be overridden from env")
	assert.Equal(t, true, cfg.Debug, "Debug should be overridden from env")
	assert.Equal(t, 10*time.Second, cfg.Timeout, "Timeout should be overridden from env")
	assert.Equal(t, 0.95, cfg.Threshold, "Threshold should be overridden from env")
	assert.Equal(t, []string{"auth", "cache", "notifications"}, cfg.Features, "Features should be overridden from env")
	assert.Equal(t, "prod", cfg.Mode, "Mode should be overridden from env")
	assert.Equal(t, "test.user@example.com", cfg.Email, "Email should be overridden from env")
	assert.Contains(t, cfg.DynamicEnv, "EXTRA_VAR", "DynamicEnv should contain EXTRA_VAR")
	assert.Equal(t, "dynamic_value", cfg.DynamicEnv["EXTRA_VAR"], "EXTRA_VAR should have correct value")
}

// TestMustLoad_RequiredMissing_Panics tests that MustLoad panics when required field is missing
func TestMustLoad_RequiredMissing_Panics(t *testing.T) {
	// Ensure DB_URL is not set
	unsetVars := map[string]string{"DB_URL": ""}
	cleanupTestEnv(t, unsetVars)

	// Use a defer with recover to catch the panic
	defer func() {
		if r := recover(); r == nil {
			t.Error("Expected MustLoad to panic when required field DB_URL is missing")
		}
	}()

	_ = MustLoad[TestConfig]()
}

// TestLoad_EnumValidationFailure tests that invalid enum values are rejected
func TestLoad_EnumValidationFailure(t *testing.T) {
	env := map[string]string{
		"DB_URL": "postgres://localhost",
		"MODE":   "invalid_mode",
	}
	setupTestEnv(t, env)
	defer cleanupTestEnv(t, env)

	var cfg TestConfig
	err := Load(&cfg)

	assert.Error(t, err, "Load should return error for invalid enum value")
	assert.Contains(t, err.Error(), "must be one of", "Error message should indicate enum validation failure")
}

// TestLoad_RegexValidationFailure tests that email values not matching regex are rejected
func TestLoad_RegexValidationFailure(t *testing.T) {
	env := map[string]string{
		"DB_URL": "postgres://localhost",
		"EMAIL":  "invalid_email",
	}
	setupTestEnv(t, env)
	defer cleanupTestEnv(t, env)

	var cfg TestConfig
	err := Load(&cfg)

	assert.Error(t, err, "Load should return error for invalid email format")
	assert.Contains(t, err.Error(), "does not match regex", "Error message should indicate regex validation failure")
}

// TestLoad_MinMaxValidationFailure tests that numeric values outside min/max range are rejected
func TestLoad_MinMaxValidationFailure(t *testing.T) {
	env := map[string]string{
		"DB_URL": "postgres://localhost",
		"PORT":   "1000", // below min 1024
	}
	setupTestEnv(t, env)
	defer cleanupTestEnv(t, env)

	var cfg TestConfig
	err := Load(&cfg)

	assert.Error(t, err, "Load should return error for port below minimum")
	assert.Contains(t, err.Error(), "must be >=", "Error message should indicate min validation failure")
}

// TestLoad_MaxValidationFailure tests that values exceeding max are rejected
func TestLoad_MaxValidationFailure(t *testing.T) {
	env := map[string]string{
		"DB_URL": "postgres://localhost",
		"PORT":   "70000", // above max 65535
	}
	setupTestEnv(t, env)
	defer cleanupTestEnv(t, env)

	var cfg TestConfig
	err := Load(&cfg)

	assert.Error(t, err, "Load should return error for port above maximum")
	assert.Contains(t, err.Error(), "must be <=", "Error message should indicate max validation failure")
}

// TestMustLoad_DynamicEnvCollection tests that unmapped environment variables are collected in DynamicEnv
func TestMustLoad_DynamicEnvCollection(t *testing.T) {
	env := map[string]string{
		"DB_URL": "postgres://localhost",
		"EXTRA1": "val1",
		"EXTRA2": "val2",
	}
	setupTestEnv(t, env)
	defer cleanupTestEnv(t, env)

	cfg := MustLoad[TestConfig]()

	assert.Contains(t, cfg.DynamicEnv, "EXTRA1", "DynamicEnv should contain EXTRA1")
	assert.Contains(t, cfg.DynamicEnv, "EXTRA2", "DynamicEnv should contain EXTRA2")
	assert.Equal(t, "val1", cfg.DynamicEnv["EXTRA1"], "EXTRA1 should have correct value")
	assert.Equal(t, "val2", cfg.DynamicEnv["EXTRA2"], "EXTRA2 should have correct value")
}

// TestLoad_ValidEnumValue tests that valid enum values are accepted
func TestLoad_ValidEnumValue(t *testing.T) {
	validModes := []string{"dev", "prod", "test"}

	for _, mode := range validModes {
		t.Run(mode, func(t *testing.T) {
			env := map[string]string{
				"DB_URL": "postgres://localhost",
				"MODE":   mode,
			}
			setupTestEnv(t, env)
			defer cleanupTestEnv(t, env)

			var cfg TestConfig
			err := Load(&cfg)

			assert.NoError(t, err, "Load should succeed for valid mode: %s", mode)
			assert.Equal(t, mode, cfg.Mode, "Mode should match input value")
		})
	}
}

// TestLoad_ValidEmailFormat tests that valid email formats are accepted
func TestLoad_ValidEmailFormat(t *testing.T) {
	validEmails := []string{
		"user@example.com",
		"test.user@example.com",
		"test_user@example.co.uk",
		"user123@test.org",
	}

	for _, email := range validEmails {
		t.Run(email, func(t *testing.T) {
			env := map[string]string{
				"DB_URL": "postgres://localhost",
				"EMAIL":  email,
			}
			setupTestEnv(t, env)
			defer cleanupTestEnv(t, env)

			var cfg TestConfig
			err := Load(&cfg)

			assert.NoError(t, err, "Load should succeed for valid email: %s", email)
			assert.Equal(t, email, cfg.Email, "Email should match input value")
		})
	}
}

// TestLoad_TimeoutParsing tests that various duration formats are correctly parsed
func TestLoad_TimeoutParsing(t *testing.T) {
	testCases := map[string]time.Duration{
		"10s":   10 * time.Second,
		"1m":    1 * time.Minute,
		"500ms": 500 * time.Millisecond,
	}

	for timeoutStr, expectedDuration := range testCases {
		t.Run(timeoutStr, func(t *testing.T) {
			env := map[string]string{
				"DB_URL":  "postgres://localhost",
				"TIMEOUT": timeoutStr,
			}
			setupTestEnv(t, env)
			defer cleanupTestEnv(t, env)

			var cfg TestConfig
			err := Load(&cfg)

			assert.NoError(t, err, "Load should succeed for timeout: %s", timeoutStr)
			assert.Equal(t, expectedDuration, cfg.Timeout, "Timeout should be correctly parsed")
		})
	}
}

// TestLoad_FloatParsing tests that float values are correctly parsed and validated
func TestLoad_FloatParsing(t *testing.T) {
	testCases := map[string]float64{
		"0.5":  0.5,
		"0.95": 0.95,
		"0.1":  0.1,
		"0.99": 0.99,
	}

	for thresholdStr, expectedValue := range testCases {
		t.Run(thresholdStr, func(t *testing.T) {
			env := map[string]string{
				"DB_URL":    "postgres://localhost",
				"THRESHOLD": thresholdStr,
			}
			setupTestEnv(t, env)
			defer cleanupTestEnv(t, env)

			var cfg TestConfig
			err := Load(&cfg)

			assert.NoError(t, err, "Load should succeed for threshold: %s", thresholdStr)
			assert.Equal(t, expectedValue, cfg.Threshold, "Threshold should be correctly parsed")
		})
	}
}

// TestLoad_BoolParsing tests that boolean values are correctly parsed
func TestLoad_BoolParsing(t *testing.T) {
	trueCases := []string{"true", "True", "TRUE", "1"}
	falseCases := []string{"false", "False", "FALSE", "0"}

	for _, trueVal := range trueCases {
		t.Run("true_"+trueVal, func(t *testing.T) {
			env := map[string]string{
				"DB_URL": "postgres://localhost",
				"DEBUG":  trueVal,
			}
			setupTestEnv(t, env)
			defer cleanupTestEnv(t, env)

			var cfg TestConfig
			err := Load(&cfg)

			assert.NoError(t, err, "Load should succeed for debug: %s", trueVal)
			assert.True(t, cfg.Debug, "Debug should be true for value: %s", trueVal)
		})
	}

	for _, falseVal := range falseCases {
		t.Run("false_"+falseVal, func(t *testing.T) {
			env := map[string]string{
				"DB_URL": "postgres://localhost",
				"DEBUG":  falseVal,
			}
			setupTestEnv(t, env)
			defer cleanupTestEnv(t, env)

			var cfg TestConfig
			err := Load(&cfg)

			assert.NoError(t, err, "Load should succeed for debug: %s", falseVal)
			assert.False(t, cfg.Debug, "Debug should be false for value: %s", falseVal)
		})
	}
}

// TestLoad_SliceParsing tests that comma-separated list values are correctly parsed
func TestLoad_SliceParsing(t *testing.T) {
	env := map[string]string{
		"DB_URL":   "postgres://localhost",
		"FEATURES": "auth,logging,caching,monitoring",
	}
	setupTestEnv(t, env)
	defer cleanupTestEnv(t, env)

	var cfg TestConfig
	err := Load(&cfg)

	assert.NoError(t, err, "Load should succeed for features list")
	assert.Equal(t, []string{"auth", "logging", "caching", "monitoring"}, cfg.Features, "Features should be correctly parsed")
}
