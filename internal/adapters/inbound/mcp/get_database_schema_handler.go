// ----------------------------------------------------------------
// GetDatabaseSchemaHandler
// handler to get all te database information (schema)
//    handler -> service -> repository
//
// Yamil Bracho
// Dic,26, 2026
// ----------------------------------------------------------------

package mcp

import (
	"context"

	sdk "github.com/modelcontextprotocol/go-sdk/mcp"
	"nlda/internal/domain"
)

// Definition of output of the handler
type GetDatabaseSchemaOutput struct {
	Schema domain.DatabaseSchema `json:"schema"`
}

// define action to be done for handler
type databaseSchemaReader interface {
	GetDatabaseSchema(ctx context.Context) (*domain.DatabaseSchema, error)
}

// Definition of the handler
type GetDatabaseSchemaHandler struct {
	service databaseSchemaReader
}

// ----------------------------------------------------------------
// Constructor
// ----------------------------------------------------------------
func NewGetDatabaseSchemaHandler(service databaseSchemaReader) *GetDatabaseSchemaHandler {

	return &GetDatabaseSchemaHandler{
		service: service,
	}
}

// ----------------------------------------------------------------
// Handle
// Executes actions
// ----------------------------------------------------------------
func (h *GetDatabaseSchemaHandler) Handle(
	ctx context.Context,
	_ *sdk.CallToolRequest,
	_ struct{},
) (*sdk.CallToolResult, GetDatabaseSchemaOutput, error) {

	schema, err := h.service.GetDatabaseSchema(ctx)
	if err != nil {
		return nil, GetDatabaseSchemaOutput{}, err
	}

	if schema == nil {
		return nil, GetDatabaseSchemaOutput{}, nil
	}

	output := GetDatabaseSchemaOutput{
		Schema: *schema,
	}

	return nil, output, nil
}
