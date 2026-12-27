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
	"os"
	"path/filepath"
	"strconv"
	"time"
)

// Define Config valus
type Config struct {
	DatabasePath string
	LogLevel     string
	QueryTimeout time.Duration
	Limit        int
}

// ----------------------------------------------------------------
// Load config values from environment
// ----------------------------------------------------------------
func Load() (*Config, error) {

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
	logLevel := os.Getenv("NLDA_LOG_LEVEL")
	if logLevel == "" {
		logLevel = "INFO"
	}

	// Query Timeout
	queryTimeout, err := time.ParseDuration(
		getEnv("NLDA_QUERY_TIMEOUT", "10s"),
	)
	if queryTimeout <= 0 {
		return &Config{}, fmt.Errorf(
			"NLDA_QUERY_TIMEOUT must be greater than zero",
		)
	}

	// Limit
	limit, err := strconv.Atoi(getEnv("NLDA_QUERY_LIMIT", "15"))
	if err != nil {
		return &Config{}, fmt.Errorf(
			"NLDA_QUERY_LIMIT : %w",
			err,
		)
	}

	// return full config object
	return &Config{
		DatabasePath: absolutePath,
		LogLevel:     logLevel,
		QueryTimeout: queryTimeout,
		Limit:        limit,
	}, nil
}

// ----------------------------------------------------------------
// Utility function to handle key not found cases.
// If a key is not found, you can pass a default value as string
// ----------------------------------------------------------------
func getEnv(key, fallback string) string {

	if value, ok := os.LookupEnv(key); ok && value != "" {
		return value
	}

	return fallback
}
