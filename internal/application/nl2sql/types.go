// ----------------------------------------------------------------
// Types
// Define inertafces for NL2SQL processing
//
// Yamil Bracho
// Dic,28, 2026
// ----------------------------------------------------------------

package nl2sql

import (
	domquery "nlda/internal/domain/query"
)

type GenerateSQLRequest struct {
	// Question      string
	// SchemaContext string
	Prompt string
}

type GenerateSQLResponse struct {
	SQL         string
	Explanation string
}

// SQLPromptInput contains the information required
// to build the SQL generation prompt.
type SQLPromptInput struct {
	Question      string
	SchemaContext string
}


// NaturalLanguageResult represents the result of processing
// a natural language question
type NaturalLanguageResult struct {
	Question     string                 `json:"question"`
	SQL          string                 `json:"sql"`
	Explanation  string                 `json:"explanation"`
	QueryResults *domquery.QueryResults `json:"query_results"`
}
