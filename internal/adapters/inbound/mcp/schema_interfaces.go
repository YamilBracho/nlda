// ----------------------------------------------------------------
// SchemaInterfaces
// hInterface used for the tools
//
// Yamil Bracho
// Dic,26, 2026
// ----------------------------------------------------------------

package mcp

import (
	"context"
	"nlda/internal/domain"
)

// Provides access to database tables.
type tableLister interface {
	GetTables(
		ctx context.Context,
	) ([]domain.DatabaseObject, error)
}

// Provides access to database views.
type viewLister interface {
	GetViews(
		ctx context.Context,
	) ([]domain.DatabaseObject, error)
}

// Provides access to individual table details.
type tableDetailReader interface {
	GetTableDetails(
		ctx context.Context,
		tableName string,
	) (*domain.DatabaseObject, error)
}

// Provides access to the complete database schema.
type schemaReader interface {
	GetDatabaseSchema(
		ctx context.Context,
	) (*domain.DatabaseSchema, error)
}

// Aggregates the capabilities required by MCP Server.
type schemaProvider interface {
	tableLister
	viewLister
	tableDetailReader
	schemaReader
}
