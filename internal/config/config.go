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
	"github.com/joho/godotenv"
	"os"
	"path/filepath"
	"runtime"
	"strconv"
	"time"
)

// Define Config valus
type Config struct {
	DatabasePath string
	LogLevel     string
	QueryTimeout time.Duration
	Limit        int
	MaxRows      int
}

// ----------------------------------------------------------------
// Load config values from environment
// ----------------------------------------------------------------
func Load() (*Config, error) {

	// Load .env file
	loadDotEnv()

	// Database Path
	dbPath := os.Getenv("NLDA_DB_PATH")
	if dbPath == "" {
		dbPath = filepath.Join("data", "northwind.db")
	}

	absolutePath, err := filepath.Abs(dbPath)
	if err != nil {
		return nil, err
	}

	// Logger Level
	logLevel := getEnvValue(
		"NLDA_LOG_LEVEL",
		"INFO",
		parseString,
		func(v string) bool {
			return v == "DEBUG" || v == "ERROR" ||
				v == "INFO" || v == "WARN"
		},
	)

	// Query Timeout
	queryTimeout := getEnvValue(
		"NLDA_QUERY_TIMEOUT",
		10*time.Second,
		parseDuration,
		func(v time.Duration) bool {
			return v > 0
		},
	)

	// MaxRows
	maxRows := getEnvValue(
		"NLDA_QUERY_MAX_ROWS",
		1000,
		parseInt,
		func(v int) bool {
			return v > 0
		},
	)

	// Limit
	defaultLimit := min(15, maxRows)
	limit := getEnvValue(
		"NLDA_QUERY_LIMIT",
		defaultLimit,
		parseInt,
		func(v int) bool {
			return v > 0 && v <= maxRows
		},
	)

	// return full config object
	return &Config{
		DatabasePath: absolutePath,
		LogLevel:     logLevel,
		QueryTimeout: queryTimeout,
		Limit:        limit,
		MaxRows:      maxRows,
	}, nil
}

// ----------------------------------------------------------------
// Utility function to handle key not found cases.
// If a key is not found, you can pass a default value as string
// ----------------------------------------------------------------
func getEnvValue[T any](
	key string,
	fallback T,
	parser func(string) (T, error),
	validator func(T) bool,
) T {

	value, exists := os.LookupEnv(key)

	if !exists || value == "" {
		return fallback
	}

	parsed, err := parser(value)

	if err != nil || !validator(parsed) {
		fmt.Printf(
			"WARNING: Invalid environment variable %s=%q. Using default value: %v\n",
			key,
			value,
			fallback,
		)

		return fallback
	}

	return parsed
}

func parseString(value string) (string, error) {
	return value, nil
}

func parseInt(value string) (int, error) {
	return strconv.Atoi(value)
}

func parseDuration(value string) (time.Duration, error) {
	return time.ParseDuration(value)
}

func loadDotEnv() {
	_, filename, _, ok := runtime.Caller(0)
	if !ok {
		fmt.Println("WARNING: Could not locate config.go")
		return
	}

	projectRoot := filepath.Clean(
		filepath.Join(filepath.Dir(filename), "..", ".."),
	)
	envPath := filepath.Join(projectRoot, ".env")

	if err := godotenv.Load(envPath); err != nil {
		fmt.Printf("WARNING: Could not load .env file: %v\n", err)
	}
}
