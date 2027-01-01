package nl2sql

import (
	"nlda/internal/utils"
	"strings"
	"testing"
)

func TestNewSQLPromptBuilder(t *testing.T) {
	builder := NewSQLPromptBuilder("  SQLite  ", NewNorthwindBusinessGlossary())

	if builder == nil {
		t.Fatal("expected builder, got nil")
	}

	if builder.dialect != "SQLite" {
		t.Errorf(
			"expected dialect SQLite, got %q",
			builder.dialect,
		)
	}
}

func TestSQLPromptBuilder_Build(t *testing.T) {
	builder := NewSQLPromptBuilder("SQLite", NewNorthwindBusinessGlossary())

	input := SQLPromptInput{
		Question: "Which customers are from Germany?",
		SchemaContext: `
TABLE Customers
- CustomerID
- CompanyName
- Country
`,
	}

	prompt := builder.Build(input)

	expectedContents := []string{
		"SQLite",
		"DATABASE SCHEMA",
		"TABLE Customers",
		"CustomerID",
		"CompanyName",
		"Country",
		"Which customers are from Germany?",
	}

	for _, expected := range expectedContents {
		if !strings.Contains(prompt, expected) {
			t.Errorf(
				"expected prompt to contain %q",
				expected,
			)
		}
	}
}

func TestSQLPromptBuilder_ReadOnlyInstructions(t *testing.T) {
	builder := NewSQLPromptBuilder("SQLite", NewNorthwindBusinessGlossary())

	prompt := builder.Build(SQLPromptInput{
		Question:      "List all customers",
		SchemaContext: "TABLE Customers",
	})

	expectedInstructions := []string{
		"read-only SQL queries only",
		"Only generate a single SQL statement",
		"Use SELECT or a read-only WITH query",
		"Do not generate INSERT, UPDATE, DELETE, DROP",
	}

	for _, expected := range expectedInstructions {
		if !strings.Contains(prompt, expected) {
			t.Errorf(
				"expected prompt to contain instruction %q",
				expected,
			)
		}
	}
}

func TestSQLPromptBuilder_SchemaRestrictions(t *testing.T) {
	builder := NewSQLPromptBuilder("SQLite", NewNorthwindBusinessGlossary())

	prompt := builder.Build(SQLPromptInput{
		Question:      "Show customer information",
		SchemaContext: "TABLE Customers",
	})

	expectedInstructions := []string{
		"only the tables, views and columns",
		"Do not invent table names, column names or relationships",
		"Use the declared foreign key relationships",
		"cannot be obtained",
		"instead of inventing a query",
	}

	for _, expected := range expectedInstructions {
		if !strings.Contains(prompt, expected) {
			t.Errorf(
				"expected prompt to contain %q",
				expected,
			)
		}
	}
}

func TestSQLPromptBuilder_ResponseRequirements(t *testing.T) {
	builder := NewSQLPromptBuilder("SQLite", NewNorthwindBusinessGlossary())

	prompt := builder.Build(SQLPromptInput{
		Question:      "List customers",
		SchemaContext: "TABLE Customers",
	})

	expectedContents := []string{
		"Explanation:",
		"SQL:",
		"Do not omit either section",
		"Leave the SQL section empty",
	}

	for _, expected := range expectedContents {
		if !utils.ContainsFold(prompt, expected) {
			//if !strings.Contains(prompt, expected) {
			t.Errorf(
				"expected prompt to contain %q",
				expected,
			)
		}
	}
}

func TestSQLPromptBuilder_EmptyInput(t *testing.T) {
	builder := NewSQLPromptBuilder("SQLite", NewNorthwindBusinessGlossary())

	prompt := builder.Build(SQLPromptInput{})

	if prompt == "" {
		t.Fatal("expected a non-empty prompt")
	}

	if !strings.Contains(prompt, "SQLite") {
		t.Error("expected prompt to contain the configured dialect")
	}

	if !strings.Contains(prompt, "USER QUESTION") {
		t.Error("expected prompt to contain the user question section")
	}
}

func TestSQLPromptBuilder_BusinessSemanticRules(t *testing.T) {
	builder := NewSQLPromptBuilder("SQLite", NewNorthwindBusinessGlossary())

	prompt := builder.Build(SQLPromptInput{
		Question: "Calculate total profit",
		SchemaContext: `
TABLE Order Details
- UnitPrice
- Quantity
- Discount
`,
	})

	expectedInstructions := []string{
		"Profit is not the same as revenue",
		"Profit requires both revenue and product cost",
		"UnitPrice must not be assumed to represent product",
		"Discount is not product cost",
		"Never reinterpret profit as revenue",
		"Never fabricate missing business information",
	}

	for _, expected := range expectedInstructions {
		if !utils.ContainsFold(prompt, expected) {
			t.Errorf(
				"expected prompt to contain %q",
				expected,
			)
		}
	}
}

func TestSQLPromptBuilder_IncludesBusinessGlossary(t *testing.T) {
	glossary := NewNorthwindBusinessGlossary()
	builder := NewSQLPromptBuilder("SQLite", glossary)

	prompt := builder.Build(SQLPromptInput{
		Question:      "List customers by profit",
		SchemaContext: "TABLE: Customers",
	})

	required := []string{
		"BUSINESS GLOSSARY",
		"PROFIT",
		"UnitPrice represents the selling price, not product cost.",
	}

	for _, expected := range required {
		if !strings.Contains(prompt, expected) {
			t.Errorf("prompt does not contain: %s", expected)
		}
	}
}
