// ----------------------------------------------------------------
// Conenction
// Database Connection Manager
//
// Yamil Bracho
// Dic,26, 2026
// ----------------------------------------------------------------

package sqlite

import (
	"context"
	"database/sql"
	"fmt"
	"net/url"
	"os"
	"path/filepath"

	_ "modernc.org/sqlite"
)

// ----------------------------------------------------------------
// Returns connection to the database or error
// ----------------------------------------------------------------
func Open(ctx context.Context, dbPath string) (*sql.DB, error) {

	absolutePath, err := filepath.Abs(dbPath)
	if err != nil {
		return nil, fmt.Errorf("resolve database path: %w", err)
	}

	// check if database file is there
	fileinfo, err := os.Stat(absolutePath)
	if err != nil {
		return nil, fmt.Errorf("database file unavailable: %w", err)
	}

	if !fileinfo.Mode().IsRegular() {
		return nil, fmt.Errorf("database path is not a regular file")
	}

	// Try to open database connection in Read-Only mode
	dbURLPath := filepath.ToSlash(absolutePath)
	if filepath.VolumeName(absolutePath) != "" {
		dbURLPath = "/" + dbURLPath
	}

	dbUrl := url.URL{
		Scheme: "file",
		Path:   dbURLPath,
	}

	// Sets database mode Read-Only
	// safe because we do not want to execute
	// update queries to the database
	query := url.Values{}
	query.Set("mode", "ro")
	dbUrl.RawQuery = query.Encode()

	registerReadOnlyAuthorizer()

	db, err := sql.Open("sqlite", dbUrl.String())
	if err != nil {
		return nil, fmt.Errorf("open SQLite database: %w", err)
	}

	// SQLite connection pool configuration.
	db.SetMaxOpenConns(4) // 4 simultaneous connections
	db.SetMaxIdleConns(4)
	//db.SetMaxIdleConns(45 * time.Minute)

	// Verify the database connection.
	if err := db.PingContext(ctx); err != nil {
		db.Close()
		return nil, fmt.Errorf("ping SQLite database: %w", err)
	}

	return db, nil

}
