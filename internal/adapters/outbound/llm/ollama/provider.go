// ----------------------------------------------------------------
// provider
// Provider for Ollama
//
// Yamil Bracho
// Dic,30, 2026
// ----------------------------------------------------------------

package ollama

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"regexp"
	"strings"
	"time"

	"nlda/internal/application/nl2sql"
)

const defaultBaseURL = "http://localhost:11434"

var (
	ErrMissingModel  = errors.New("ollama model is required")
	ErrInvalidTokens = errors.New("max tokens must be greater than zero")
	ErrEmptyPrompt   = errors.New("prompt cannot be empty")
	ErrEmptyResponse = errors.New("ollama returned an empty response")
	ErrInvalidFormat = errors.New("ollama response has an invalid format")

	sqlHeader         = regexp.MustCompile(`(?im)^SQL:[ \t]*`)
	explanationHeader = regexp.MustCompile(`(?im)^Explanation:[ \t]*`)
)

// httpClient defines the interface for an HTTP client used to make 
// requests to the Ollama API.
type httpClient interface {
	Do(req *http.Request) (*http.Response, error)
}

// chatRequest represents the payload sent to the Ollama API 
// for generating SQL.
type chatRequest struct {
	Model    string        `json:"model"`
	Messages []chatMessage `json:"messages"`
	Stream   bool          `json:"stream"`
	Options  chatOptions   `json:"options"`
}

// chatMessage represents a single message in the conversation 
// with the Ollama API.
type chatMessage struct {
	Role    string `json:"role"`
	Content string `json:"content"`
}

// chatOptions defines additional options for the 
// Ollama API request.
type chatOptions struct {
	Temperature float64 `json:"temperature"`
	NumPredict  int     `json:"num_predict"`
}

// chatResponse represents the response received 
// from the Ollama API.
type chatResponse struct {
	Message chatMessage `json:"message"`
	Done    bool        `json:"done"`
}

// Provider implements the LLMProvider interface for Ollama.
type Provider struct {
	client    httpClient
	endpoint  string
	model     string
	maxTokens int
}

var _ nl2sql.LLMProvider = (*Provider)(nil)

// ----------------------------------------------------------------
// Constructor
// ----------------------------------------------------------------
func NewProvider(
	model string,
	maxTokens int,
) (*Provider, error) {

	model = strings.TrimSpace(model)

	if model == "" {
		return nil, ErrMissingModel
	}

	if maxTokens <= 0 {
		return nil, ErrInvalidTokens
	}

	return newProvider(
		&http.Client{
			Timeout: 120 * time.Second,
		},
		defaultBaseURL,
		model,
		maxTokens,
	), nil
}

// ----------------------------------------------------------------
// Internal Constructor
// ----------------------------------------------------------------
func newProvider(
	client httpClient,
	baseURL string,
	model string,
	maxTokens int,
) *Provider {

	return &Provider{
		client:    client,
		endpoint:  strings.TrimRight(baseURL, "/") + "/api/chat",
		model:     model,
		maxTokens: maxTokens,
	}
}

// ----------------------------------------------------------------
// Generate SQL for prompt request
// ----------------------------------------------------------------
func (p *Provider) GenerateSQL(
	ctx context.Context,
	request nl2sql.GenerateSQLRequest,
) (nl2sql.GenerateSQLResponse, error) {

	if strings.TrimSpace(request.Prompt) == "" {
		return nl2sql.GenerateSQLResponse{}, ErrEmptyPrompt
	}

	payload := chatRequest{
		Model: p.model,
		Messages: []chatMessage{
			{
				Role:    "user",
				Content: request.Prompt,
			},
		},
		Stream: false,
		Options: chatOptions{
			Temperature: 0,
			NumPredict:  p.maxTokens,
		},
	}

	body, err := json.Marshal(payload)
	if err != nil {
		return nl2sql.GenerateSQLResponse{},
			fmt.Errorf("marshal ollama request: %w", err)
	}

	httpRequest, err := http.NewRequestWithContext(
		ctx,
		http.MethodPost,
		p.endpoint,
		bytes.NewReader(body),
	)
	if err != nil {
		return nl2sql.GenerateSQLResponse{},
			fmt.Errorf("create ollama request: %w", err)
	}

	httpRequest.Header.Set("Content-Type", "application/json")

	response, err := p.client.Do(httpRequest)
	if err != nil {
		return nl2sql.GenerateSQLResponse{},
			fmt.Errorf("ollama chat request: %w", err)
	}
	defer response.Body.Close()

	if response.StatusCode < 200 || response.StatusCode >= 300 {
		responseBody, _ := io.ReadAll(
			io.LimitReader(response.Body, 4096),
		)

		return nl2sql.GenerateSQLResponse{},
			fmt.Errorf(
				"ollama returned HTTP %d: %s",
				response.StatusCode,
				strings.TrimSpace(string(responseBody)),
			)
	}

	var result chatResponse

	if err := json.NewDecoder(response.Body).Decode(&result); err != nil {
		return nl2sql.GenerateSQLResponse{},
			fmt.Errorf("decode ollama response: %w", err)
	}

	raw := strings.TrimSpace(result.Message.Content)

	if raw == "" {
		return nl2sql.GenerateSQLResponse{}, ErrEmptyResponse
	}

	parsed, err := parseResponse(raw)
	if err != nil {
		return nl2sql.GenerateSQLResponse{}, err
	}

	return parsed, nil
}

// ----------------------------------------------------------------
// Parse response
// ----------------------------------------------------------------
func parseResponse(raw string) (nl2sql.GenerateSQLResponse, error) {

	sqlLocation := sqlHeader.FindStringIndex(raw)
	explanationLocation := explanationHeader.FindStringIndex(raw)

	if sqlLocation == nil || explanationLocation == nil {
		return nl2sql.GenerateSQLResponse{}, ErrInvalidFormat
	}

	if explanationLocation[0] <= sqlLocation[1] {
		return nl2sql.GenerateSQLResponse{}, ErrInvalidFormat
	}

	statement := strings.TrimSpace(
		raw[sqlLocation[1]:explanationLocation[0]],
	)

	explanation := strings.TrimSpace(
		raw[explanationLocation[1]:],
	)

	if explanation == "" {
		return nl2sql.GenerateSQLResponse{}, ErrInvalidFormat
	}
	return nl2sql.GenerateSQLResponse{
		SQL:         statement,
		Explanation: explanation,
	}, nil
}
