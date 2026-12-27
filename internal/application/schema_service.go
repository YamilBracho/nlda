// ----------------------------------------------------------------
// SchemaService
// Service to handle Schema operations
// The genera architecture is
//    Handler-> Service -> Repository
//
// Yamil Bracho
// Dic,26, 2026
// ----------------------------------------------------------------

package application

import (
	"context"
	"fmt"
	"nlda/internal/domain"
	"strings"
)

// Service definition
type SchemaService struct {
	repository SchemaRepository
}

// ----------------------------------------------------------------
// Constructor
// ----------------------------------------------------------------
func NewSchemaService(repository SchemaRepository) *SchemaService {
	return &SchemaService{
		repository: repository,
	}
}

// ----------------------------------------------------------------
// GetDatabaseSchema returns the complete database schema.
// ----------------------------------------------------------------
func (ss *SchemaService) GetDatabaseSchema(
	ctx context.Context,
) (*domain.DatabaseSchema, error) {

	schema, err := ss.repository.GetSchema(ctx)
	if err != nil {
		return nil, fmt.Errorf("get database schema: %w", err)
	}

	return schema, nil
}

// ----------------------------------------------------------------
// GetTables returns all database tables.
// ----------------------------------------------------------------
func (ss *SchemaService) GetTables(
	ctx context.Context,
) ([]domain.DatabaseObject, error) {

	schema, err := ss.repository.GetSchema(ctx)
	if err != nil {
		return nil, err
	}

	var tables []domain.DatabaseObject
	for _, object := range schema.Objects {
		if strings.EqualFold(object.Type, "table") {
			tables = append(tables, object)
		}
	}

	return tables, nil
}

// ----------------------------------------------------------------
// GetViews returns all database views.
// ----------------------------------------------------------------
func (ss *SchemaService) GetViews(
	ctx context.Context,
) ([]domain.DatabaseObject, error) {

	schema, err := ss.repository.GetSchema(ctx)
	if err != nil {
		return nil, err
	}

	var views []domain.DatabaseObject
	for _, object := range schema.Objects {
		if strings.EqualFold(object.Type, "view") {
			views = append(views, object)
		}
	}

	return views, nil
}

// ----------------------------------------------------------------
// Get informacion for a table.
// ----------------------------------------------------------------
func (ss *SchemaService) GetTableDetails(
	ctx context.Context,
	tableName string,
) (*domain.DatabaseObject, error) {

	tableName = strings.TrimSpace(tableName)

	if tableName == "" {
		return nil, fmt.Errorf("table name cannot be empty")
	}

	tables, err := ss.GetTables(ctx)
	if err != nil {
		return nil, err
	}

	for _, table := range tables {
		if strings.EqualFold(table.Name, tableName) {
			return &table, nil
		}
	}

	return nil, fmt.Errorf("table %q not found", tableName)

}
