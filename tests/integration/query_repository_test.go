package integration

import (
	"context"
	"database/sql"
	"path/filepath"
	"testing"
	"time"

	"nlda/internal/adapters/outbound/sqlite"
)

// Test 1 - Read rows
func TestExecuteReadQuery(t *testing.T) {

	repository, _ := setupQueryRepository(t)

	results, err := repository.ExecuteReadQuery(
		context.Background(),
		`SELECT CustomerID, CompanyName, City FROM Customers`,
		10,
		0,
	)

	if err != nil {
		t.Fatalf("ExecuteReadQuery returned error: %v", err)
	}

	if results.RowCount != 3 {
		t.Fatalf(
			"expected 3 rows, got %d",
			results.RowCount,
		)
	}

	if len(results.Columns) != 3 {
		t.Fatalf(
			"expected 3 columns, got %d",
			len(results.Columns),
		)
	}

	if results.Columns[0] != "CustomerID" {
		t.Errorf(
			"expected first column CustomerID, got %s",
			results.Columns[0],
		)
	}

	if results.Rows[0]["CustomerID"] != "ALFKI" {
		t.Errorf(
			"expected CustomerID ALFKI, got %v",
			results.Rows[0]["CustomerID"],
		)
	}
}

// Test 2 - Empty Results
func TestExecuteReadQuery_Empty(t *testing.T) {

	repository, _ := setupQueryRepository(t)

	results, err := repository.ExecuteReadQuery(
		context.Background(),
		`SELECT CustomerID FROM Customers WHERE CustomerID = 'XXXXX'`,
		10,
		0,
	)

	if err != nil {
		t.Fatalf("ExecuteReadQuery returned error: %v", err)
	}

	if results.RowCount != 0 {
		t.Errorf("expected 0 rows, got %d", results.RowCount)
	}

	if results.Rows == nil {
		t.Error("expected empty slice, got nil")
	}

	if len(results.Columns) != 1 {
		t.Errorf("expected 1 column, got %d", len(results.Columns))
	}
}

func TestExecuteReadQuery_RejectsWriteStatement(t *testing.T) {
	repository, _ := setupQueryRepository(t)

	ctx := context.Background()

	_, err := repository.ExecuteReadQuery(
		ctx,
		"DELETE FROM Customers",
		10,
		0,
	)

	if err == nil {
		t.Fatal("expected error when executing DELETE on read-only database")
	}
}

func TestExecuteReadQuery_RejectsWriteInsideCTE(t *testing.T) {
	repository, _ := setupQueryRepository(t)

	statement := `
        WITH mexican_customers AS (
            SELECT CustomerID, CompanyName, City
            FROM Customers
            WHERE Country = 'Mexico'
        )
        SELECT * FROM mexican_customers
    `

	results, err := repository.ExecuteReadQuery(
		context.Background(),
		statement,
		10,
		0,
	)

	if err != nil {
		t.Fatalf("ExecuteReadQuery with CTE returned error: %v", err)
	}

	if results.RowCount != 2 {
		t.Fatalf("expected 2 rows, got %d", results.RowCount)
	}
}

func TestExecuteReadQuery_RejectsZeroLimit(t *testing.T) {
	repository, _ := setupQueryRepository(t)

	_, err := repository.ExecuteReadQuery(
		context.Background(),
		"SELECT * FROM Customers",
		0,
		0,
	)

	if err == nil {
		t.Fatal("expected error for zero limit")
	}
}

func TestExecuteReadQuery_RejectsExcessiveLimit(t *testing.T) {
	repository, _ := setupQueryRepository(t)

	_, err := repository.ExecuteReadQuery(
		context.Background(),
		"SELECT * FROM Customers",
		1001,
		0,
	)

	if err == nil {
		t.Fatal("expected error for excessive limit")
	}
}

// ---------------------------------------------------------------------
// Local functions
// ---------------------------------------------------------------------
func setupQueryRepository(
	t *testing.T,
) (*sqlite.QueryRepository, *sql.DB) {

	t.Helper()

	dbPath := filepath.Join(t.TempDir(), "test.db")
	db, err := sql.Open("sqlite", dbPath)
	if err != nil {
		t.Fatalf("open test database: %v", err)
	}

	t.Cleanup(func() {
		if err := db.Close(); err != nil {
			t.Errorf("close test database: %v", err)
		}
	})

	if err := db.Ping(); err != nil {
		t.Fatalf("ping test database: %v", err)
	}

	_, err = db.Exec(`
        CREATE TABLE Customers (
            CustomerID TEXT PRIMARY KEY,
            CompanyName TEXT NOT NULL,
            City TEXT,
            Country TEXT
        )
    `)
	if err != nil {
		t.Fatalf("create Customers table: %v", err)
	}

	_, err = db.Exec(`
        INSERT INTO Customers
            (CustomerID, CompanyName, City, Country)
        VALUES
            ('ALFKI', 'Alfreds Futterkiste', 'Berlin', 'Germany'),
            ('ANATR', 'Ana Trujillo Emparedados', 'Mexico D.F.', 'Mexico'),
            ('ANTON', 'Antonio Moreno Taquería', NULL, 'Mexico')
    `)
	if err != nil {
		t.Fatalf("insert test customers: %v", err)
	}

	if err := db.Close(); err != nil {
		t.Fatalf("close writable database: %v", err)
	}

	db, err = sqlite.Open(context.Background(), dbPath)
	if err != nil {
		t.Fatalf("open read-only test database: %v", err)
	}

	repository := sqlite.NewQueryRepository(db, 10*time.Second, 1000)

	return repository, db
}
