// ----------------------------------------------------------------
// provider
// Provider for Anthropic
//
// Yamil Bracho
// Dic,28, 2026
// ----------------------------------------------------------------

package anthropic

import (
	"context"
	"errors"
	"fmt"
	"regexp"
	"strings"

	sdk "github.com/anthropics/anthropic-sdk-go/v2"
	"github.com/anthropics/anthropic-sdk-go/v2/option"

	"nlda/internal/application/nl2sql"
)

var (
	ErrMissingAPIKey = errors.New("anthropic API key is required")
	ErrMissingModel  = errors.New("anthropic model is required")
	ErrInvalidTokens = errors.New("max tokens must be greater than zero")
	ErrEmptyResponse = errors.New("anthropic returned an empty response")
	ErrInvalidFormat = errors.New("anthropic response has an invalid format")
	ErrIncomplete    = errors.New("anthropic response reached max tokens")
	ErrEmptyPrompt   = errors.New("prompt cannot be empty")
)

// AnthropicProvider implements the LLMProvider interface 
// for Anthropic.
type AnthropicProvider struct {
	client    messageClient
	model     string
	maxTokens int
}

var _ nl2sql.LLMProvider = (*AnthropicProvider)(nil)

// ----------------------------------------------------------------
// Constructor
// ----------------------------------------------------------------
func NewProvider(
	apiKey string,
	model string,
	maxTokens int,
) (*AnthropicProvider, error) {

	apiKey = strings.TrimSpace(apiKey)
	model = strings.TrimSpace(model)

	if apiKey == "" {
		return nil, ErrMissingAPIKey
	}

	if model == "" {
		return nil, ErrMissingModel
	}

	if maxTokens <= 0 {
		return nil, ErrInvalidTokens
	}

	client := sdk.NewClient(
		option.WithAPIKey(apiKey),
	)

	return newProvider(
		&client.Messages,
		model,
		maxTokens,
	), nil
}

// ----------------------------------------------------------------
// newProvider allows injecting a mock client in unit tests.
// ----------------------------------------------------------------
func newProvider(
	client messageClient,
	model string,
	maxTokens int,
) *AnthropicProvider {

	return &AnthropicProvider{
		client:    client,
		model:     model,
		maxTokens: maxTokens,
	}
}

// ----------------------------------------------------------------
// Implements internal/application/nl2sql/LLMProvider interface
// ----------------------------------------------------------------
func (p *AnthropicProvider) GenerateSQL(
	ctx context.Context,
	request nl2sql.GenerateSQLRequest,
) (nl2sql.GenerateSQLResponse, error) {

	if strings.TrimSpace(request.Prompt) == "" {
		return nl2sql.GenerateSQLResponse{}, ErrEmptyPrompt
	}

	response, err := p.client.New(
		ctx,
		sdk.MessageNewParams{
			Model:     sdk.Model(p.model),
			MaxTokens: int64(p.maxTokens),
			Messages: []sdk.MessageParam{
				sdk.NewUserMessage(
					sdk.NewTextBlock(request.Prompt),
				),
			},
		},
	)

	if err != nil {
		return nl2sql.GenerateSQLResponse{},
			fmt.Errorf("anthropic message request: %w", err)
	}

	if response == nil {
		return nl2sql.GenerateSQLResponse{}, ErrEmptyResponse
	}

	if string(response.StopReason) == "max_tokens" {
		return nl2sql.GenerateSQLResponse{}, ErrIncomplete
	}

	var content strings.Builder

	for _, block := range response.Content {
		switch variant := block.AsAny().(type) {
		case sdk.TextBlock:
			content.WriteString(variant.Text)
		}
	}

	raw := strings.TrimSpace(content.String())

	if raw == "" {
		return nl2sql.GenerateSQLResponse{}, ErrEmptyResponse
	}

	result, err := parseResponse(raw)
	if err != nil {
		return nl2sql.GenerateSQLResponse{}, err
	}

	return result, nil
}

var (
	sqlHeader         = regexp.MustCompile(`(?im)^SQL:\s*`)
	explanationHeader = regexp.MustCompile(`(?im)^Explanation:\s*`)
)

// ----------------------------------------------------------------
// Parse Response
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
