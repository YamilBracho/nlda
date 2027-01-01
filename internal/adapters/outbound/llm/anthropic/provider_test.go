package anthropic

import (
	"context"
	"encoding/json"
	"errors"
	"testing"

	sdk "github.com/anthropics/anthropic-sdk-go/v2"
	"github.com/anthropics/anthropic-sdk-go/v2/option"

	"nlda/internal/application/nl2sql"
)

// ----------------------------------------------------------------
// Mock Anthropic client
// ----------------------------------------------------------------

type mockMessageClient struct {
	response *sdk.Message
	err      error
	params   sdk.MessageNewParams
	calls    int
}

func (m *mockMessageClient) New(
	ctx context.Context,
	params sdk.MessageNewParams,
	opts ...option.RequestOption,
) (*sdk.Message, error) {
	m.calls++
	m.params = params

	return m.response, m.err
}

// ----------------------------------------------------------------
// Helpers
// ----------------------------------------------------------------

func createMessageResponse(t *testing.T, raw string) *sdk.Message {
	t.Helper()

	var response sdk.Message

	err := json.Unmarshal([]byte(raw), &response)
	if err != nil {
		t.Fatalf("failed to create message response: %v", err)
	}

	return &response
}

func createTestProvider(
	response *sdk.Message,
	err error,
) (*AnthropicProvider, *mockMessageClient) {

	client := &mockMessageClient{
		response: response,
		err:      err,
	}

	provider := newProvider(
		client,
		"test-model",
		1024,
	)

	return provider, client
}

// ----------------------------------------------------------------
// Constructor tests
// ----------------------------------------------------------------

func TestNewProvider(t *testing.T) {
	tests := []struct {
		name      string
		apiKey    string
		model     string
		maxTokens int
		wantErr   error
	}{
		{
			name:      "valid configuration",
			apiKey:    "test-api-key",
			model:     "test-model",
			maxTokens: 1024,
		},
		{
			name:      "missing API key",
			model:     "test-model",
			maxTokens: 1024,
			wantErr:   ErrMissingAPIKey,
		},
		{
			name:      "missing model",
			apiKey:    "test-api-key",
			maxTokens: 1024,
			wantErr:   ErrMissingModel,
		},
		{
			name:      "invalid max tokens",
			apiKey:    "test-api-key",
			model:     "test-model",
			maxTokens: 0,
			wantErr:   ErrInvalidTokens,
		},
		{
			name:      "negative max tokens",
			apiKey:    "test-api-key",
			model:     "test-model",
			maxTokens: -1,
			wantErr:   ErrInvalidTokens,
		},
		{
			name:      "whitespace API key",
			apiKey:    "   ",
			model:     "test-model",
			maxTokens: 1024,
			wantErr:   ErrMissingAPIKey,
		},
		{
			name:      "whitespace model",
			apiKey:    "test-api-key",
			model:     "   ",
			maxTokens: 1024,
			wantErr:   ErrMissingModel,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			provider, err := NewProvider(
				tt.apiKey,
				tt.model,
				tt.maxTokens,
			)

			if !errors.Is(err, tt.wantErr) {
				t.Fatalf(
					"expected error %v, got %v",
					tt.wantErr,
					err,
				)
			}

			if tt.wantErr != nil {
				if provider != nil {
					t.Fatal("expected nil provider")
				}
				return
			}

			if provider == nil {
				t.Fatal("expected provider, got nil")
			}

			if provider.model != tt.model {
				t.Errorf(
					"expected model %q, got %q",
					tt.model,
					provider.model,
				)
			}

			if provider.maxTokens != tt.maxTokens {
				t.Errorf(
					"expected maxTokens %d, got %d",
					tt.maxTokens,
					provider.maxTokens,
				)
			}
		})
	}
}

// ----------------------------------------------------------------
// GenerateSQL tests
// ----------------------------------------------------------------

func TestGenerateSQL_ValidResponse(t *testing.T) {
	response := createMessageResponse(t, `{
		"content": [
			{
				"type": "text",
				"text": "SQL:\nSELECT CustomerID, CompanyName FROM Customers;\n\nExplanation:\nRetrieves customer identifiers and company names."
			}
		],
		"stop_reason": "end_turn"
	}`)

	provider, client := createTestProvider(response, nil)

	result, err := provider.GenerateSQL(
		context.Background(),
		nl2sql.GenerateSQLRequest{
			Prompt: "Get all customers",
		},
	)

	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	expectedSQL := "SELECT CustomerID, CompanyName FROM Customers;"
	expectedExplanation := "Retrieves customer identifiers and company names."

	if result.SQL != expectedSQL {
		t.Errorf(
			"expected SQL %q, got %q",
			expectedSQL,
			result.SQL,
		)
	}

	if result.Explanation != expectedExplanation {
		t.Errorf(
			"expected explanation %q, got %q",
			expectedExplanation,
			result.Explanation,
		)
	}

	if client.calls != 1 {
		t.Errorf("expected 1 API call, got %d", client.calls)
	}

	if client.params.Model != sdk.Model("test-model") {
		t.Errorf("unexpected model: %s", client.params.Model)
	}

	if client.params.MaxTokens != 1024 {
		t.Errorf(
			"expected MaxTokens 1024, got %d",
			client.params.MaxTokens,
		)
	}
}

func TestGenerateSQL_EmptyPrompt(t *testing.T) {
	provider, client := createTestProvider(nil, nil)

	_, err := provider.GenerateSQL(
		context.Background(),
		nl2sql.GenerateSQLRequest{
			Prompt: "   ",
		},
	)

	if !errors.Is(err, ErrEmptyPrompt) {
		t.Fatalf("expected ErrEmptyPrompt, got %v", err)
	}

	if client.calls != 0 {
		t.Errorf("expected no API calls, got %d", client.calls)
	}
}

func TestGenerateSQL_APIError(t *testing.T) {
	expectedErr := errors.New("simulated API error")

	provider, client := createTestProvider(nil, expectedErr)

	_, err := provider.GenerateSQL(
		context.Background(),
		nl2sql.GenerateSQLRequest{
			Prompt: "Get all customers",
		},
	)

	if !errors.Is(err, expectedErr) {
		t.Fatalf("expected API error, got %v", err)
	}

	if client.calls != 1 {
		t.Errorf("expected 1 API call, got %d", client.calls)
	}
}

func TestGenerateSQL_NilResponse(t *testing.T) {
	provider, _ := createTestProvider(nil, nil)

	_, err := provider.GenerateSQL(
		context.Background(),
		nl2sql.GenerateSQLRequest{
			Prompt: "Get all customers",
		},
	)

	if !errors.Is(err, ErrEmptyResponse) {
		t.Fatalf("expected ErrEmptyResponse, got %v", err)
	}
}

func TestGenerateSQL_EmptyContent(t *testing.T) {
	response := createMessageResponse(t, `{
		"content": [],
		"stop_reason": "end_turn"
	}`)

	provider, _ := createTestProvider(response, nil)

	_, err := provider.GenerateSQL(
		context.Background(),
		nl2sql.GenerateSQLRequest{
			Prompt: "Get all customers",
		},
	)

	if !errors.Is(err, ErrEmptyResponse) {
		t.Fatalf("expected ErrEmptyResponse, got %v", err)
	}
}

func TestGenerateSQL_InvalidFormat(t *testing.T) {
	response := createMessageResponse(t, `{
		"content": [
			{
				"type": "text",
				"text": "Here is your SQL query: SELECT * FROM Customers;"
			}
		],
		"stop_reason": "end_turn"
	}`)

	provider, _ := createTestProvider(response, nil)

	_, err := provider.GenerateSQL(
		context.Background(),
		nl2sql.GenerateSQLRequest{
			Prompt: "Get all customers",
		},
	)

	if !errors.Is(err, ErrInvalidFormat) {
		t.Fatalf("expected ErrInvalidFormat, got %v", err)
	}
}

func TestGenerateSQL_MaxTokensReached(t *testing.T) {
	response := createMessageResponse(t, `{
		"content": [
			{
				"type": "text",
				"text": "SQL:\nSELECT * FROM Customers;"
			}
		],
		"stop_reason": "max_tokens"
	}`)

	provider, _ := createTestProvider(response, nil)

	_, err := provider.GenerateSQL(
		context.Background(),
		nl2sql.GenerateSQLRequest{
			Prompt: "Get all customers",
		},
	)

	if !errors.Is(err, ErrIncomplete) {
		t.Fatalf("expected ErrIncomplete, got %v", err)
	}
}

// ----------------------------------------------------------------
// parseResponse tests
// ----------------------------------------------------------------

func TestParseResponse(t *testing.T) {
	tests := []struct {
		name        string
		input       string
		wantSQL     string
		wantExplain string
		wantErr     error
	}{
		{
			name: "valid response",
			input: `SQL:
SELECT CustomerID FROM Customers;

Explanation:
Retrieves customer identifiers.`,
			wantSQL:     "SELECT CustomerID FROM Customers;",
			wantExplain: "Retrieves customer identifiers.",
		},
		{
			name:    "missing SQL header",
			input:   "Explanation:\nSome explanation.",
			wantErr: ErrInvalidFormat,
		},
		{
			name:    "missing explanation header",
			input:   "SQL:\nSELECT * FROM Customers;",
			wantErr: ErrInvalidFormat,
		},
		{
			name: "empty SQL",
			input: `SQL:

Explanation:
Some explanation.`,
			wantErr: ErrInvalidFormat,
		},
		{
			name: "empty explanation",
			input: `SQL:
SELECT * FROM Customers;

Explanation:`,
			wantErr: ErrInvalidFormat,
		},
		{
			name: "headers in wrong order",
			input: `Explanation:
Some explanation.

SQL:
SELECT * FROM Customers;`,
			wantErr: ErrInvalidFormat,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result, err := parseResponse(tt.input)

			if !errors.Is(err, tt.wantErr) {
				t.Fatalf(
					"expected error %v, got %v",
					tt.wantErr,
					err,
				)
			}

			if tt.wantErr != nil {
				return
			}

			if result.SQL != tt.wantSQL {
				t.Errorf(
					"expected SQL %q, got %q",
					tt.wantSQL,
					result.SQL,
				)
			}

			if result.Explanation != tt.wantExplain {
				t.Errorf(
					"expected explanation %q, got %q",
					tt.wantExplain,
					result.Explanation,
				)
			}
		})
	}
}
