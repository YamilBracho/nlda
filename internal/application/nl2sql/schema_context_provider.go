// ----------------------------------------------------------------
// SchemaContextProvider
// Provide information on the Northwind schema.
//
// Yamil Bracho
// Dic,28, 2026
// ----------------------------------------------------------------

package nl2sql

import "context"

type SchemaContextProvider interface {
	GetContext(
		ctx context.Context,
	) (string, error)
}
