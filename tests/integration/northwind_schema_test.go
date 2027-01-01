package integration

import (
	"context"
	"os"
	"path/filepath"
	"testing"

	sqliteadapter "nlda/internal/adapters/outbound/sqlite"
	"nlda/internal/utils"
)

func TestSchemaRepositoryNorthwind(t *testing.T) {
	ctx := context.Background()

	// Resolve Northwind database path from project root.
	dbPath := filepath.Join(
		"..",
		"..",
		"Go",
		"NLDA",
		"data",
		"northwind.db",
	)

	absolutePath, err := filepath.Abs(dbPath)
	if err != nil {
		t.Fatalf("resolve database path: %v", err)
	}

	t.Log("Northwind database:", absolutePath)

	// Ensure the database exists.
	if _, err := os.Stat(absolutePath); err != nil {
		t.Fatalf("Northwind database unavailable: %v", err)
	}

	// Open database in read-only mode.
	db, err := sqliteadapter.Open(ctx, absolutePath)
	if err != nil {
		t.Fatalf("open Northwind database: %v", err)
	}
	defer db.Close()

	t.Log("Northwind database opened successfully")

	databaseName, err := utils.GetDbNameFromPath(absolutePath)
	if err != nil {
		t.Fatalf("%v", err)
	}

	// Initialize repository.
	repository := sqliteadapter.NewSchemaRepository(db, databaseName)

	// Retrieve schema.
	schema, err := repository.GetSchema(ctx)
	if err != nil {
		t.Fatalf("get Northwind schema: %v", err)
	}

	if len(schema.Objects) == 0 {
		t.Fatal("Northwind database contains no tables or views")
	}

	var tableCount int
	var viewCount int
	var columnCount int
	var foreignKeyCount int

	t.Log("========== NORTHWIND DATABASE SCHEMA ==========")

	for _, object := range schema.Objects {
		switch object.Type {
		case "table":
			tableCount++
		case "view":
			viewCount++
		}

		columnCount += len(object.Columns)
		foreignKeyCount += len(object.ForeignKeys)

		t.Logf(
			"%s | Type: %s | Columns: %d | Foreign Keys: %d",
			object.Name,
			object.Type,
			len(object.Columns),
			len(object.ForeignKeys),
		)

		for _, column := range object.Columns {
			t.Logf(
				"    Column: %-25s Type: %-12s PK: %t",
				column.Name,
				column.DataType,
				column.IsPrimaryKey,
			)
		}

		for _, fk := range object.ForeignKeys {
			t.Logf(
				"    FK: %s -> %s.%s",
				fk.FromColumn,
				fk.ReferencedTable,
				fk.ToColumn,
			)
		}
	}

	t.Log("===============================================")
	t.Logf("Total objects:     %d", len(schema.Objects))
	t.Logf("Tables:            %d", tableCount)
	t.Logf("Views:             %d", viewCount)
	t.Logf("Columns:           %d", columnCount)
	t.Logf("Foreign keys:      %d", foreignKeyCount)

	if tableCount == 0 {
		t.Fatal("Northwind database contains no tables")
	}

	t.Log("Northwind schema discovery completed successfully")
}
