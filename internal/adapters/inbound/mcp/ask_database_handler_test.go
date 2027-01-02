package mcp

import (
	"context"
	"testing"

	"nlda/internal/application/nl2sql"
	domquery "nlda/internal/domain/query"
)

type mockNaturalLanguageQueryService struct {
	result *nl2sql.NaturalLanguageResult
	err    error

	receivedQuestion string
	receivedLimit    int
	receivedOffset   int
}

func (m *mockNaturalLanguageQueryService) Ask(
	ctx context.Context,
	question string,
	limit int,
	offset int,
) (*nl2sql.NaturalLanguageResult, error) {

	m.receivedQuestion = question
	m.receivedLimit = limit
	m.receivedOffset = offset

	return m.result, m.err
}

func TestAskDatabaseHandler_HasMore(t *testing.T) {
	mock := &mockNaturalLanguageQueryService{
		result: &nl2sql.NaturalLanguageResult{
			Question:    "List customers",
			SQL:         "SELECT * FROM Customers",
			Explanation: "Returns customers",
			QueryResults: &domquery.QueryResults{
				RowCount: 3,
				Columns:  []string{"CustomerID"},
				Rows: []map[string]any{
					{"CustomerID": "ALFKI"},
					{"CustomerID": "ANATR"},
					{"CustomerID": "ANTON"},
				},
				HasMore: true,
			},
		},
	}

	handler := NewAskDatabaseHandler(mock, 10)

	_, result, err := handler.Handle(
		context.Background(),
		nil,
		AskDatabaseInput{
			Question: "  List customers  ",
			Limit:    3,
		},
	)

	if err != nil {
		t.Fatalf("Handle() error = %v", err)
	}

	if result.QueryResults == nil {
		t.Fatal("expected QueryResults, got nil")
	}

	if !result.QueryResults.HasMore {
		t.Error("expected QueryResults.HasMore to be true")
	}

	if result.QueryResults.RowCount != 3 {
		t.Errorf(
			"RowCount = %d, want 3",
			result.QueryResults.RowCount,
		)
	}

	if mock.receivedQuestion != "List customers" {
		t.Errorf(
			"receivedQuestion = %q, want %q",
			mock.receivedQuestion,
			"List customers",
		)
	}

	if mock.receivedLimit != 3 {
		t.Errorf("receivedLimit = %d, want 3", mock.receivedLimit)
	}
}

func TestAskDatabaseHandler_PaginationMetadata(t *testing.T) {
	mock := &mockNaturalLanguageQueryService{
		result: &nl2sql.NaturalLanguageResult{
			Question: "List customers",
			SQL:      "SELECT * FROM Customers ORDER BY CustomerID",
			QueryResults: &domquery.QueryResults{
				RowCount: 2,
				Columns:  []string{"CustomerID"},
				Rows: []map[string]any{
					{"CustomerID": "BERGS"},
					{"CustomerID": "BLAUS"},
				},
				HasMore: true,
				Limit:   2,
				Offset:  5,
			},
		},
	}

	handler := NewAskDatabaseHandler(mock, 10)

	_, result, err := handler.Handle(
		context.Background(),
		nil,
		AskDatabaseInput{
			Question: "List customers",
			Limit:    2,
			Offset:   5,
		},
	)

	if err != nil {
		t.Fatalf("Handle() error = %v", err)
	}

	if mock.receivedOffset != 5 {
		t.Errorf("receivedOffset = %d, want 5", mock.receivedOffset)
	}

	if mock.receivedLimit != 2 {
		t.Errorf("receivedLimit = %d, want 2", mock.receivedLimit)
	}

	if result.QueryResults == nil {
		t.Fatal("expected QueryResults, got nil")
	}

	if result.QueryResults.Limit != 2 {
		t.Errorf("Limit = %d, want 2", result.QueryResults.Limit)
	}

	if result.QueryResults.Offset != 5 {
		t.Errorf("Offset = %d, want 5", result.QueryResults.Offset)
	}

	if !result.QueryResults.HasMore {
		t.Error("expected HasMore to be true")
	}
}

func TestAskDatabaseHandler_LastPage(t *testing.T) {
	mock := &mockNaturalLanguageQueryService{
		result: &nl2sql.NaturalLanguageResult{
			Question: "List customers",
			QueryResults: &domquery.QueryResults{
				RowCount: 1,
				Columns:  []string{"CustomerID"},
				Rows: []map[string]any{
					{"CustomerID": "WOLZA"},
				},
				HasMore: false,
				Limit:   5,
				Offset:  10,
			},
		},
	}

	handler := NewAskDatabaseHandler(mock, 10)

	_, result, err := handler.Handle(
		context.Background(),
		nil,
		AskDatabaseInput{
			Question: "List customers",
			Limit:    5,
			Offset:   10,
		},
	)

	if err != nil {
		t.Fatalf("Handle() error = %v", err)
	}

	if result.QueryResults == nil {
		t.Fatal("expected QueryResults, got nil")
	}

	if result.QueryResults.RowCount != 1 {
		t.Errorf("RowCount = %d, want 1", result.QueryResults.RowCount)
	}

	if result.QueryResults.HasMore {
		t.Error("expected HasMore to be false")
	}

	if result.QueryResults.Limit != 5 {
		t.Errorf("Limit = %d, want 5", result.QueryResults.Limit)
	}

	if result.QueryResults.Offset != 10 {
		t.Errorf("Offset = %d, want 10", result.QueryResults.Offset)
	}

	if mock.receivedOffset != 10 {
		t.Errorf("receivedOffset = %d, want 10", mock.receivedOffset)
	}
}

func TestAskDatabaseHandler_NegativeOffset(t *testing.T) {
	mock := &mockNaturalLanguageQueryService{}

	handler := NewAskDatabaseHandler(mock, 10)

	_, _, err := handler.Handle(
		context.Background(),
		nil,
		AskDatabaseInput{
			Question: "List customers",
			Limit:    5,
			Offset:   -1,
		},
	)

	if err == nil {
		t.Fatal("expected error for negative offset")
	}

	if mock.receivedQuestion != "" {
		t.Error("service should not be called")
	}
}
