// ----------------------------------------------------------------
// LLM_Provider
// Generate SQL from the question and the schema.
//
// Yamil Bracho
// Dic,28, 2026
// ----------------------------------------------------------------

package nl2sql

import "context"

type LLMProvider interface {
	GenerateSQL(
		ctx context.Context,
		request GenerateSQLRequest,
	) (GenerateSQLResponse, error)
}
