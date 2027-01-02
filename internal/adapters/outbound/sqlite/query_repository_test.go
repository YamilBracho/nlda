package sqlite

import (
	"context"
	"database/sql"
	"errors"
	"strings"
	"testing"
	"time"

	_ "modernc.org/sqlite"
)

func newTestQueryRepository(t *testing.T, maxRows int) (*QueryRepository, *sql.DB) {
	t.Helper()

	db, err := sql.Open("sqlite", ":memory:")
	if err != nil {
		t.Fatalf("open in-memory database: %v", err)
	}

	// Keep one connection because :memory: databases are connection-specific.
	db.SetMaxOpenConns(1)

	t.Cleanup(func() {
		if err := db.Close(); err != nil {
			t.Errorf("close database: %v", err)
		}
	})

	_, err = db.Exec(`
		CREATE TABLE test_items (
			id INTEGER PRIMARY KEY,
			name TEXT NOT NULL
		)
	`)
	if err != nil {
		t.Fatalf("create test table: %v", err)
	}

	_, err = db.Exec(`
		INSERT INTO test_items (id, name)
		VALUES
			(1, 'Alpha'),
			(2, 'Beta'),
			(3, 'Gamma'),
			(4, 'Delta'),
			(5, 'Epsilon')
	`)
	if err != nil {
		t.Fatalf("insert test data: %v", err)
	}

	repository := NewQueryRepository(
		db,
		5*time.Second,
		maxRows,
	)

	return repository, db
}

// ----------------------------------------------------------------
// ExecuteReadQuery tests
// ----------------------------------------------------------------

func TestQueryRepository_ExecuteReadQuery_InvalidLimit(t *testing.T) {
	repository, _ := newTestQueryRepository(t, 10)

	tests := []struct {
		name  string
		limit int
	}{
		{
			name:  "zero limit",
			limit: 0,
		},
		{
			name:  "negative limit",
			limit: -1,
		},
		{
			name:  "limit exceeds maximum",
			limit: 11,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result, err := repository.ExecuteReadQuery(
				context.Background(),
				"SELECT id, name FROM test_items",
				tt.limit,
				0,
			)

			if err == nil {
				t.Fatal("expected error, got nil")
			}

			if result != nil {
				t.Errorf("expected nil result, got %+v", result)
			}
		})
	}
}

func TestQueryRepository_ExecuteReadQuery_ValidQuery(t *testing.T) {
	repository, _ := newTestQueryRepository(t, 10)

	result, err := repository.ExecuteReadQuery(
		context.Background(),
		"SELECT id, name FROM test_items ORDER BY id",
		5,
		0,
	)
	if err != nil {
		t.Fatalf("execute query: %v", err)
	}

	if result.RowCount != 5 {
		t.Fatalf("expected 5 rows, got %d", result.RowCount)
	}

	if len(result.Columns) != 2 {
		t.Fatalf("expected 2 columns, got %d", len(result.Columns))
	}

	expectedColumns := []string{"id", "name"}

	for i, expected := range expectedColumns {
		if result.Columns[i] != expected {
			t.Errorf(
				"column %d: expected %q, got %q",
				i,
				expected,
				result.Columns[i],
			)
		}
	}

	if len(result.Rows) != 5 {
		t.Fatalf("expected 5 result rows, got %d", len(result.Rows))
	}

	firstRow := result.Rows[0]

	if firstRow["id"] != int64(1) {
		t.Errorf("expected first id to be 1, got %v", firstRow["id"])
	}

	if firstRow["name"] != "Alpha" {
		t.Errorf("expected first name to be Alpha, got %v", firstRow["name"])
	}
}

func TestQueryRepository_ExecuteReadQuery_RespectsLimit(t *testing.T) {
	repository, _ := newTestQueryRepository(t, 10)

	result, err := repository.ExecuteReadQuery(
		context.Background(),
		"SELECT id, name FROM test_items ORDER BY id",
		2,
		0,
	)
	if err != nil {
		t.Fatalf("execute query: %v", err)
	}

	if result.RowCount != 2 {
		t.Errorf("expected 2 rows, got %d", result.RowCount)
	}

	if len(result.Rows) != 2 {
		t.Errorf("expected 2 result rows, got %d", len(result.Rows))
	}
}

func TestQueryRepository_ExecuteReadQuery_EmptyResult(t *testing.T) {
	repository, _ := newTestQueryRepository(t, 10)

	result, err := repository.ExecuteReadQuery(
		context.Background(),
		"SELECT id, name FROM test_items WHERE id < 0",
		5,
		0,
	)
	if err != nil {
		t.Fatalf("execute query: %v", err)
	}

	if result.RowCount != 0 {
		t.Errorf("expected 0 rows, got %d", result.RowCount)
	}

	if len(result.Rows) != 0 {
		t.Errorf("expected empty rows, got %d", len(result.Rows))
	}

	if len(result.Columns) != 2 {
		t.Errorf("expected 2 columns, got %d", len(result.Columns))
	}
}

func TestQueryRepository_ExecuteReadQuery_InvalidSQL(t *testing.T) {
	repository, db := newTestQueryRepository(t, 10)

	// INSERT must be rejected before reaching SQLite.
	result, err := repository.ExecuteReadQuery(
		context.Background(),
		"INSERT INTO test_items (id, name) VALUES (6, 'Forbidden')",
		5,
		0,
	)

	if err == nil {
		t.Fatal("expected SQL validation error, got nil")
	}

	if result != nil {
		t.Errorf("expected nil result, got %+v", result)
	}

	if !strings.Contains(err.Error(), "validate SQL query") {
		t.Errorf("expected validation error, got: %v", err)
	}

	// Verify that the rejected statement did not modify the database.
	var count int

	err = db.QueryRow(
		"SELECT COUNT(*) FROM test_items",
	).Scan(&count)
	if err != nil {
		t.Fatalf("count test rows: %v", err)
	}

	if count != 5 {
		t.Errorf("expected 5 rows after rejected INSERT, got %d", count)
	}
}

func TestQueryRepository_ExecuteReadQuery_DatabaseError(t *testing.T) {
	repository, _ := newTestQueryRepository(t, 10)

	result, err := repository.ExecuteReadQuery(
		context.Background(),
		"SELECT * FROM nonexistent_table",
		5,
		0,
	)

	if err == nil {
		t.Fatal("expected database execution error, got nil")
	}

	if result != nil {
		t.Errorf("expected nil result, got %+v", result)
	}

	if !strings.Contains(err.Error(), "execute read query") {
		t.Errorf("expected execution error, got: %v", err)
	}
}

func TestQueryRepository_ExecuteReadQuery_CanceledContext(t *testing.T) {
	repository, _ := newTestQueryRepository(t, 10)

	ctx, cancel := context.WithCancel(context.Background())
	cancel()

	result, err := repository.ExecuteReadQuery(
		ctx,
		"SELECT id, name FROM test_items",
		5,
		0,
	)

	if err == nil {
		t.Fatal("expected context cancellation error, got nil")
	}

	if !errors.Is(err, context.Canceled) {
		t.Errorf("expected context.Canceled, got: %v", err)
	}

	if result != nil {
		t.Errorf("expected nil result, got %+v", result)
	}
}

func TestQueryRepository_ExecuteReadQuery_HasMore(t *testing.T) {
	tests := []struct {
		name          string
		limit         int
		expectedCount int
		expectedMore  bool
	}{
		{
			name:          "fewer rows than limit",
			limit:         10,
			expectedCount: 5,
			expectedMore:  false,
		},
		{
			name:          "exactly limit rows",
			limit:         5,
			expectedCount: 5,
			expectedMore:  false,
		},
		{
			name:          "more rows than limit",
			limit:         3,
			expectedCount: 3,
			expectedMore:  true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			repo, db := newTestQueryRepository(t, 10)
			defer db.Close()
			results, err := repo.ExecuteReadQuery(
				context.Background(),
				"SELECT id, name FROM test_items ORDER BY id",
				tt.limit,
				0,
			)

			if err != nil {
				t.Fatalf("ExecuteReadQuery() error = %v", err)
			}

			if results.RowCount != tt.expectedCount {
				t.Errorf(
					"RowCount = %d, want %d",
					results.RowCount,
					tt.expectedCount,
				)
			}

			if results.HasMore != tt.expectedMore {
				t.Errorf(
					"HasMore = %v, want %v",
					results.HasMore,
					tt.expectedMore,
				)
			}

			if len(results.Rows) != tt.expectedCount {
				t.Errorf(
					"len(Rows) = %d, want %d",
					len(results.Rows),
					tt.expectedCount,
				)
			}
		})
	}
}

func TestQueryRepository_ExecuteReadQuery_Pagination(t *testing.T) {
	repo, db := newTestQueryRepository(t, 10)
	defer db.Close()

	statement := "SELECT id, name FROM test_items ORDER BY id"

	tests := []struct {
		name        string
		offset      int
		wantIDs     []int
		wantHasMore bool
	}{
		{
			name:        "first page",
			offset:      0,
			wantIDs:     []int{1, 2},
			wantHasMore: true,
		},
		{
			name:        "second page",
			offset:      2,
			wantIDs:     []int{3, 4},
			wantHasMore: true,
		},
		{
			name:        "last page",
			offset:      4,
			wantIDs:     []int{5},
			wantHasMore: false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			results, err := repo.ExecuteReadQuery(
				context.Background(),
				statement,
				2,
				tt.offset,
			)
			if err != nil {
				t.Fatalf("ExecuteReadQuery() error = %v", err)
			}

			if results.RowCount != len(tt.wantIDs) {
				t.Fatalf(
					"RowCount = %d, want %d",
					results.RowCount,
					len(tt.wantIDs),
				)
			}

			if results.HasMore != tt.wantHasMore {
				t.Errorf(
					"HasMore = %v, want %v",
					results.HasMore,
					tt.wantHasMore,
				)
			}

			if results.Limit != 2 {
				t.Errorf("Limit = %d, want 2", results.Limit)
			}

			if results.Offset != tt.offset {
				t.Errorf(
					"Offset = %d, want %d",
					results.Offset,
					tt.offset,
				)
			}

			for i, wantID := range tt.wantIDs {
				gotID, ok := results.Rows[i]["id"].(int64)
				if !ok {
					t.Fatalf(
						"row %d: id has unexpected type %T",
						i,
						results.Rows[i]["id"],
					)
				}

				if gotID != int64(wantID) {
					t.Errorf(
						"row %d: id = %d, want %d",
						i,
						gotID,
						wantID,
					)
				}
			}
		})
	}
}
