package ollama

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"net/http/httptest"
	"nlda/internal/application/nl2sql"
	"strings"
	"testing"
)

const (
	testModel     = "qwen2.5-coder:3b"
	testMaxTokens = 512
	validResponse = `{
		"message": {
			"content": "SQL:\nSELECT * FROM Customers\n\nExplanation:\nReturns all customers."
		},
		"done": true
	}`
)

func TestNewProvider(t *testing.T) {
	tests := []struct {
		name      string
		model     string
		maxTokens int
		wantErr   error
	}{
		{
			name:      "valid configuration",
			model:     testModel,
			maxTokens: testMaxTokens,
		},
		{
			name:      "missing model",
			model:     "",
			maxTokens: testMaxTokens,
			wantErr:   ErrMissingModel,
		},
		{
			name:      "invalid max tokens",
			model:     testModel,
			maxTokens: 0,
			wantErr:   ErrInvalidTokens,
		},
		{
			name:      "negative max tokens",
			model:     testModel,
			maxTokens: -1,
			wantErr:   ErrInvalidTokens,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			provider, err := NewProvider(tt.model, tt.maxTokens)

			if tt.wantErr != nil {
				if !errors.Is(err, tt.wantErr) {
					t.Fatalf("expected error %v, got %v", tt.wantErr, err)
				}
				return
			}

			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}

			if provider == nil {
				t.Fatal("expected provider, got nil")
			}
		})
	}
}

func TestGenerateSQL_EmptyPrompt(t *testing.T) {
	provider := newProvider(
		&http.Client{},
		"http://localhost:11434",
		testModel,
		testMaxTokens,
	)

	_, err := provider.GenerateSQL(
		context.Background(),
		nl2sql.GenerateSQLRequest{Prompt: ""},
	)

	if !errors.Is(err, ErrEmptyPrompt) {
		t.Fatalf("expected ErrEmptyPrompt, got %v", err)
	}
}

func TestGenerateSQL_ValidRequest(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost {
			t.Errorf("expected POST, got %s", r.Method)
		}

		if r.URL.Path != "/api/chat" {
			t.Errorf("expected /api/chat, got %s", r.URL.Path)
		}

		if contentType := r.Header.Get("Content-Type"); contentType != "application/json" {
			t.Errorf("expected application/json, got %s", contentType)
		}

		var payload map[string]any

		if err := json.NewDecoder(r.Body).Decode(&payload); err != nil {
			t.Fatalf("failed to decode request: %v", err)
		}

		if payload["model"] != testModel {
			t.Errorf("expected model %s, got %v", testModel, payload["model"])
		}

		if payload["stream"] != false {
			t.Errorf("expected stream=false, got %v", payload["stream"])
		}

		messages, ok := payload["messages"].([]any)
		if !ok || len(messages) != 1 {
			t.Fatalf("expected one message, got %v", payload["messages"])
		}

		message, ok := messages[0].(map[string]any)
		if !ok {
			t.Fatalf("unexpected message format: %v", messages[0])
		}

		if message["role"] != "user" {
			t.Errorf("expected user role, got %v", message["role"])
		}

		if message["content"] != "List all customers" {
			t.Errorf("unexpected prompt: %v", message["content"])
		}

		options, ok := payload["options"].(map[string]any)
		if !ok {
			t.Fatalf("expected options object, got %v", payload["options"])
		}

		if options["temperature"] != float64(0) {
			t.Errorf("expected temperature=0, got %v", options["temperature"])
		}

		if options["num_predict"] != float64(testMaxTokens) {
			t.Errorf("expected num_predict=%d, got %v", testMaxTokens, options["num_predict"])
		}

		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(validResponse))
	}))
	defer server.Close()

	provider := newProvider(
		server.Client(),
		server.URL,
		testModel,
		testMaxTokens,
	)

	result, err := provider.GenerateSQL(
		context.Background(),
		nl2sql.GenerateSQLRequest{Prompt: "List all customers"},
	)

	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	expectedSQL := "SELECT * FROM Customers"
	if result.SQL != expectedSQL {
		t.Errorf("expected SQL %q, got %q", expectedSQL, result.SQL)
	}

	expectedExplanation := "Returns all customers."
	if result.Explanation != expectedExplanation {
		t.Errorf("expected explanation %q, got %q", expectedExplanation, result.Explanation)
	}
}

func TestGenerateSQL_EmptyResponse(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{
			"message": {
				"content": ""
			},
			"done": true
		}`))
	}))
	defer server.Close()

	provider := newProvider(server.Client(), server.URL, testModel, testMaxTokens)

	_, err := provider.GenerateSQL(
		context.Background(),
		nl2sql.GenerateSQLRequest{Prompt: "List all customers"},
	)

	if !errors.Is(err, ErrEmptyResponse) {
		t.Fatalf("expected ErrEmptyResponse, got %v", err)
	}
}

func TestGenerateSQL_EmptySQLIsAllowed(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_, _ = w.Write([]byte(`{
			"message": {
				"content": "SQL:\n\nExplanation:\nThe schema does not contain the required information."
				
			},
			"done": true
		}`))
	}))
	defer server.Close()

	provider := newProvider(server.Client(), server.URL, testModel, testMaxTokens)

	result, err := provider.GenerateSQL(
		context.Background(),
		nl2sql.GenerateSQLRequest{Prompt: "Find information not present in the database"},
	)

	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if result.SQL != "" {
		t.Errorf("expected empty SQL, got %q", result.SQL)
	}

	if result.Explanation == "" {
		t.Error("expected a non-empty explanation")
	}
}

func TestGenerateSQL_InvalidFormat(t *testing.T) {
	tests := []struct {
		name    string
		content string
	}{
		{
			name:    "missing SQL header",
			content: "Explanation:\nReturns all customers.",
		},
		{
			name:    "missing explanation header",
			content: "SQL:\nSELECT * FROM Customers",
		},
		{
			name:    "empty explanation",
			content: "SQL:\nSELECT * FROM Customers\n\nExplanation:\n",
		},
		{
			name:    "incorrect header order",
			content: "Explanation:\nReturns all customers.\n\nSQL:\nSELECT * FROM Customers",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				response, _ := json.Marshal(map[string]any{
					"message": map[string]string{
						"content": tt.content,
					},
					"done": true,
				})

				_, _ = w.Write(response)
			}))
			defer server.Close()

			provider := newProvider(server.Client(), server.URL, testModel, testMaxTokens)

			_, err := provider.GenerateSQL(
				context.Background(),
				nl2sql.GenerateSQLRequest{Prompt: "List customers"},
			)

			if !errors.Is(err, ErrInvalidFormat) {
				t.Errorf("expected ErrInvalidFormat, got %v", err)
			}
		})
	}
}

func TestGenerateSQL_HTTPError(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		http.Error(w, "model not found", http.StatusNotFound)
	}))
	defer server.Close()

	provider := newProvider(server.Client(), server.URL, testModel, testMaxTokens)

	_, err := provider.GenerateSQL(
		context.Background(),
		nl2sql.GenerateSQLRequest{Prompt: "List customers"},
	)

	if err == nil {
		t.Fatal("expected HTTP error, got nil")
	}
}

func TestGenerateSQL_InvalidJSON(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_, _ = w.Write([]byte(`{invalid json`))
	}))
	defer server.Close()

	provider := newProvider(server.Client(), server.URL, testModel, testMaxTokens)

	_, err := provider.GenerateSQL(
		context.Background(),
		nl2sql.GenerateSQLRequest{Prompt: "List customers"},
	)

	if err == nil {
		t.Fatal("expected JSON decoding error, got nil")
	}
}

type roundTripperFunc func(*http.Request) (*http.Response, error)

func (f roundTripperFunc) RoundTrip(r *http.Request) (*http.Response, error) {
	return f(r)
}

func TestGenerateSQL_TransportError(t *testing.T) {
	client := &http.Client{
		Transport: roundTripperFunc(func(r *http.Request) (*http.Response, error) {
			return nil, fmt.Errorf("connection failed")
		}),
	}

	provider := newProvider(client, "http://ollama.test", testModel, testMaxTokens)

	_, err := provider.GenerateSQL(
		context.Background(),
		nl2sql.GenerateSQLRequest{Prompt: "List customers"},
	)

	if err == nil {
		t.Fatal("expected transport error, got nil")
	}

	if !strings.Contains(err.Error(), "connection failed") {
		t.Errorf("expected transport error message, got %v", err)
	}
}

func TestGenerateSQL_CanceledContext(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		t.Error("request should not reach the server with a canceled context")
	}))
	defer server.Close()

	provider := newProvider(server.Client(), server.URL, testModel, testMaxTokens)

	ctx, cancel := context.WithCancel(context.Background())
	cancel()

	_, err := provider.GenerateSQL(
		ctx,
		nl2sql.GenerateSQLRequest{Prompt: "List customers"},
	)

	if err == nil {
		t.Fatal("expected context cancellation error, got nil")
	}

	if !errors.Is(err, context.Canceled) {
		t.Errorf("expected context.Canceled, got %v", err)
	}
}
