// ----------------------------------------------------------------
// Config handling
// Loads env values
//
// Yamil Bracho
// Dic,26, 2026
// ----------------------------------------------------------------

package config

import (
	"fmt"
	"nlda/internal/utils"
	"os"
	"path/filepath"
	"runtime"
	"strconv"
	"strings"
	"time"

	"github.com/joho/godotenv"
)

// Config defines the application configuration.
type Config struct {
	DatabasePath string
	DatabaseName string
	LogLevel     string
	Warnings     []string
	QueryTimeout time.Duration
	Limit        int
	MaxRows      int

	// LLM
	LLMProvider  string
	LLMAPIKey    string
	LLMModel     string
	LLMMaxTokens int
}

// ----------------------------------------------------------------
// Load reads and validates configuration values.
// ----------------------------------------------------------------
func Load() (*Config, error) {

	warnings := []string{}

	// Load .env file.
	if warning := loadDotEnv(); warning != "" {
		warnings = append(warnings, warning)
	}

	// Logger Level.
	logLevel, warning := getEnvValue(
		"NLDA_LOG_LEVEL",
		"INFO",
		parseString,
		func(v string) bool {
			return v == "DEBUG" ||
				v == "ERROR" ||
				v == "INFO" ||
				v == "WARN"
		},
	)
	if warning != "" {
		warnings = append(warnings, warning)
	}

	// Database Path.
	dbPath := os.Getenv("NLDA_DB_PATH")
	if dbPath == "" {
		dbPath = filepath.Join("data", "northwind.db")
	}

	absolutePath, err := filepath.Abs(dbPath)
	if err != nil {
		return nil, err
	}

	databaseName, err := utils.GetDbNameFromPath(absolutePath)
	if err != nil {
		return nil, err
	}

	// Query Timeout.
	queryTimeout, warning := getEnvValue(
		"NLDA_QUERY_TIMEOUT",
		10*time.Second,
		parseDuration,
		func(v time.Duration) bool {
			return v > 0
		},
	)
	if warning != "" {
		warnings = append(warnings, warning)
	}

	// Max Rows.
	maxRows, warning := getEnvValue(
		"NLDA_QUERY_MAX_ROWS",
		1000,
		parseInt,
		func(v int) bool {
			return v > 0
		},
	)
	if warning != "" {
		warnings = append(warnings, warning)
	}

	// Limit.
	defaultLimit := min(15, maxRows)

	limit, warning := getEnvValue(
		"NLDA_QUERY_LIMIT",
		defaultLimit,
		parseInt,
		func(v int) bool {
			return v > 0 && v <= maxRows
		},
	)
	if warning != "" {
		warnings = append(warnings, warning)
	}

	// LLM Settings.
	llmProvider := strings.TrimSpace(os.Getenv("NLDA_LLM_PROVIDER"))
	llmAPIKey := strings.TrimSpace(os.Getenv("NLDA_LLM_API_KEY"))
	llmModel := strings.TrimSpace(os.Getenv("NLDA_LLM_MODEL"))

	// LLM Max Tokens.
	llmMaxTokens, warning := getEnvValue(
		"NLDA_LLM_MAX_TOKENS",
		1024,
		parseInt,
		func(v int) bool {
			return v > 0
		},
	)
	if warning != "" {
		warnings = append(warnings, warning)
	}

	return &Config{
		DatabasePath: absolutePath,
		DatabaseName: databaseName,
		LogLevel:     logLevel,
		Warnings:     warnings,
		QueryTimeout: queryTimeout,
		Limit:        limit,
		MaxRows:      maxRows,
		LLMProvider:  llmProvider,
		LLMAPIKey:    llmAPIKey,
		LLMModel:     llmModel,
		LLMMaxTokens: llmMaxTokens,
	}, nil
}

// ----------------------------------------------------------------
// getEnvValue reads, parses and validates an environment variable.
// It returns the fallback value and a warning when validation fails.
// ----------------------------------------------------------------
func getEnvValue[T any](
	key string,
	fallback T,
	parser func(string) (T, error),
	validator func(T) bool,
) (T, string) {

	value, exists := os.LookupEnv(key)

	if !exists || value == "" {
		return fallback, ""
	}

	parsed, err := parser(value)

	if err != nil || !validator(parsed) {
		warning := fmt.Sprintf(
			"Invalid environment variable %s=%q. Using default value: %v",
			key,
			value,
			fallback,
		)

		return fallback, warning
	}

	return parsed, ""
}

// ----------------------------------------------------------------
// parseString parses a string value.
// ----------------------------------------------------------------
func parseString(value string) (string, error) {
	return value, nil
}

// ----------------------------------------------------------------
// parseInt parses an integer value.
// ----------------------------------------------------------------
func parseInt(value string) (int, error) {
	return strconv.Atoi(value)
}

// ----------------------------------------------------------------
// parseDuration parses a duration value.
// ----------------------------------------------------------------
func parseDuration(value string) (time.Duration, error) {
	return time.ParseDuration(value)
}

// ----------------------------------------------------------------
// loadDotEnv loads the .env file from the project root.
// It returns a warning instead of writing directly to stdout.
// ----------------------------------------------------------------
func loadDotEnv() string {

	_, filename, _, ok := runtime.Caller(0)
	if !ok {
		return "Could not locate config.go"
	}

	projectRoot := filepath.Clean(
		filepath.Join(filepath.Dir(filename), "..", ".."),
	)

	envPath := filepath.Join(projectRoot, ".env")

	if err := godotenv.Load(envPath); err != nil {
		return fmt.Sprintf(
			"Could not load .env file: %v",
			err,
		)
	}

	return ""
}
