package integration

import (
	"context"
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
			Explanation: "Retrieves the first five customers.",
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
	question := "List the first 5 customers"

	result, err := naturalLanguageService.Ask(
		ctx,
		question,
		5,
	)
	if err != nil {
		t.Fatalf("execute natural language request: %v", err)
	}

	// --------------------------------------------------------
	// 6. Validate the result.
	// --------------------------------------------------------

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

	if result.QueryResults == nil {
		t.Fatal("expected query results, got nil")
	}

	// Verify that the LLM provider was called.
	if mockLLM.calls != 1 {
		t.Errorf(
			"unexpected LLM calls: got %d, want 1",
			mockLLM.calls,
		)
	}

	// Verify that the schema context was provided to the LLM.
	if !strings.Contains(mockLLM.request.Prompt, "DATABASE:") {
		t.Error("expected prompt to contain database schema")
	}

	if !strings.Contains(mockLLM.request.Prompt, "Customers") {
		t.Error("expected prompt to contain Customers")
	}

	if !strings.Contains(mockLLM.request.Prompt, "List the first 5 customers") {
		t.Error("expected prompt to contain the user question")
	}

	if !strings.Contains(mockLLM.request.Prompt, "SQLite") {
		t.Error("expected prompt to contain the SQL dialect")
	}

	// Verify the generated SQL was executed against Northwind.
	queryResults := result.QueryResults

	if queryResults.RowCount != 5 {
		t.Errorf(
			"unexpected row count: got %d, want 5",
			queryResults.RowCount,
		)
	}

	if len(queryResults.Rows) != 5 {
		t.Errorf(
			"unexpected number of rows: got %d, want 5",
			len(queryResults.Rows),
		)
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

	// Verify that returned rows contain actual customer data.
	for i, row := range queryResults.Rows {
		if row["CustomerID"] == nil {
			t.Errorf("row %d has an empty CustomerID", i)
		}

		if row["CompanyName"] == nil {
			t.Errorf("row %d has an empty CompanyName", i)
		}
	}
}
