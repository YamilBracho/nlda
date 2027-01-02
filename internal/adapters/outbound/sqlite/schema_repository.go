// ----------------------------------------------------------------
// SchemaRepository
// SQLITE Implementation.
// Gets information about its structure using inner internal tables and PRAGMA commands
//
// Command					Information
// sqlite_master			Tables & View
// PRAGMA table_info		Columns, types, default values and PK
// PRAGMA foreign_key_list	Table Relations
//
// Yamil Bracho
// Dic,26, 2026
// ----------------------------------------------------------------

package sqlite

import (
	"context"
	"database/sql"
	"fmt"
	"nlda/internal/domain"
	"strings"
	"sync"
)

// Schema repository definition
type SchemaRepository struct {
	db           *sql.DB
	databaseName string

	mu           sync.RWMutex
	cachedSchema *domain.DatabaseSchema
	cacheLoaded  bool
}

// ---------------------------------------------------------------------
// Constructor
// ---------------------------------------------------------------------
func NewSchemaRepository(
	db *sql.DB,
	databaseName string,
) *SchemaRepository {
	return &SchemaRepository{
		db:           db,
		databaseName: databaseName,
	}
}

// ---------------------------------------------------------------------
// Get full schema
// The first time loads from database and save in cache
// next calls use cache
// ---------------------------------------------------------------------
func (sr *SchemaRepository) GetSchema(
	ctx context.Context,
) (*domain.DatabaseSchema, error) {
	sr.mu.RLock()
	if sr.cacheLoaded {
		schema := sr.cachedSchema
		sr.mu.RUnlock()

		return schema, nil
	}

	sr.mu.RUnlock()

	sr.mu.Lock()
	defer sr.mu.Unlock()

	// Double-check cache.
	// Another goroutine may have loaded it
	// while this goroutine was waiting.
	if sr.cacheLoaded {
		return sr.cachedSchema, nil
	}

	// Load schema from database.
	schema, err := sr.loadSchemaFromDB(ctx)
	if err != nil {
		return nil, err
	}

	sr.cachedSchema = schema
	sr.cacheLoaded = true

	return sr.cachedSchema, nil
}

// ---------------------------------------------------------------------
// Get full schema for database
// ---------------------------------------------------------------------
func (sr *SchemaRepository) loadSchemaFromDB(
	ctx context.Context,
) (*domain.DatabaseSchema, error) {

	schema := &domain.DatabaseSchema{
		Name:    sr.databaseName,
		Type:    "SQLite",
		Objects: make([]domain.DatabaseObject, 0),
	}

	objects, err := sr.getTablesAndViews(ctx)
	if err != nil {
		return nil, fmt.Errorf("iterate database objects: %w", err)
	}

	// Now we have tables & views, get their columns & ForeignKeys
	for i := range objects {
		tvName := objects[i].Name
		columns, err := sr.getColumns(ctx, tvName)
		if err != nil {
			return nil, err
		}
		objects[i].Columns = columns

		if strings.EqualFold(objects[i].Type, "view") {
			objects[i].ForeignKeys = []domain.ForeignKey{}
			continue
		}

		foreignKeys, err := sr.getForeignKeys(ctx, tvName)
		if err != nil {
			return nil, err
		}
		objects[i].ForeignKeys = foreignKeys
	}

	schema.Objects = objects

	return schema, nil
}

// ---------------------------------------------------------------------
// Return slice for tables and view
// ---------------------------------------------------------------------
func (sr *SchemaRepository) getTablesAndViews(
	ctx context.Context,
) ([]domain.DatabaseObject, error) {

	query := `
        SELECT name, type
        FROM sqlite_master
        WHERE type IN ('table', 'view')
		AND name NOT LIKE 'sqlite_%'
        ORDER BY type, name
	`

	return sr.getObjectByQuery(ctx, query)
}

// ---------------------------------------------------------------------
// Gets columns for a table or view
// ---------------------------------------------------------------------
func (sr *SchemaRepository) getColumns(
	ctx context.Context,
	tvName string,
) ([]domain.Column, error) {

	// SQLite PRAGMA does not accept a parameter for the table name.
	// Quote the identifier and escape embedded double quotes.
	escapedName := strings.ReplaceAll(tvName, `"`, `""`)

	query := fmt.Sprintf(`PRAGMA table_info("%s")`, escapedName)
	rows, err := sr.db.QueryContext(ctx, query)
	if err != nil {
		return nil, fmt.Errorf("query columns for %s: %w", tvName, err)
	}
	defer rows.Close()

	columns := make([]domain.Column, 0)
	for rows.Next() {
		var column domain.Column
		var notNull int
		var primaryKey int
		var defaultValue sql.NullString

		err := rows.Scan(
			&column.Position,
			&column.Name,
			&column.DataType,
			&notNull,
			&defaultValue,
			&primaryKey,
		)
		if err != nil {
			return nil, fmt.Errorf("scan column for %s: %w", tvName, err)
		}

		column.NotNull = notNull == 1
		column.IsPrimaryKey = primaryKey > 0

		if defaultValue.Valid {
			value := defaultValue.String
			column.DefaultValue = &value
		}

		columns = append(columns, column)
	}

	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("iterate columns for %s: %w", tvName, err)
	}

	return columns, nil

}

// ---------------------------------------------------------------------
// Gets Foreign keys for a table
// ---------------------------------------------------------------------
func (sr *SchemaRepository) getForeignKeys(
	ctx context.Context,
	tvName string,
) ([]domain.ForeignKey, error) {

	// SQLite PRAGMA does not accept a parameter for the table name.
	// Quote the identifier and escape embedded double quotes.
	escapedName := strings.ReplaceAll(tvName, `"`, `""`)

	query := fmt.Sprintf(`PRAGMA foreign_key_list("%s")`, escapedName)

	rows, err := sr.db.QueryContext(ctx, query)
	if err != nil {
		return nil, fmt.Errorf("query foreign keys for %s: %w", tvName, err)
	}
	defer rows.Close()

	foreignKeys := make([]domain.ForeignKey, 0)

	for rows.Next() {
		var fk domain.ForeignKey

		var match string

		err := rows.Scan(
			&fk.ID,
			&fk.Sequence,
			&fk.ReferencedTable,
			&fk.FromColumn,
			&fk.ToColumn,
			&fk.OnUpdate,
			&fk.OnDelete,
			&match,
		)
		if err != nil {
			return nil, fmt.Errorf("scan foreign key for %s: %w", tvName, err)
		}

		foreignKeys = append(foreignKeys, fk)
	}

	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("iterate foreign keys for %s: %w", tvName, err)
	}

	return foreignKeys, nil

}

// ---------------------------------------------------------------------
// Get Tables/Views according passed query
// ---------------------------------------------------------------------
func (sr *SchemaRepository) getObjectByQuery(
	ctx context.Context,
	query string,
) ([]domain.DatabaseObject, error) {

	rows, err := sr.db.QueryContext(ctx, query)
	if err != nil {
		return []domain.DatabaseObject{}, fmt.Errorf("query database objects: %w", err)
	}

	var objects []domain.DatabaseObject
	for rows.Next() {
		var object domain.DatabaseObject

		if err := rows.Scan(&object.Name, &object.Type); err != nil {
			rows.Close()
			return nil, fmt.Errorf("scan database object: %w", err)
		}

		objects = append(objects, object)
	}

	if err := rows.Err(); err != nil {
		rows.Close()
		return []domain.DatabaseObject{}, fmt.Errorf("iterate database objects: %w", err)
	}

	return objects, nil

}
