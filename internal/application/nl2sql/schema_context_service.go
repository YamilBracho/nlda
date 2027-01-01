// ----------------------------------------------------------------
// SchemaContextService
// Generate SQL from the question and the schema.
//
// Yamil Bracho
// Dic,28, 2026
// ----------------------------------------------------------------

package nl2sql

import (
	"context"
	"fmt"
	"sort"
	"strings"

	"nlda/internal/domain"
)

// databaseSchemaReader defines the schema information required
// by SchemaContextService.
type databaseSchemaReader interface {
	GetDatabaseSchema(
		ctx context.Context,
	) (*domain.DatabaseSchema, error)
}

// SchemaContextService builds a textual representation
// of the database schema for an LLM.
type SchemaContextService struct {
	schemaReader databaseSchemaReader
}

// ----------------------------------------------------------------
// Constructor.
// ----------------------------------------------------------------
func NewSchemaContextService(
	schemaReader databaseSchemaReader,
) *SchemaContextService {
	return &SchemaContextService{
		schemaReader: schemaReader,
	}
}

// ----------------------------------------------------------------
// GetContext retrieves the database schema and converts it
// into a textual context.
// ----------------------------------------------------------------
func (s *SchemaContextService) GetContext(
	ctx context.Context,
) (string, error) {

	schema, err := s.schemaReader.GetDatabaseSchema(ctx)
	if err != nil {
		return "", fmt.Errorf("get database schema: %w", err)
	}

	if schema == nil {
		return "", fmt.Errorf("database schema is nil")
	}

	if len(schema.Objects) == 0 {
		return "", fmt.Errorf("database schema contains no objects")
	}

	var builder strings.Builder

	if strings.TrimSpace(schema.Name) == "" {
		return "", fmt.Errorf("database schema name is empty")
	}

	if strings.TrimSpace(schema.Type) == "" {
		return "", fmt.Errorf("database schema type is empty")
	}

	fmt.Fprintf(&builder,
		"DATABASE: %s\nDATABASE TYPE: %s\n\n",
		schema.Name, schema.Type,
	)

	objects := make([]domain.DatabaseObject, len(schema.Objects))
	copy(objects, schema.Objects)

	// Keep the generated context deterministic.
	sort.Slice(objects, func(i, j int) bool {
		return strings.ToLower(objects[i].Name) <
			strings.ToLower(objects[j].Name)
	})

	s.writeObjects(&builder, objects)
	s.writeRelationships(&builder, objects)

	return builder.String(), nil
}

// ----------------------------------------------------------------
// writeObjects writes tables and views.
// ----------------------------------------------------------------
func (s *SchemaContextService) writeObjects(
	builder *strings.Builder,
	objects []domain.DatabaseObject,
) {
	builder.WriteString("DATABASE OBJECTS\n")
	builder.WriteString("================\n\n")

	for _, object := range objects {
		objectType := strings.ToUpper(object.Type)

		fmt.Fprintf(builder,
			"%s: %s\n",
			objectType,
			object.Name)

		columns := make([]domain.Column, len(object.Columns))
		copy(columns, object.Columns)

		sort.Slice(columns, func(i, j int) bool {
			return columns[i].Position < columns[j].Position
		})

		for _, column := range columns {
			builder.WriteString("  - ")
			builder.WriteString(column.Name)
			builder.WriteString(" (")
			builder.WriteString(column.DataType)

			if column.IsPrimaryKey {
				builder.WriteString(", PRIMARY KEY")
			}

			if column.NotNull {
				builder.WriteString(", NOT NULL")
			}

			if column.DefaultValue != nil {
				builder.WriteString(", DEFAULT ")
				builder.WriteString(*column.DefaultValue)
			}

			builder.WriteString(")\n")
		}

		builder.WriteString("\n")
	}
}

// ----------------------------------------------------------------
// writeRelationships writes the foreign key relationships.
// ----------------------------------------------------------------
func (s *SchemaContextService) writeRelationships(
	builder *strings.Builder,
	objects []domain.DatabaseObject,
) {
	builder.WriteString("TABLE RELATIONSHIPS\n")
	builder.WriteString("===================\n\n")

	relationshipCount := 0

	for _, object := range objects {
		if !strings.EqualFold(object.Type, "table") {
			continue
		}

		for _, fk := range object.ForeignKeys {
			builder.WriteString(fmt.Sprintf(
				"%s.%s -> %s.%s\n",
				object.Name,
				fk.FromColumn,
				fk.ReferencedTable,
				fk.ToColumn,
			))

			relationshipCount++
		}
	}

	if relationshipCount == 0 {
		builder.WriteString("No foreign key relationships found.\n")
	}

	builder.WriteString("\n")
}

//var _ SchemaContextProvider = (*SchemaContextService)(nil)
