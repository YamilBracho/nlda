package llm

import (
	"fmt"
	"io"
	"log/slog"
	"strings"
	"testing"

	"nlda/internal/config"
)

func newTestLogger() *slog.Logger {
	return slog.New(
		slog.NewTextHandler(io.Discard, nil),
	)
}

func TestNewLLMProvider(t *testing.T) {
	tests := []struct {
		name          string
		cfg           *config.Config
		expectedType  string
		expectedError string
	}{
		{
			name: "anthropic with API key",
			cfg: &config.Config{
				LLMProvider:  "anthropic",
				LLMAPIKey:    "test-api-key",
				LLMModel:     "claude-sonnet-5-6",
				LLMMaxTokens: 1024,
			},
			expectedType: "anthropic.AnthropicProvider",
		},
		{
			name: "anthropic without API key",
			cfg: &config.Config{
				LLMProvider:  "anthropic",
				LLMModel:     "claude-sonnet-5-6",
				LLMMaxTokens: 1024,
			},
		},
		{
			name: "ollama without API key",
			cfg: &config.Config{
				LLMProvider:  "ollama",
				LLMModel:     "qwen2.5-coder:3b",
				LLMMaxTokens: 1024,
			},
			expectedType: "ollama.Provider",
		},
		{
			name: "openai not implemented",
			cfg: &config.Config{
				LLMProvider: "openai",
			},
			expectedError: "not implemented yet",
		},
		{
			name: "unsupported provider",
			cfg: &config.Config{
				LLMProvider: "unknown",
			},
			expectedError: "unsupported LLM provider",
		},
		{
			name:          "nil configuration",
			cfg:           nil,
			expectedError: "configuration is nil",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			provider, err := NewLLMProvider(
				tt.cfg,
				newTestLogger(),
			)

			if tt.expectedError != "" {
				if err == nil {
					t.Fatal("Expected an error, got nil")
				}

				if !strings.Contains(err.Error(), tt.expectedError) {
					t.Errorf(
						"Expected error containing %q, got %q",
						tt.expectedError,
						err.Error(),
					)
				}

				if provider != nil {
					t.Errorf(
						"Expected nil provider, got %T",
						provider,
					)
				}

				return
			}

			if err != nil {
				t.Fatalf("Unexpected error: %v", err)
			}

			if provider == nil {
				t.Fatal("Expected a provider, got nil")
			}

			if tt.expectedType != "" {
				actualType := fmt.Sprintf("%T", provider)

				if !strings.HasSuffix(actualType, tt.expectedType) {
					t.Errorf(
						"Expected provider type ending in %q, got %q",
						tt.expectedType,
						actualType,
					)
				}
			}
		})
	}
}

func typeName(value any) string {
	return fmt.Sprintf("%T", value)
}
