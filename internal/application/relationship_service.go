// ----------------------------------------------------------------
// RelationShip Service
// Service to handle operations for relation between tables
//
// Yamil Bracho
// Dic,26, 2026
// ----------------------------------------------------------------

package application

import (
	"context"
	"fmt"
	"strings"

	"nlda/internal/domain"
)

// Interface to define the operation to be done
type databaseSchemaReader interface {
	GetDatabaseSchema(ctx context.Context) (*domain.DatabaseSchema, error)
}

// Define Service
type RelationshipService struct {
	schemaReader databaseSchemaReader
}

// Define struct to indicate relation between tables
type TableRelationship struct {
	SourceTable  string `json:"source_table"`
	TargetTable  string `json:"target_table"`
	SourceColumn string `json:"source_column"`
	TargetColumn string `json:"target_column"`
	Direction    string `json:"direction"`
	OnUpdate     string `json:"on_update"`
	OnDelete     string `json:"on_delete"`
}

// ----------------------------------------------------------------
// Constructor
// ----------------------------------------------------------------
func NewRelationshipService(
	schemaReader databaseSchemaReader,
) *RelationshipService {

	return &RelationshipService{
		schemaReader: schemaReader,
	}
}

// ----------------------------------------------------------------
// Returns all the relation from on particular table to other
// table sin the schema
// ----------------------------------------------------------------
func (rs *RelationshipService) GetTableRelationships(
	ctx context.Context,
	tableName string,
) ([]TableRelationship, error) {

	tableName = strings.TrimSpace(tableName)

	if tableName == "" {
		return nil, fmt.Errorf("table name cannot be empty")
	}

	schema, err := rs.schemaReader.GetDatabaseSchema(ctx)
	if err != nil {
		return nil, fmt.Errorf("getting database schema: %w", err)
	}

	if schema == nil {
		return nil, fmt.Errorf("database schema is nil")
	}

	// Verify that the requested table exists.
	idx := findTableIndex(schema.Objects, tableName)
	if idx == -1 {
		return nil, fmt.Errorf("table %q not found", tableName)
	}

	requestTable := schema.Objects[idx]
	relationships := collectOutgoingRelationships(requestTable)

	relationships = append(
		relationships,
		collectIncomingRelationships(schema.Objects, requestTable.Name)...,
	)

	return relationships, nil
}

// ----------------------------------------------------------------
// Finds the position of a table in the array of databse objects
// (table/view)
// if not found it return -1
// ----------------------------------------------------------------
func findTableIndex(
	objects []domain.DatabaseObject,
	tableName string,
) int {

	idx := -1
	for i, obj := range objects {
		if strings.EqualFold(obj.Name, tableName) &&
			strings.EqualFold(obj.Type, "table") {
			idx = i
			break
		}
	}

	return idx
}

// ----------------------------------------------------------------
// Return tables related with the selected table
// Outgoing: requested table references another table.
// ----------------------------------------------------------------
func collectOutgoingRelationships(
	table domain.DatabaseObject,
) []TableRelationship {

	relationships := make([]TableRelationship, 0, len(table.ForeignKeys))

	for _, fk := range table.ForeignKeys {

		relationships = append(relationships, TableRelationship{
			SourceTable:  table.Name,
			TargetTable:  fk.ReferencedTable,
			Direction:    "outgoing",
			SourceColumn: fk.FromColumn,
			TargetColumn: fk.ToColumn,
			OnUpdate:     fk.OnUpdate,
			OnDelete:     fk.OnDelete,
		})
	}

	return relationships
}

// ----------------------------------------------------------------
// Returns table that reference the selected table
// ----------------------------------------------------------------
func collectIncomingRelationships(
	objects []domain.DatabaseObject,
	targetTable string,
) []TableRelationship {

	var relationships []TableRelationship

	for _, obj := range objects {
		if strings.EqualFold(obj.Type, "view") || 
		   strings.EqualFold(obj.Name, targetTable) {
			continue
		}
		relationships = append(
			relationships,
			matchIncomingForeignKeys(obj, targetTable)...,
		)
	}

	return relationships
}

// ----------------------------------------------------------------
// Check if ForeignKey for the current table if the targetTable
// is refrenced
// ----------------------------------------------------------------
func matchIncomingForeignKeys(
	source domain.DatabaseObject,
	targetTable string,
) []TableRelationship {

	var matches []TableRelationship

	for _, fk := range source.ForeignKeys {
		if strings.EqualFold(fk.ReferencedTable, targetTable) {
			matches = append(matches, TableRelationship{
				SourceTable:  source.Name,
				TargetTable:  fk.ReferencedTable,
				Direction:    "incoming",
				SourceColumn: fk.FromColumn,
				TargetColumn: fk.ToColumn,
				OnUpdate:     fk.OnUpdate,
				OnDelete:     fk.OnDelete,
			})
		}
	}

	return matches
}
