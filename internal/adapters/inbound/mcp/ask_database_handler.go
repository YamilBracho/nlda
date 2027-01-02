// ----------------------------------------------------------------
// GetDatabaseSchemaHanAskdatabaseHandler
// handler to receive a prompt in NL and returns its
// SQl representation
//
// Yamil Bracho
// Dic,26, 2026
// ----------------------------------------------------------------

package mcp

import (
	"context"
	"fmt"
	"strings"

	"nlda/internal/application/nl2sql"

	sdk "github.com/modelcontextprotocol/go-sdk/mcp"
)

// naturalLanguageQueryService defines the application capability
// required by this handler.
type naturalLanguageQueryService interface {
	Ask(
		ctx context.Context,
		question string,
		limit int,
		offset int,
	) (*nl2sql.NaturalLanguageResult, error)
}

// AskDatabaseInput represents the tool arguments.
type AskDatabaseInput struct {
	Question string `json:"question" jsonschema:"Natural language question about the database"`
	Limit    int    `json:"limit" jsonschema:"Maximum number of rows to return"`
	Offset   int    `json:"offset" jsonschema:"Number of rows to skip before returning results"`
}

// AskDatabaseHandler handles the ask_database MCP tool.
type AskDatabaseHandler struct {
	service      naturalLanguageQueryService
	defaultLimit int
}

// ----------------------------------------------------------------
// Constructor
// ----------------------------------------------------------------
func NewAskDatabaseHandler(
	service naturalLanguageQueryService,
	defaultLimit int,
) *AskDatabaseHandler {
	return &AskDatabaseHandler{
		service:      service,
		defaultLimit: defaultLimit,
	}
}

// ----------------------------------------------------------------
// Handle processes a natural language database question.
// ----------------------------------------------------------------
func (h *AskDatabaseHandler) Handle(
	ctx context.Context,
	_ *sdk.CallToolRequest,
	input AskDatabaseInput,
) (*sdk.CallToolResult, nl2sql.NaturalLanguageResult, error) {

	question := strings.TrimSpace(input.Question)

	if question == "" {
		return nil, nl2sql.NaturalLanguageResult{},
			fmt.Errorf("ask_database: question is required")
	}

	limit := input.Limit

	if limit < 0 {
		return nil, nl2sql.NaturalLanguageResult{},
			fmt.Errorf("ask_database: limit cannot be negative")
	}

	if input.Offset < 0 {
		return nil, nl2sql.NaturalLanguageResult{},
			fmt.Errorf("ask_database: offset cannot be negative")
	}

	if limit == 0 {
		if h.defaultLimit <= 0 {
			return nil, nl2sql.NaturalLanguageResult{},
				fmt.Errorf("ask_database: configured default limit must be greater than zero")
		}

		limit = h.defaultLimit
	}

	result, err := h.service.Ask(
		ctx,
		question,
		limit,
		input.Offset,
	)
	if err != nil {
		return nil, nl2sql.NaturalLanguageResult{},
			fmt.Errorf("ask_database: %w", err)
	}

	if result == nil {
		return nil, nl2sql.NaturalLanguageResult{},
			fmt.Errorf("ask_database: service returned nil result")
	}

	return nil, *result, nil
}
