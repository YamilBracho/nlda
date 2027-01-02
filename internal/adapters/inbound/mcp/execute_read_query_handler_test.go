package mcp

import (
	"context"
	"testing"

	domquery "nlda/internal/domain/query"
)

type mockReadQueryExecutor struct {
	results *domquery.QueryResults
	err     error

	receivedStatement string
	receivedLimit     int
	receivedOffset    int
}

func (m *mockReadQueryExecutor) ExecuteReadQuery(
	ctx context.Context,
	statement string,
	limit int,
	offset int,
) (*domquery.QueryResults, error) {

	m.receivedStatement = statement
	m.receivedLimit = limit
	m.receivedOffset = offset

	return m.results, m.err
}

func TestExecuteReadQueryHandler_HasMore(t *testing.T) {
	mock := &mockReadQueryExecutor{
		results: &domquery.QueryResults{
			RowCount: 3,
			Columns:  []string{"id", "name"},
			Rows: []map[string]any{
				{"id": 1, "name": "Item 1"},
				{"id": 2, "name": "Item 2"},
				{"id": 3, "name": "Item 3"},
			},
			HasMore: true,
		},
	}

	handler := NewExecuteReadQueryHandler(mock, 10)

	_, result, err := handler.Handle(
		context.Background(),
		nil,
		ExecuteReadQueryInput{
			Statement: "SELECT id, name FROM test_items",
			Limit:     3,
		},
	)

	if err != nil {
		t.Fatalf("Handle() error = %v", err)
	}

	if !result.HasMore {
		t.Error("expected HasMore to be true")
	}

	if result.RowCount != 3 {
		t.Errorf("RowCount = %d, want 3", result.RowCount)
	}

	if mock.receivedLimit != 3 {
		t.Errorf("receivedLimit = %d, want 3", mock.receivedLimit)
	}

	if mock.receivedOffset != 0 {
		t.Errorf("receivedOffset = %d, want 0", mock.receivedOffset)
	}

	if mock.receivedStatement != "SELECT id, name FROM test_items" {
		t.Errorf("unexpected statement: %s", mock.receivedStatement)
	}
}

func TestExecuteReadQueryHandler_Offset(t *testing.T) {
	mock := &mockReadQueryExecutor{
		results: &domquery.QueryResults{
			RowCount: 2,
			Columns:  []string{"id"},
			Rows: []map[string]any{
				{"id": 3},
				{"id": 4},
			},
			HasMore: true,
			Limit:   2,
			Offset:  2,
		},
	}

	handler := NewExecuteReadQueryHandler(mock, 10)

	_, result, err := handler.Handle(
		context.Background(),
		nil,
		ExecuteReadQueryInput{
			Statement: "SELECT id FROM test_items ORDER BY id",
			Limit:     2,
			Offset:    2,
		},
	)

	if err != nil {
		t.Fatalf("Handle() error = %v", err)
	}

	if mock.receivedOffset != 2 {
		t.Errorf("receivedOffset = %d, want 2", mock.receivedOffset)
	}

	if result.Offset != 2 {
		t.Errorf("result.Offset = %d, want 2", result.Offset)
	}
}

func TestExecuteReadQueryHandler_NegativeOffset(t *testing.T) {
	mock := &mockReadQueryExecutor{}

	handler := NewExecuteReadQueryHandler(mock, 10)

	_, _, err := handler.Handle(
		context.Background(),
		nil,
		ExecuteReadQueryInput{
			Statement: "SELECT * FROM test_items",
			Limit:     5,
			Offset:    -1,
		},
	)

	if err == nil {
		t.Fatal("expected error for negative offset")
	}

	if mock.receivedStatement != "" {
		t.Fatal("service should not be called")
	}
}

func TestExecuteReadQueryHandler_PaginationMetadata(t *testing.T) {
	mock := &mockReadQueryExecutor{
		results: &domquery.QueryResults{
			RowCount: 2,
			Columns:  []string{"id"},
			Rows: []map[string]any{
				{"id": 6},
				{"id": 7},
			},
			HasMore: true,
			Limit:   2,
			Offset:  5,
		},
	}

	handler := NewExecuteReadQueryHandler(mock, 10)

	_, result, err := handler.Handle(
		context.Background(),
		nil,
		ExecuteReadQueryInput{
			Statement: "SELECT id FROM test_items ORDER BY id",
			Limit:     2,
			Offset:    5,
		},
	)

	if err != nil {
		t.Fatalf("Handle() error = %v", err)
	}

	if result.RowCount != 2 {
		t.Errorf("RowCount = %d, want 2", result.RowCount)
	}

	if result.Limit != 2 {
		t.Errorf("Limit = %d, want 2", result.Limit)
	}

	if result.Offset != 5 {
		t.Errorf("Offset = %d, want 5", result.Offset)
	}

	if !result.HasMore {
		t.Error("expected HasMore to be true")
	}

	if mock.receivedLimit != 2 {
		t.Errorf("receivedLimit = %d, want 2", mock.receivedLimit)
	}

	if mock.receivedOffset != 5 {
		t.Errorf("receivedOffset = %d, want 5", mock.receivedOffset)
	}
}

func TestExecuteReadQueryHandler_LastPage(t *testing.T) {
	mock := &mockReadQueryExecutor{
		results: &domquery.QueryResults{
			RowCount: 1,
			Columns:  []string{"id"},
			Rows: []map[string]any{
				{"id": 11},
			},
			HasMore: false,
			Limit:   5,
			Offset:  10,
		},
	}

	handler := NewExecuteReadQueryHandler(mock, 10)

	_, result, err := handler.Handle(
		context.Background(),
		nil,
		ExecuteReadQueryInput{
			Statement: "SELECT id FROM test_items ORDER BY id",
			Limit:     5,
			Offset:    10,
		},
	)

	if err != nil {
		t.Fatalf("Handle() error = %v", err)
	}

	if result.RowCount != 1 {
		t.Errorf("RowCount = %d, want 1", result.RowCount)
	}

	if result.HasMore {
		t.Error("expected HasMore to be false")
	}

	if result.Limit != 5 {
		t.Errorf("Limit = %d, want 5", result.Limit)
	}

	if result.Offset != 10 {
		t.Errorf("Offset = %d, want 10", result.Offset)
	}
}
