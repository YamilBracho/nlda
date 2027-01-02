// ----------------------------------------------------------------
// NaturalLanguageService
// Coordinate the NL2SQL process.
//
// Yamil Bracho
// Dic,28, 2026
// ----------------------------------------------------------------

package nl2sql

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"nlda/internal/utils"
	"os"
	"strings"
)

type SemanticValidator interface {
	Validate(
		ctx context.Context,
		question string,
		schemaContext string,
	) error
}

type NaturalLanguageService struct {
	llmProvider           LLMProvider
	schemaContextProvider SchemaContextProvider
	queryExecutor         ReadQueryExecutor
	promptBuilder         *SQLPromptBuilder
	semanticValidator     SemanticValidator
}

// ----------------------------------------------------------------
// Constructor
// ----------------------------------------------------------------
func NewNaturalLanguageService(
	llmProvider LLMProvider,
	schemaContextProvider SchemaContextProvider,
	promptBuilder *SQLPromptBuilder,
	queryExecutor ReadQueryExecutor,
	semanticValidator SemanticValidator,
) *NaturalLanguageService {

	return &NaturalLanguageService{
		llmProvider:           llmProvider,
		schemaContextProvider: schemaContextProvider,
		queryExecutor:         queryExecutor,
		promptBuilder:         promptBuilder,
		semanticValidator:     semanticValidator,
	}
}

// ----------------------------------------------------------------
// Process question
// ----------------------------------------------------------------
func (s *NaturalLanguageService) Ask(
	ctx context.Context,
	question string,
	limit int,
	offset int,
) (*NaturalLanguageResult, error) {

	question = strings.TrimSpace(question)

	if question == "" {
		return nil, ErrEmptyQuestion
	}

	if offset < 0 {
		return nil, fmt.Errorf("offset cannot be negative")
	}

	// 1. Obtain database schema context.
	schemaContext, err := s.schemaContextProvider.GetContext(ctx)
	if err != nil {
		return nil, fmt.Errorf("get schema context: %w", err)
	}

	if strings.TrimSpace(schemaContext) == "" {
		return nil, ErrEmptySchemaContext
	}

	if s.semanticValidator != nil {

		err := s.semanticValidator.Validate(
			ctx,
			question,
			schemaContext,
		)

		if err != nil {
			var unavailable *BusinessMetricUnavailableError

			if errors.As(err, &unavailable) {
				return &NaturalLanguageResult{
					Question:     question,
					SQL:          "",
					Explanation:  unavailable.Explanation,
					QueryResults: nil,
				}, nil
			}

			return nil, fmt.Errorf("validate business metric: %w", err)
		}
	}

	// 2. Generate SQL using the LLM.
	prompt := s.promptBuilder.Build(SQLPromptInput{
		Question:      question,
		SchemaContext: schemaContext,
	})
	/////////////////////////////////////////////////////////////////
	if err := os.WriteFile(
		"C:\\Users\\Yamil\\Documents\\_prog\\Go\\NLDA\\prompt.txt",
		[]byte(prompt),
		0644,
	); err != nil {
		return nil, fmt.Errorf("write debug prompt: %w", err)
	}

	////////////////////////////////////////////////////////////////

	// 3. Generate SQL using the LLM.
	request := GenerateSQLRequest{
		Prompt: prompt,
	}

	generated, err := s.llmProvider.GenerateSQL(ctx, request)
	if err != nil {
		return nil, fmt.Errorf("generate SQL: %w", err)
	}

	statement := strings.TrimSpace(generated.SQL)

	if statement == "" {
		return nil, ErrEmptyGeneratedSQL
	}

	// 4. Execute the generated SQL through QueryService.

	if err := utils.AppendLine("C:\\Users\\Yamil\\Documents\\_prog\\Go\\NLDA\\salida.txt", statement); err != nil {
		return nil, fmt.Errorf("get schema context: %w", err)
	}

	queryResults, err := s.queryExecutor.ExecuteReadQuery(
		ctx,
		statement,
		limit,
		offset,
	)
	if err != nil {
		return nil, fmt.Errorf("execute generated SQL: %w", err)
	}

	//////////////////////////////////////////////////////////////////////

	result := NaturalLanguageResult{
		Question:     question,
		SQL:          statement,
		Explanation:  generated.Explanation,
		QueryResults: queryResults,
	}
	raw, _ := json.Marshal(result)

	if err := utils.AppendLine("C:\\Users\\Yamil\\Documents\\_prog\\Go\\NLDA\\salida.txt", string(raw)); err != nil {
		return nil, fmt.Errorf("get schema context: %w", err)
	}

	//////////////////////////////////////////////////////////////////////

	// 5. Return the complete result.
	return &NaturalLanguageResult{
		Question:     question,
		SQL:          statement,
		Explanation:  generated.Explanation,
		QueryResults: queryResults,
	}, nil
}
