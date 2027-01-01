package mcp

import (
	"context"
	"errors"
	"testing"

	"nlda/internal/application/nl2sql"
	domquery "nlda/internal/domain/query"
)

type mockNaturalLanguageService struct {
	result           *nl2sql.NaturalLanguageResult
	err              error
	called           bool
	receivedQuestion string
	receivedLimit    int
}

func (m *mockNaturalLanguageService) Ask(
	ctx context.Context,
	question string,
	limit int,
) (*nl2sql.NaturalLanguageResult, error) {
	m.called = true
	m.receivedQuestion = question
	m.receivedLimit = limit

	return m.result, m.err
}

func TestAskDatabaseHandler_Handle(t *testing.T) {
	queryResults := &domquery.QueryResults{}

	expectedResult := &nl2sql.NaturalLanguageResult{
		Question:     "List customers",
		SQL:          "SELECT CustomerID FROM Customers",
		Explanation:  "Returns customer identifiers.",
		QueryResults: queryResults,
	}

	tests := []struct {
		name          string
		input         AskDatabaseInput
		defaultLimit  int
		serviceResult *nl2sql.NaturalLanguageResult
		serviceError  error
		wantError     bool
		wantCall      bool
		wantQuestion  string
		wantLimit     int
	}{
		{
			name:          "valid question",
			input:         AskDatabaseInput{Question: "List customers", Limit: 10},
			defaultLimit:  15,
			serviceResult: expectedResult,
			wantCall:      true,
			wantQuestion:  "List customers",
			wantLimit:     10,
		},
		{
			name:         "empty question",
			input:        AskDatabaseInput{Question: "   ", Limit: 10},
			defaultLimit: 15,
			wantError:    true,
		},
		{
			name:          "question is trimmed",
			input:         AskDatabaseInput{Question: "  List customers  ", Limit: 10},
			defaultLimit:  15,
			serviceResult: expectedResult,
			wantCall:      true,
			wantQuestion:  "List customers",
			wantLimit:     10,
		},
		{
			name:          "zero limit uses default",
			input:         AskDatabaseInput{Question: "List customers"},
			defaultLimit:  20,
			serviceResult: expectedResult,
			wantCall:      true,
			wantQuestion:  "List customers",
			wantLimit:     20,
		},
		{
			name:         "negative limit",
			input:        AskDatabaseInput{Question: "List customers", Limit: -1},
			defaultLimit: 15,
			wantError:    true,
		},
		{
			name:         "invalid default limit",
			input:        AskDatabaseInput{Question: "List customers"},
			defaultLimit: 0,
			wantError:    true,
		},
		{
			name:         "service error",
			input:        AskDatabaseInput{Question: "List customers", Limit: 10},
			defaultLimit: 15,
			serviceError: errors.New("database unavailable"),
			wantError:    true,
			wantCall:     true,
			wantQuestion: "List customers",
			wantLimit:    10,
		},
		{
			name:         "nil service result",
			input:        AskDatabaseInput{Question: "List customers", Limit: 10},
			defaultLimit: 15,
			wantError:    true,
			wantCall:     true,
			wantQuestion: "List customers",
			wantLimit:    10,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			mockService := &mockNaturalLanguageService{
				result: expectedResult,
				err:    tt.serviceError,
			}

			if tt.name == "nil service result" {
				mockService.result = nil
			}

			if tt.serviceResult != nil {
				mockService.result = tt.serviceResult
			}

			handler := NewAskDatabaseHandler(
				mockService,
				tt.defaultLimit,
			)

			_, result, err := handler.Handle(
				context.Background(),
				nil,
				tt.input,
			)

			if (err != nil) != tt.wantError {
				t.Fatalf("unexpected error state: got %v, want error %v",
					err, tt.wantError)
			}

			if mockService.called != tt.wantCall {
				t.Fatalf("service called = %v, want %v",
					mockService.called, tt.wantCall)
			}

			if mockService.receivedQuestion != tt.wantQuestion {
				t.Errorf("question = %q, want %q",
					mockService.receivedQuestion, tt.wantQuestion)
			}

			if mockService.receivedLimit != tt.wantLimit {
				t.Errorf("limit = %d, want %d",
					mockService.receivedLimit, tt.wantLimit)
			}

			if err == nil && tt.serviceResult != nil {
				if result.Question != tt.serviceResult.Question {
					t.Errorf("question = %q, want %q",
						result.Question, tt.serviceResult.Question)
				}

				if result.SQL != tt.serviceResult.SQL {
					t.Errorf("SQL = %q, want %q",
						result.SQL, tt.serviceResult.SQL)
				}

				if result.Explanation != tt.serviceResult.Explanation {
					t.Errorf("explanation = %q, want %q",
						result.Explanation, tt.serviceResult.Explanation)
				}

				if result.QueryResults != tt.serviceResult.QueryResults {
					t.Error("query results pointer was not preserved")
				}
			}
		})
	}
}
