package integration

import (
	"context"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"nlda/internal/application/nl2sql"
	"nlda/internal/bootstrap"
)

// ------------------------------------------------------------
// MockLLMProvider
// Simulates the SQL generation performed by an LLM.
// ------------------------------------------------------------

type mockLLMProvider struct {
	response nl2sql.GenerateSQLResponse
	err      error
	request  nl2sql.GenerateSQLRequest
	calls    int
}

func (m *mockLLMProvider) GenerateSQL(
	ctx context.Context,
	request nl2sql.GenerateSQLRequest,
) (nl2sql.GenerateSQLResponse, error) {

	m.calls++
	m.request = request

	if err := ctx.Err(); err != nil {
		return nl2sql.GenerateSQLResponse{}, err
	}

	if m.err != nil {
		return nl2sql.GenerateSQLResponse{}, m.err
	}

	return m.response, nil
}

// ------------------------------------------------------------
// Integration test
// ------------------------------------------------------------

func TestNaturalLanguageService_Integration(t *testing.T) {

	// Set project root as working directory.
	projectRoot := filepath.Join("..", "..")

	if err := os.Chdir(projectRoot); err != nil {
		t.Fatalf("change working directory: %v", err)
	}

	// 1. Initialize the real NLDA container.
	ctx := context.Background()

	container, err := bootstrap.New(ctx)
	if err != nil {
		t.Fatalf("initialize NLDA container: %v", err)
	}
	defer func() {
		if err := container.Close(); err != nil {
			t.Errorf("close NLDA container: %v", err)
		}
	}()

	// 2. Configure the mock LLM provider.
	mockLLM := &mockLLMProvider{
		response: nl2sql.GenerateSQLResponse{
			SQL: `
				SELECT CustomerID, CompanyName
				FROM Customers
				ORDER BY CustomerID
			`,
			Explanation: "Retrieves customers ordered by CustomerID..",
		},
	}

	// 3. Create the real SchemaContextService.
	schemaContextService := nl2sql.NewSchemaContextService(
		container.SchemaService,
	)

	// 4. Create the real NaturalLanguageService.
	promptBuilder := nl2sql.NewSQLPromptBuilder("SQLite", nl2sql.NewNorthwindBusinessGlossary())

	naturalLanguageService := nl2sql.NewNaturalLanguageService(
		mockLLM,
		schemaContextService,
		promptBuilder,
		container.QueryService,
		nil,
	)

	// 5. Execute the natural language request.
	question := "List customers ordered by CustomerID"

	const pageSize = 5
	offsets := []int{0, 5, 10}

	seenCustomers := make(map[string]bool)

	for pageIndex, offset := range offsets {
		t.Run(fmt.Sprintf("page_%d", pageIndex+1), func(t *testing.T) {

			result, err := naturalLanguageService.Ask(
				ctx,
				question,
				pageSize,
				offset,
			)
			if err != nil {
				t.Fatalf("execute natural language request: %v", err)
			}

			if result == nil {
				t.Fatal("expected a result, got nil")
			}

			if result.Question != question {
				t.Errorf(
					"unexpected question: got %q, want %q",
					result.Question,
					question,
				)
			}

			if result.SQL == "" {
				t.Error("expected generated SQL, got empty SQL")
			}

			if result.Explanation != mockLLM.response.Explanation {
				t.Errorf(
					"unexpected explanation: got %q, want %q",
					result.Explanation,
					mockLLM.response.Explanation,
				)
			}

			queryResults := result.QueryResults

			if queryResults == nil {
				t.Fatal("expected query results, got nil")
			}

			if queryResults.RowCount != pageSize {
				t.Errorf(
					"unexpected row count: got %d, want %d",
					queryResults.RowCount,
					pageSize,
				)
			}

			if len(queryResults.Rows) != pageSize {
				t.Fatalf(
					"unexpected number of rows: got %d, want %d",
					len(queryResults.Rows),
					pageSize,
				)
			}

			if queryResults.Limit != pageSize {
				t.Errorf(
					"unexpected limit: got %d, want %d",
					queryResults.Limit,
					pageSize,
				)
			}

			if queryResults.Offset != offset {
				t.Errorf(
					"unexpected offset: got %d, want %d",
					queryResults.Offset,
					offset,
				)
			}

			// Northwind has more than 15 customers.
			if !queryResults.HasMore {
				t.Error("expected HasMore to be true")
			}

			expectedColumns := []string{
				"CustomerID",
				"CompanyName",
			}

			if len(queryResults.Columns) != len(expectedColumns) {
				t.Fatalf(
					"unexpected columns: got %v, want %v",
					queryResults.Columns,
					expectedColumns,
				)
			}

			for i, expected := range expectedColumns {
				if queryResults.Columns[i] != expected {
					t.Errorf(
						"unexpected column at position %d: got %q, want %q",
						i,
						queryResults.Columns[i],
						expected,
					)
				}
			}

			// Verify actual customer data and prevent duplicates
			// across consecutive pages.
			for rowIndex, row := range queryResults.Rows {
				if row["CustomerID"] == nil {
					t.Errorf("row %d has an empty CustomerID", rowIndex)
					continue
				}

				if row["CompanyName"] == nil {
					t.Errorf("row %d has an empty CompanyName", rowIndex)
					continue
				}

				customerID := fmt.Sprint(row["CustomerID"])

				if seenCustomers[customerID] {
					t.Errorf(
						"duplicate customer across pages: %s",
						customerID,
					)
				}

				seenCustomers[customerID] = true
			}
		})
	}

	// Verify that the LLM was called once per page.
	if mockLLM.calls != len(offsets) {
		t.Errorf(
			"unexpected LLM calls: got %d, want %d",
			mockLLM.calls,
			len(offsets),
		)
	}

	// Verify that the schema context was provided to the LLM.
	if !strings.Contains(mockLLM.request.Prompt, "DATABASE:") {
		t.Error("expected prompt to contain database schema")
	}

	if !strings.Contains(mockLLM.request.Prompt, "Customers") {
		t.Error("expected prompt to contain Customers")
	}

	if !strings.Contains(mockLLM.request.Prompt, question) {
		t.Error("expected prompt to contain the user question")
	}

	if !strings.Contains(mockLLM.request.Prompt, "SQLite") {
		t.Error("expected prompt to contain the SQL dialect")
	}

	if len(seenCustomers) != 15 {
		t.Errorf(
			"unexpected number of unique customers: got %d, want 15",
			len(seenCustomers),
		)
	}
}
