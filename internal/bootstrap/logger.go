// ----------------------------------------------------------------
// Logger
// Custom logger based in slog
//
// Yamil Bracho
// Dic,26, 2026
// ----------------------------------------------------------------

package bootstrap

import (
	"log/slog"
	"os"
	"strings"
)

// Log Level map
var logLevels = map[string]slog.Level{
	"DEBUG": slog.LevelDebug,
	"INFO":  slog.LevelInfo,
	"WARN":  slog.LevelWarn,
	"ERROR": slog.LevelError,
}

// ----------------------------------------------------------------
// Creates new Logger according required level
// ----------------------------------------------------------------
func NewLogger(level string) *slog.Logger {

	// search passed level into the map
	// To avoid if rows...
	logLevel, ok := logLevels[strings.TrimSpace(strings.ToUpper(level))]
	if !ok {
		logLevel = slog.LevelInfo
	}

	// Creates a Text Logger
	handler := slog.NewTextHandler(
		os.Stderr,
		&slog.HandlerOptions{
			Level: logLevel,
		},
	)

	return slog.New(handler)

}
