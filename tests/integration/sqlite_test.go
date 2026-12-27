package integration

import (
	"context"
	"database/sql"
	"path/filepath"
	"testing"

	sqliteadapter "nlda/internal/adapters/outbound/sqlite"

	_ "modernc.org/sqlite"
)

func TestSQLiteReadOnlyConnection(t *testing.T) {

	ctx := context.Background()

	dbPath := filepath.Join(t.TempDir(), "northwind_test.db")
	//t.Log("dbPath=", dbPath)

	// Create a temporary database.
	setupDB, err := sql.Open("sqlite", dbPath)
	if err != nil {
		t.Fatal(err)
	}

	_, err = setupDB.Exec(`
		CREATE TABLE test_customers (
			id INTEGER PRIMARY KEY,
			name TEXT NOT NULL
		)
	`)
	if err != nil {
		t.Fatal(err)
	}

	_, err = setupDB.Exec(`
		INSERT INTO test_customers (name)
		VALUES ('Test Customer')
	`)
	if err != nil {
		t.Fatal(err)
	}

	if err := setupDB.Close(); err != nil {
		t.Fatal(err)
	}

	// Open through our read-only adapter.
	db, err := sqliteadapter.Open(ctx, dbPath)
	if err != nil {
		t.Fatalf("expected successful connection: %v", err)
	}
	defer db.Close()

	// Verify SELECT works.
	var customerName string

	err = db.QueryRowContext(
		ctx,
		"SELECT name FROM test_customers WHERE id = ?",
		1,
	).Scan(&customerName)

	if err != nil {
		t.Fatalf("expected successful SELECT: %v", err)
	}

	if customerName != "Test Customer" {
		t.Fatalf("unexpected customer name: %s", customerName)
	}

	// Verify INSERT is rejected.
	_, err = db.ExecContext(
		ctx,
		"INSERT INTO test_customers (name) VALUES (?)",
		"Another Customer",
	)

	if err == nil {
		t.Fatal("expected INSERT to fail in read-only mode")
	}
}
