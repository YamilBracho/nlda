
package bootstrap

import (
	"context"
	"log/slog"
	"testing"
)

func TestNewLogger(t *testing.T) {
	tests := []struct {
		name          string
		level         string
		expectedLevel slog.Level
	}{
		{
			name:          "debug level",
			level:         "DEBUG",
			expectedLevel: slog.LevelDebug,
		},
		{
			name:          "info level",
			level:         "INFO",
			expectedLevel: slog.LevelInfo,
		},
		{
			name:          "warn level",
			level:         "WARN",
			expectedLevel: slog.LevelWarn,
		},
		{
			name:          "error level",
			level:         "ERROR",
			expectedLevel: slog.LevelError,
		},
		{
			name:          "lowercase level",
			level:         "debug",
			expectedLevel: slog.LevelDebug,
		},
		{
			name:          "level with spaces",
			level:         " DEBUG ",
			expectedLevel: slog.LevelDebug,
		},
		{
			name:          "invalid level",
			level:         "INVALID",
			expectedLevel: slog.LevelInfo,
		},
		{
			name:          "empty level",
			level:         "",
			expectedLevel: slog.LevelInfo,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			logger := NewLogger(tt.level)

			if logger == nil {
				t.Fatal("expected logger, got nil")
			}

			for _, level := range []slog.Level{
				slog.LevelDebug,
				slog.LevelInfo,
				slog.LevelWarn,
				slog.LevelError,
			} {
				expectedEnabled := level >= tt.expectedLevel

				if got := logger.Enabled(
					context.Background(),
					level,
				); got != expectedEnabled {
					t.Errorf(
						"Enabled(%v) = %v, expected %v",
						level,
						got,
						expectedEnabled,
					)
				}
			}
		})
	}
}
