// ----------------------------------------------------------------
// ExecuteReadQueryHandler
// handler to allows the MCP Server to execute SQL Statements
//
// Yamil Bracho
// Dic,26, 2026
// ----------------------------------------------------------------

package mcp

import (
	"context"
	"fmt"
	"strings"

	domquery "nlda/internal/domain/query"

	sdk "github.com/modelcontextprotocol/go-sdk/mcp"
)

// readQueryExecutor defines the application capability
// required by this handler.
type readQueryExecutor interface {
	ExecuteReadQuery(
		ctx context.Context,
		statement string,
		limit int,
	) (*domquery.QueryResults, error)
}

// ExecuteReadQueryInput represents the tool arguments.
type ExecuteReadQueryInput struct {
	Statement string `json:"statement" jsonschema:"Read-only SQL SELECT statement to execute"`
	Limit     int    `json:"limit" jsonschema:"Maximum number of rows to return"`
}

// ExecuteReadQueryHandler handles the execute_read_query MCP tool.
type ExecuteReadQueryHandler struct {
	service      readQueryExecutor
	defaultLimit int
}

// ----------------------------------------------------------------
// Constructor
// ----------------------------------------------------------------
func NewExecuteReadQueryHandler(
	service readQueryExecutor,
	defaultLimit int,
) *ExecuteReadQueryHandler {

	return &ExecuteReadQueryHandler{
		service:      service,
		defaultLimit: defaultLimit,
	}
}

// ----------------------------------------------------------------
// Handle
// Executes actions
// ----------------------------------------------------------------
func (h *ExecuteReadQueryHandler) Handle(
	ctx context.Context,
	_ *sdk.CallToolRequest,
	input ExecuteReadQueryInput,
) (*sdk.CallToolResult, domquery.QueryResults, error) {

	statement := strings.TrimSpace(input.Statement)
	if statement == "" {
		return nil, domquery.QueryResults{}, fmt.Errorf("execute_read_query: statement is required")
	}

	// Use configured default when limit is omitted or zero.
	limit := input.Limit
	if limit < 0 {
		return nil, domquery.QueryResults{},
			fmt.Errorf("execute_read_query: configured default limit must be greater than zero")
	}

	if limit == 0 {
		if h.defaultLimit <= 0 {
			return nil, domquery.QueryResults{},
				fmt.Errorf("execute_read_query: configured default limit must be greater than zero")
		}

		limit = h.defaultLimit
	}

	results, err := h.service.ExecuteReadQuery(
		ctx,
		statement,
		limit,
	)
	if err != nil {
		return nil, domquery.QueryResults{}, fmt.Errorf("execute_read_query: %w", err)
	}

	return nil, *results, nil
}
