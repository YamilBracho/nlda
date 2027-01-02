package nl2sql

import (
	"context"
	"errors"
	"strings"
	"testing"

	domquery "nlda/internal/domain/query"
)

// ------------------------------------------------------------
// Test doubles
// ------------------------------------------------------------

type mockLLMProvider struct {
	response GenerateSQLResponse
	err      error
	request  GenerateSQLRequest
	calls    int
}

type mockSchemaContextProvider struct {
	context string
	err     error
	calls   int
}

type mockReadQueryExecutor struct {
	results *domquery.QueryResults
	err     error
	calls   int
	sql     string
	limit   int
	offset  int
}

func (m *mockLLMProvider) GenerateSQL(
	ctx context.Context,
	request GenerateSQLRequest,
) (GenerateSQLResponse, error) {
	m.calls++
	m.request = request

	return m.response, m.err
}

func (m *mockSchemaContextProvider) GetContext(
	ctx context.Context,
) (string, error) {
	m.calls++

	return m.context, m.err
}

func (m *mockReadQueryExecutor) ExecuteReadQuery(
	ctx context.Context,
	statement string,
	limit int,
	offset int,
) (*domquery.QueryResults, error) {
	m.calls++
	m.sql = statement
	m.limit = limit
	m.offset = offset

	return m.results, m.err
}

// ------------------------------------------------------------
// Tests
// ------------------------------------------------------------

func TestNaturalLanguageService_Ask_Success(t *testing.T) {
	expectedResults := &domquery.QueryResults{
		RowCount: 1,
		Columns:  []string{"CustomerID", "CompanyName"},
		Rows: []map[string]any{
			{
				"CustomerID":  "ALFKI",
				"CompanyName": "Alfreds Futterkiste",
			},
		},
	}

	llm := &mockLLMProvider{
		response: GenerateSQLResponse{
			SQL:         "  SELECT * FROM Customers LIMIT 10;  ",
			Explanation: "Returns the first 10 customers.",
		},
	}

	schema := &mockSchemaContextProvider{
		context: "DATABASE: Northwind\nTABLE: Customers",
	}

	executor := &mockReadQueryExecutor{
		results: expectedResults,
	}

	promptBuilder := NewSQLPromptBuilder("SQLite", NewNorthwindBusinessGlossary())

	service := NewNaturalLanguageService(
		llm,
		schema,
		promptBuilder,
		executor,
		nil,
	)

	result, err := service.Ask(
		context.Background(),
		"  Show me the first 10 customers  ",
		10,
		20,
	)

	if err != nil {
		t.Fatalf("expected no error, got: %v", err)
	}

	if result == nil {
		t.Fatal("expected a result, got nil")
	}

	// Verify returned data.
	if result.Question != "Show me the first 10 customers" {
		t.Errorf("unexpected question: %q", result.Question)
	}

	if result.SQL != "SELECT * FROM Customers LIMIT 10;" {
		t.Errorf("unexpected SQL: %q", result.SQL)
	}

	if result.Explanation != "Returns the first 10 customers." {
		t.Errorf("unexpected explanation: %q", result.Explanation)
	}

	if result.QueryResults != expectedResults {
		t.Error("expected the original query results")
	}

	// Verify schema context was requested.
	if schema.calls != 1 {
		t.Errorf("expected 1 schema call, got %d", schema.calls)
	}

	// Verify the LLM received the question and schema context.
	if llm.calls != 1 {
		t.Errorf("expected 1 LLM call, got %d", llm.calls)
	}

	// Verify the complete prompt received by the LLM.
	if !strings.Contains(
		llm.request.Prompt,
		"Show me the first 10 customers",
	) {
		t.Error("prompt does not contain the user question")
	}

	if !strings.Contains(
		llm.request.Prompt,
		schema.context,
	) {
		t.Error("prompt does not contain the schema context")
	}

	if !strings.Contains(
		llm.request.Prompt,
		"SQLite",
	) {
		t.Error("prompt does not contain the SQL dialect")
	}

	if strings.TrimSpace(llm.request.Prompt) == "" {
		t.Error("expected a non-empty prompt")
	}

	// Verify generated SQL was sent to the executor.
	if executor.calls != 1 {
		t.Errorf("expected 1 executor call, got %d", executor.calls)
	}

	if executor.sql != result.SQL {
		t.Errorf("unexpected executed SQL: %q", executor.sql)
	}

	if executor.limit != 10 {
		t.Errorf("expected limit 10, got %d", executor.limit)
	}

	if executor.offset != 20 {
		t.Errorf("expected offset 20, got %d", executor.offset)
	}

}

func TestNaturalLanguageService_Ask_EmptyQuestion(t *testing.T) {
	llm := &mockLLMProvider{}
	schema := &mockSchemaContextProvider{}
	executor := &mockReadQueryExecutor{}

	promptBuilder := NewSQLPromptBuilder("SQLite", NewNorthwindBusinessGlossary())

	service := NewNaturalLanguageService(
		llm,
		schema,
		promptBuilder,
		executor,
		nil)

	result, err := service.Ask(
		context.Background(),
		"   ",
		10,
		0,
	)

	if !errors.Is(err, ErrEmptyQuestion) {
		t.Fatalf("expected ErrEmptyQuestion, got: %v", err)
	}

	if result != nil {
		t.Error("expected nil result")
	}

	if schema.calls != 0 || llm.calls != 0 || executor.calls != 0 {
		t.Error("no dependencies should be called for an empty question")
	}
}

func TestNaturalLanguageService_Ask_NegativeOffset(t *testing.T) {
	llm := &mockLLMProvider{}

	schema := &mockSchemaContextProvider{
		context: "DATABASE: Northwind",
	}

	executor := &mockReadQueryExecutor{}

	promptBuilder := NewSQLPromptBuilder(
		"SQLite",
		NewNorthwindBusinessGlossary(),
	)

	service := NewNaturalLanguageService(
		llm,
		schema,
		promptBuilder,
		executor,
		nil,
	)

	result, err := service.Ask(
		context.Background(),
		"Show customers",
		10,
		-1,
	)

	if err == nil {
		t.Fatal("expected error for negative offset")
	}

	if result != nil {
		t.Error("expected nil result")
	}

	if schema.calls != 0 || llm.calls != 0 || executor.calls != 0 {
		t.Error("no dependencies should be called for negative offset")
	}
}

func TestNaturalLanguageService_Ask_SchemaError(t *testing.T) {
	expectedErr := errors.New("schema unavailable")

	llm := &mockLLMProvider{}
	schema := &mockSchemaContextProvider{
		err: expectedErr,
	}
	executor := &mockReadQueryExecutor{}
	promptBuilder := NewSQLPromptBuilder("SQLite", NewNorthwindBusinessGlossary())

	service := NewNaturalLanguageService(
		llm,
		schema,
		promptBuilder,
		executor,
		nil,
	)

	result, err := service.Ask(
		context.Background(),
		"Show customers",
		10,
		0,
	)

	if !errors.Is(err, expectedErr) {
		t.Fatalf("expected schema error, got: %v", err)
	}

	if result != nil {
		t.Error("expected nil result")
	}

	if llm.calls != 0 || executor.calls != 0 {
		t.Error("LLM and executor should not be called")
	}
}

func TestNaturalLanguageService_Ask_EmptySchemaContext(t *testing.T) {
	llm := &mockLLMProvider{}
	schema := &mockSchemaContextProvider{
		context: "   ",
	}
	executor := &mockReadQueryExecutor{}
	promptBuilder := NewSQLPromptBuilder("SQLite", NewNorthwindBusinessGlossary())

	service := NewNaturalLanguageService(llm, schema, promptBuilder, executor, nil)

	result, err := service.Ask(
		context.Background(),
		"Show customers",
		10,
		0,
	)

	if !errors.Is(err, ErrEmptySchemaContext) {
		t.Fatalf("expected ErrEmptySchemaContext, got: %v", err)
	}

	if result != nil {
		t.Error("expected nil result")
	}

	if llm.calls != 0 || executor.calls != 0 {
		t.Error("LLM and executor should not be called")
	}
}

func TestNaturalLanguageService_Ask_LLMError(t *testing.T) {
	expectedErr := errors.New("LLM provider unavailable")

	llm := &mockLLMProvider{
		err: expectedErr,
	}

	schema := &mockSchemaContextProvider{
		context: "DATABASE: Northwind",
	}

	executor := &mockReadQueryExecutor{}
	promptBuilder := NewSQLPromptBuilder("SQLite", NewNorthwindBusinessGlossary())

	service := NewNaturalLanguageService(llm, schema, promptBuilder, executor, nil)

	result, err := service.Ask(
		context.Background(),
		"Show customers",
		10,
		0,
	)

	if !errors.Is(err, expectedErr) {
		t.Fatalf("expected LLM error, got: %v", err)
	}

	if result != nil {
		t.Error("expected nil result")
	}

	if executor.calls != 0 {
		t.Error("executor should not be called")
	}
}

func TestNaturalLanguageService_Ask_EmptyGeneratedSQL(t *testing.T) {
	llm := &mockLLMProvider{
		response: GenerateSQLResponse{
			SQL: "   ",
		},
	}

	schema := &mockSchemaContextProvider{
		context: "DATABASE: Northwind",
	}

	executor := &mockReadQueryExecutor{}
	promptBuilder := NewSQLPromptBuilder("SQLite", NewNorthwindBusinessGlossary())

	service := NewNaturalLanguageService(llm, schema, promptBuilder, executor, nil)

	result, err := service.Ask(
		context.Background(),
		"Show customers",
		10,
		0,
	)

	if !errors.Is(err, ErrEmptyGeneratedSQL) {
		t.Fatalf("expected ErrEmptyGeneratedSQL, got: %v", err)
	}

	if result != nil {
		t.Error("expected nil result")
	}

	if executor.calls != 0 {
		t.Error("executor should not be called")
	}
}

func TestNaturalLanguageService_Ask_ExecutorError(t *testing.T) {
	expectedErr := errors.New("query execution failed")

	llm := &mockLLMProvider{
		response: GenerateSQLResponse{
			SQL:         "SELECT * FROM Customers",
			Explanation: "Returns customers.",
		},
	}

	schema := &mockSchemaContextProvider{
		context: "DATABASE: Northwind",
	}

	executor := &mockReadQueryExecutor{
		err: expectedErr,
	}

	promptBuilder := NewSQLPromptBuilder("SQLite", NewNorthwindBusinessGlossary())

	service := NewNaturalLanguageService(llm, schema, promptBuilder, executor, nil)

	result, err := service.Ask(
		context.Background(),
		"Show customers",
		10,
		0,
	)

	if !errors.Is(err, expectedErr) {
		t.Fatalf("expected executor error, got: %v", err)
	}

	if result != nil {
		t.Error("expected nil result")
	}
}

func TestNaturalLanguageService_Ask_BusinessMetricUnavailable(t *testing.T) {
	ctx := context.Background()

	llmProvider := &mockLLMProvider{}
	schemaProvider := &mockSchemaContextProvider{
		context: testNorthwindSchemaContext(),
	}
	queryExecutor := &mockReadQueryExecutor{}

	service := NewNaturalLanguageService(
		llmProvider,
		schemaProvider,
		NewSQLPromptBuilder("SQLite", nil),
		queryExecutor,
		NewBusinessMetricValidator(
			NewDefaultBusinessMetricCatalog(),
		),
	)

	result, err := service.Ask(
		ctx,
		"What are the top 5 customers by profit?",
		5,
		0,
	)

	if err != nil {
		t.Fatalf("expected no error, got %v", err)
	}

	if result == nil {
		t.Fatal("expected a result, got nil")
	}

	if result.SQL != "" {
		t.Errorf("expected empty SQL, got %q", result.SQL)
	}

	if result.QueryResults != nil {
		t.Errorf("expected nil query results, got %+v", result.QueryResults)
	}

	expectedExplanation := `Dependency "Product Cost" is unavailable: Required column Products.ProductCost is not available in the database schema.`
	if result.Explanation != expectedExplanation {
		t.Fatalf(
			"unexpected explanation: %q",
			result.Explanation,
		)
	}
	if llmProvider.calls != 0 {
		t.Errorf(
			"expected LLM provider not to be called, got %d calls",
			llmProvider.calls,
		)
	}

	if queryExecutor.calls != 0 {
		t.Errorf("expected query executor not to be called, got %d calls", queryExecutor.calls)
	}
}

func TestNaturalLanguageService_Ask_BusinessMetricAvailable(t *testing.T) {
	ctx := context.Background()

	llmProvider := &mockLLMProvider{
		response: GenerateSQLResponse{
			SQL:         "SELECT CompanyName FROM Customers LIMIT 5",
			Explanation: "Top customers by revenue.",
		},
	}

	schemaProvider := &mockSchemaContextProvider{
		context: testNorthwindSchemaContext(),
	}

	queryExecutor := &mockReadQueryExecutor{
		results: &domquery.QueryResults{},
	}

	service := NewNaturalLanguageService(
		llmProvider,
		schemaProvider,
		NewSQLPromptBuilder("SQLite", nil),
		queryExecutor,
		NewBusinessMetricValidator(
			NewDefaultBusinessMetricCatalog(),
		),
	)

	result, err := service.Ask(
		ctx,
		"What are the top 5 customers by revenue?",
		5,
		0,
	)

	if err != nil {
		t.Fatalf("expected no error, got %v", err)
	}

	if result == nil {
		t.Fatal("expected a result, got nil")
	}

	if result.SQL == "" {
		t.Error("expected generated SQL, got empty SQL")
	}

	if llmProvider.calls != 1 {
		t.Errorf("expected 1 LLM call, got %d", llmProvider.calls)
	}

	if queryExecutor.calls != 1 {
		t.Errorf("expected 1 query execution, got %d", queryExecutor.calls)
	}

	if queryExecutor.limit != 5 {
		t.Errorf("expected query limit 5, got %d", queryExecutor.limit)
	}
}
