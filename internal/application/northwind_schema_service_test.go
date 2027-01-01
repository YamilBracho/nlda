package application

import (
	"context"
	"os"
	"path/filepath"

	sqliteadapter "nlda/internal/adapters/outbound/sqlite"
	"nlda/internal/utils"

	"testing"
)

func TestGetDatabaseSchemaNorthWind(t *testing.T) {
	repository := createNorthwindRepository(t)
	service := NewSchemaService(repository)

	schema, err := service.GetDatabaseSchema(context.Background())
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if len(schema.Objects) != 30 {
		t.Errorf("expected 30 objects, got %d", len(schema.Objects))
	}

	t.Logf("Discovered %d database objects", len(schema.Objects))
}

func TestGetTablesNorthWind(t *testing.T) {
	repository := createNorthwindRepository(t)
	service := NewSchemaService(repository)

	tables, err := service.GetTables(context.Background())
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if len(tables) != 13 {
		t.Fatalf("expected 13 tables, got %d", len(tables))
	}

	for _, table := range tables {
		t.Logf("Table: %s", table.Name)
	}
}

func TestGetViewsNorthWind(t *testing.T) {
	repository := createNorthwindRepository(t)
	service := NewSchemaService(repository)

	views, err := service.GetViews(context.Background())
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if len(views) != 17 {
		t.Fatalf("expected 17 view, got %d", len(views))
	}

	for _, view := range views {
		t.Logf("View: %s", view.Name)
	}

}

func TestGetTableDetailsNorthWind(t *testing.T) {
	repository := createNorthwindRepository(t)
	service := NewSchemaService(repository)

	table, err := service.GetTableDetails(
		context.Background(),
		"customers",
	)

	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if table.Name != "Customers" {
		t.Errorf("expected Customers, got %s", table.Name)
	}

	if len(table.Columns) != 11 {
		t.Errorf("expected 11columns, got %d", len(table.Columns))
	}

	t.Logf(
		"%s: %d columns, %d foreign keys",
		table.Name,
		len(table.Columns),
		len(table.ForeignKeys),
	)
}

func TestGetTableDetailsNotFoundNorthWind(t *testing.T) {
	repository := createNorthwindRepository(t)
	service := NewSchemaService(repository)

	_, err := service.GetTableDetails(context.Background(), "UnknownTable")

	if err == nil {
		t.Fatal("expected error for unknown table")
	}

	t.Logf("Expected error received: %v", err)
}

func TestGetTableDetailsEmptyNameNorthWind(t *testing.T) {
	repository := createNorthwindRepository(t)
	service := NewSchemaService(repository)

	_, err := service.GetTableDetails(context.Background(), "   ")
	if err == nil {
		t.Fatal("expected error for empty table name")
	}
}

// Creates a repository using the real Northwind database.
func createNorthwindRepository(t *testing.T) SchemaRepository {
	t.Helper()

	ctx := context.Background()

	// Resolve Northwind database path from project root.
	dbPath := filepath.Join(
		"..",
		"..",
		"data",
		"northwind.db",
	)

	absolutePath, err := filepath.Abs(dbPath)
	if err != nil {
		t.Fatalf("resolve database path: %v", err)
	}

	// Ensure the database exists.
	if _, err := os.Stat(absolutePath); err != nil {
		t.Fatalf("Northwind database unavailable: %v", err)
	}

	// Open database in read-only mode.
	db, err := sqliteadapter.Open(ctx, absolutePath)
	if err != nil {
		t.Fatalf("open Northwind database: %v", err)
	}

	databaseName, err := utils.GetDbNameFromPath(absolutePath)
	if err != nil {
		t.Fatalf("%v", err)
	}

	// Close the database when the test finishes.
	t.Cleanup(func() {
		if err := db.Close(); err != nil {
			t.Errorf("close database: %v", err)
		}
	})

	return sqliteadapter.NewSchemaRepository(db, databaseName)

}
