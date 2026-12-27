// ----------------------------------------------------------------
// NewListTablesHandler
// handler to get tables (name)
//    handler -> service -> repository
//
// Yamil Bracho
// Dic,26, 2026
// ----------------------------------------------------------------

package mcp

import (
	"context"
	"fmt"

	sdk "github.com/modelcontextprotocol/go-sdk/mcp"
)

// Output for this handler
type ListTablesOutput struct {
	Tables []string `json:"tables" jsonschema:"Names of the database tables"`
}

// Definition of this handler
type ListTablesHandler struct {
	service tableLister
}

// ----------------------------------------------------------------
// Constructor
// ----------------------------------------------------------------
func NewListTablesHandler(service tableLister) *ListTablesHandler {
	return &ListTablesHandler{
		service: service,
	}
}

// ----------------------------------------------------------------
// Handle
// Executes actions
// ----------------------------------------------------------------
func (h *ListTablesHandler) Handle(
	ctx context.Context,
	_ *sdk.CallToolRequest,
	_ struct{},
) (*sdk.CallToolResult, ListTablesOutput, error) {

	objects, err := h.service.GetTables(ctx)
	if err != nil {
		return nil, ListTablesOutput{},
			fmt.Errorf("list_tables: %w", err)
	}

	tables := make([]string, 0, len(objects))
	for _, object := range objects {
		tables = append(tables, object.Name)
	}

	return nil, ListTablesOutput{
		Tables: tables,
	}, nil
}
