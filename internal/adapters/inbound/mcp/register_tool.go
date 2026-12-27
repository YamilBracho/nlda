// ----------------------------------------------------------------
// RegisterTool
// Register tools, setting input/output to avoid warning for
// jsonschema
//
// Yamil Bracho
// Dic,26, 2026
// ----------------------------------------------------------------

package mcp

import (
	"fmt"

	"github.com/google/jsonschema-go/jsonschema"
	sdk "github.com/modelcontextprotocol/go-sdk/mcp"
)

// ----------------------------------------------------------------
// Check input/output to valid jsonschema
// used to add a valid tool to the server
// ----------------------------------------------------------------
func registerTool[In, Out any](
	server *sdk.Server,
	tool *sdk.Tool,
	handler sdk.ToolHandlerFor[In, Out],
) error {

	outputSchema, err := jsonschema.For[Out](nil)
	if err != nil {
		return fmt.Errorf(
			"generate output schema for tool %q: %w",
			tool.Name,
			err,
		)
	}

	normalizeSchema(outputSchema)

	tool.OutputSchema = outputSchema

	sdk.AddTool(server, tool, handler)

	return nil
}
