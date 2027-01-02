// ----------------------------------------------------------------
// SchemaRepository
// Define the interface for operations with database schema
//
// Yamil Bracho
// Dic,26, 2026
// ----------------------------------------------------------------

package application

import (
	"context"
	"nlda/internal/domain"
)


// Contract any adapter has to implement to get the data schema
// You could create adapter for PostgreSQL, SQL Server,..
type SchemaRepository interface {
	GetSchema(ctx context.Context) (*domain.DatabaseSchema, error)
}
