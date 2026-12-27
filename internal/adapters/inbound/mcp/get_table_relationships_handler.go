// ----------------------------------------------------------------
// GetTableRelationshipsHandler
// handler to get relations of a give table to the others tables
// in the schema
//    handler -> service -> repository
//
// Yamil Bracho
// Dic,26, 2026
// ----------------------------------------------------------------

package mcp

import (
	"context"

	"nlda/internal/application"

	sdk "github.com/modelcontextprotocol/go-sdk/mcp"
)

// Interface for Reader
type tableRelationshipReader interface {
	GetTableRelationships(
		ctx context.Context,
		tableName string,
	) ([]application.TableRelationship, error)
}

// Input for this handler
type GetTableRelationshipsInput struct {
	TableName string `json:"table_name" jsonschema:"Name of the database table"`
}

// Output for this handler
type GetTableRelationshipsOutput struct {
	Relationships []application.TableRelationship `json:"relationships"`
}

// Definition of this handler
type GetTableRelationshipsHandler struct {
	service tableRelationshipReader
}

// ----------------------------------------------------------------
// Constructor
// ----------------------------------------------------------------
func NewGetTableRelationshipsHandler(service tableRelationshipReader) *GetTableRelationshipsHandler {
	return &GetTableRelationshipsHandler{
		service: service,
	}
}

// ----------------------------------------------------------------
// Handle
// Executes actions
// ----------------------------------------------------------------
func (h *GetTableRelationshipsHandler) Handle(
	ctx context.Context,
	_ *sdk.CallToolRequest,
	input GetTableRelationshipsInput,
) (*sdk.CallToolResult, GetTableRelationshipsOutput, error) {

	relationships, err := h.service.GetTableRelationships(
		ctx,
		input.TableName,
	)
	if err != nil {
		return nil, GetTableRelationshipsOutput{}, err
	}

	output := GetTableRelationshipsOutput{
		Relationships: relationships,
	}

	return nil, output, nil
}
