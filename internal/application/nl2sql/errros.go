// ----------------------------------------------------------------
// Errors
// Some error objects
//
// Yamil Bracho
// Dic,28, 2026
// ----------------------------------------------------------------

package nl2sql

import "errors"

var (
	ErrEmptyQuestion      = errors.New("question cannot be empty")
	ErrEmptySchemaContext = errors.New("schema context cannot be empty")
	ErrEmptyGeneratedSQL  = errors.New("LLM generated empty SQL")
)
