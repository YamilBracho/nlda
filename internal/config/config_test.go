package config

import "testing"

func TestLoadInvalidMaxRows(t *testing.T) {
	t.Setenv("NLDA_QUERY_MAX_ROWS", "KAKA")

	cfg, err := Load()
	if err != nil {
		t.Fatalf("Load returned unexpected error: %v", err)
	}

	if cfg.MaxRows != 1000 {
		t.Errorf(
			"Expected MaxRows=1000, got %d",
			cfg.MaxRows,
		)
	}

	t.Logf("MaxRows: %d", cfg.MaxRows)
}

func TestLoadLLMConfiguration(t *testing.T) {
	tests := []struct {
		name         string
		provider     string
		model        string
		apiKey       string
		maxTokens    string
		expectedProv string
		expectedMod  string
		expectedKey  string
		expectedMax  int
	}{
		{
			name:         "anthropic configuration",
			provider:     "anthropic",
			model:        "claude-sonnet-5-6",
			apiKey:       "test-api-key",
			maxTokens:    "1024",
			expectedProv: "anthropic",
			expectedMod:  "claude-sonnet-5-6",
			expectedKey:  "test-api-key",
			expectedMax:  1024,
		},
		{
			name:         "ollama configuration",
			provider:     "ollama",
			model:        "qwen2.5-coder:3b",
			maxTokens:    "2048",
			expectedProv: "ollama",
			expectedMod:  "qwen2.5-coder:3b",
			expectedMax:  2048,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Setenv("NLDA_LLM_PROVIDER", tt.provider)
			t.Setenv("NLDA_LLM_MODEL", tt.model)
			t.Setenv("NLDA_LLM_API_KEY", tt.apiKey)
			t.Setenv("NLDA_LLM_MAX_TOKENS", tt.maxTokens)

			cfg, err := Load()
			if err != nil {
				t.Fatalf("Load returned unexpected error: %v", err)
			}

			if cfg.LLMProvider != tt.expectedProv {
				t.Errorf("Expected provider=%q, got %q",
					tt.expectedProv, cfg.LLMProvider)
			}

			if cfg.LLMModel != tt.expectedMod {
				t.Errorf("Expected model=%q, got %q",
					tt.expectedMod, cfg.LLMModel)
			}

			if cfg.LLMAPIKey != tt.expectedKey {
				t.Errorf("Expected API key=%q, got %q",
					tt.expectedKey, cfg.LLMAPIKey)
			}

			if cfg.LLMMaxTokens != tt.expectedMax {
				t.Errorf("Expected max tokens=%d, got %d",
					tt.expectedMax, cfg.LLMMaxTokens)
			}
		})
	}
}
