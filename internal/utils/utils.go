// ----------------------------------------------------------------
// Utils
// utility functions
//
// Yamil Bracho
// Dic,26, 2026
// ----------------------------------------------------------------

package utils

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"
)

// ----------------------------------------------------------------
// Gets DatabaseName from path found in .env file
// ----------------------------------------------------------------
func GetDbNameFromPath(absolutePath string) (string, error) {

	absolutePath = strings.TrimSpace(absolutePath)
	if absolutePath == "" || len(absolutePath) == 1 {
		return "", fmt.Errorf(
			"could not derive database name from path: %s",
			absolutePath,
		)
	}

	databaseName := strings.TrimSuffix(
		filepath.Base(absolutePath),
		filepath.Ext(absolutePath),
	)

	if databaseName == "" {
		return "", fmt.Errorf(
			"could not derive database name from path: %s",
			absolutePath,
		)
	}

	return databaseName, nil

}

// ----------------------------------------------------------------
// Normalize two strings before apply contains
// ----------------------------------------------------------------
func ContainsFold(s, substr string) bool {
	if substr == "" {
		return false
	}

	return strings.Contains(
		strings.ToLower(s),
		strings.ToLower(substr),
	)
}

// ----------------------------------------------------------------
// Add a line of text to a file
// ----------------------------------------------------------------
func AppendLine(path, line string) error {
	f, err := os.OpenFile(path, os.O_CREATE|os.O_WRONLY|os.O_APPEND, 0o600)
	if err != nil {
		return fmt.Errorf("open %s: %w", path, err)
	}

	var closeErr error
	defer func() {
		if cerr := f.Close(); cerr != nil && closeErr == nil {
			closeErr = fmt.Errorf("close %s: %w", path, cerr)
		}
	}()

	if _, err := fmt.Fprintln(f, line+"\n--------------------------\n"); err != nil {
		return fmt.Errorf("write %s: %w", path, err)
	}

	return errors.Join(nil, closeErr)
}
