package unavailable

import (
	"context"
	"errors"
	"nlda/internal/application/nl2sql"
)

var ErrLLMUnavailable = errors.New(
	"LLM provider is not configured",
)

type Provider struct{}

var _ nl2sql.LLMProvider = (*Provider)(nil)

// ----------------------------------------------------------------
// NewProvider creates a new instance of the LLM provider
// ----------------------------------------------------------------
func NewProvider() *Provider {
	return &Provider{}
}

func (p *Provider) GenerateSQL(
	ctx context.Context,
	request nl2sql.GenerateSQLRequest,
) (nl2sql.GenerateSQLResponse, error) {

	return nl2sql.GenerateSQLResponse{},
		ErrLLMUnavailable
}
