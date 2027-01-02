// -----------------------------------------------------------------
// Factory
// Creates a new instance of llm provider specified in env vars
//
// Yamil Bracho
// Dic,26, 2026
// ----------------------------------------------------------------
package llm

import (
	"fmt"
	"log/slog"

	anthropicadapter "nlda/internal/adapters/outbound/llm/anthropic"
	ollamaadapter "nlda/internal/adapters/outbound/llm/ollama"
	unavailableadapter "nlda/internal/adapters/outbound/llm/unavailable"

	"nlda/internal/application/nl2sql"
	"nlda/internal/config"
)

// ----------------------------------------------------------------
// Constructor
// newLLMProviderFromEnv
// ----------------------------------------------------------------
func NewLLMProvider(
	cfg *config.Config,
	logger *slog.Logger,
) (nl2sql.LLMProvider, error) {

	if cfg == nil {
		return nil, fmt.Errorf("LLM configuration is nil")
	}

	if logger == nil {
		logger = slog.Default()
	}

	switch cfg.LLMProvider {

	// ----------------------------------------------------------------	
	case "anthropic":

		if cfg.LLMAPIKey == "" {
			logger.Warn(
				"Anthropic API key not configured; LLM provider unavailable",
			)

			return unavailableadapter.NewProvider(), nil
		}

		provider, err := anthropicadapter.NewProvider(
			cfg.LLMAPIKey,
			cfg.LLMModel,
			cfg.LLMMaxTokens,
		)
		if err != nil {
			return nil, fmt.Errorf(
				"initialize Anthropic provider: %w",
				err,
			)
		}

		logger.Info(
			"LLM provider initialized",
			"provider", "anthropic",
			"model", cfg.LLMModel,
		)

		return provider, nil

	// ----------------------------------------------------------------	
	case "ollama":

		provider, err := ollamaadapter.NewProvider(
			cfg.LLMModel,
			cfg.LLMMaxTokens,
		)
		if err != nil {
			return nil, fmt.Errorf(
				"initialize Ollama provider: %w",
				err,
			)
		}

		logger.Info(
			"LLM provider initialized",
			"provider", "ollama",
			"model", cfg.LLMModel,
		)

		return provider, nil

	// ----------------------------------------------------------------	
	case "openai":

		return nil, fmt.Errorf(
			"LLM provider %q is not implemented yet",
			cfg.LLMProvider,
		)

	// ----------------------------------------------------------------	
	default:

		return nil, fmt.Errorf(
			"unsupported LLM provider: %s",
			cfg.LLMProvider,
		)
	}
}
