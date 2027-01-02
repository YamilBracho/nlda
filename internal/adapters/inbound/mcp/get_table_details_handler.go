// ----------------------------------------------------------------
// GetTableDetailsHandler
// handler to get details of a particular table
//    handler -> service -> repository
//
// Yamil Bracho
// Dic,26, 2026
// ----------------------------------------------------------------

package mcp

import (
	"context"

	"nlda/internal/domain"

	sdk "github.com/modelcontextprotocol/go-sdk/mcp"
)

// Input for this handler
type GetTableDetailsInput struct {
	TableName string `json:"table_name" jsonschema:"Name of the database table"`
}

// Output for this handler
type GetTableDetailsOutput struct {
	Table domain.DatabaseObject `json:"table"`
}

// Definition of this handler
type GetTableDetailsHandler struct {
	service tableDetailReader
}

// ----------------------------------------------------------------
// Constructor
// ----------------------------------------------------------------
func NewGetTableDetailsHandler(service tableDetailReader) *GetTableDetailsHandler {
	return &GetTableDetailsHandler{
		service: service,
	}
}

// ----------------------------------------------------------------
// Handle
// Executes actions
// ----------------------------------------------------------------
func (h *GetTableDetailsHandler) Handle(
	ctx context.Context,
	_ *sdk.CallToolRequest,
	input GetTableDetailsInput,
) (*sdk.CallToolResult, GetTableDetailsOutput, error) {

	table, err := h.service.GetTableDetails(ctx, input.TableName)
	if err != nil {
		return nil, GetTableDetailsOutput{}, err
	}

	if table == nil {
		return nil, GetTableDetailsOutput{}, domain.ErrTableNotFound
	}

	return nil, GetTableDetailsOutput{
		Table: *table,
	}, nil
}
