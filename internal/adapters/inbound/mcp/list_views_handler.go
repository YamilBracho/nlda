// ----------------------------------------------------------------
// NewListViewsHandler
// handler to get views (name)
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
type ListViewsOutput struct {
	Views []string `json:"views"`
}

// Definition of this handler
type ListViewsHandler struct {
	service viewLister
}

// ----------------------------------------------------------------
// Constructor
// ----------------------------------------------------------------
func NewListViewsHandler(service viewLister) *ListViewsHandler {
	return &ListViewsHandler{
		service: service,
	}
}

// ----------------------------------------------------------------
// Handle
// Executes actions
// ----------------------------------------------------------------
func (h *ListViewsHandler) Handle(
	ctx context.Context,
	_ *sdk.CallToolRequest,
	_ struct{},
) (*sdk.CallToolResult, ListViewsOutput, error) {

	objects, err := h.service.GetViews(ctx)
	if err != nil {
		return nil, ListViewsOutput{},
			fmt.Errorf("list_views: %w", err)
	}

	views := make([]string, 0, len(objects))
	for _, object := range objects {
		views = append(views, object.Name)
	}

	return nil, ListViewsOutput{
		Views: views,
	}, nil
}
