package nl2sql

import (
	"context"
	"errors"
	"strings"
	"testing"

	"nlda/internal/domain"
)

type mockSchemaReader struct {
	schema *domain.DatabaseSchema
	err    error
}

func (m *mockSchemaReader) GetDatabaseSchema(
	ctx context.Context,
) (*domain.DatabaseSchema, error) {
	return m.schema, m.err
}

func TestSchemaContextService_GetContext(t *testing.T) {
	defaultValue := "0"

	schema := &domain.DatabaseSchema{
		Name: "Northwind",
		Type: "SQLite",
		Objects: []domain.DatabaseObject{
			{
				Name: "Orders",
				Type: "table",
				Columns: []domain.Column{
					{
						Position: 2,
						Name:     "CustomerID",
						DataType: "TEXT",
					},
					{
						Position:     1,
						Name:         "OrderID",
						DataType:     "INTEGER",
						IsPrimaryKey: true,
					},
				},
				ForeignKeys: []domain.ForeignKey{
					{
						FromColumn:      "CustomerID",
						ReferencedTable: "Customers",
						ToColumn:        "CustomerID",
					},
				},
			},
			{
				Name: "Customers",
				Type: "table",
				Columns: []domain.Column{
					{
						Position:     1,
						Name:         "CustomerID",
						DataType:     "TEXT",
						IsPrimaryKey: true,
						NotNull:      true,
					},
					{
						Position:     2,
						Name:         "CompanyName",
						DataType:     "TEXT",
						NotNull:      true,
						DefaultValue: &defaultValue,
					},
				},
			},
			{
				Name: "Invoices",
				Type: "view",
				Columns: []domain.Column{
					{
						Position: 1,
						Name:     "CustomerID",
						DataType: "TEXT",
					},
				},
			},
		},
	}

	reader := &mockSchemaReader{
		schema: schema,
	}

	service := NewSchemaContextService(reader)

	result, err := service.GetContext(context.Background())

	if err != nil {
		t.Fatalf("expected no error, got: %v", err)
	}

	expectedContent := []string{
		"DATABASE: Northwind",
		"DATABASE TYPE: SQLite",
		"TABLE: Customers",
		"TABLE: Orders",
		"VIEW: Invoices",
		"OrderID (INTEGER, PRIMARY KEY)",
		"CustomerID (TEXT, PRIMARY KEY, NOT NULL)",
		"CompanyName (TEXT, NOT NULL, DEFAULT 0)",
		"Orders.CustomerID -> Customers.CustomerID",
	}

	for _, expected := range expectedContent {
		if !strings.Contains(result, expected) {
			t.Errorf(
				"expected context to contain %q",
				expected,
			)
		}
	}

	// Verify that columns are written in their defined order.
	ordersPosition := strings.Index(result, "TABLE: Orders")

	if ordersPosition == -1 {
		t.Fatal("Orders table was not found")
	}

	ordersContext := result[ordersPosition:]

	orderIDPosition := strings.Index(ordersContext, "OrderID")
	customerIDPosition := strings.Index(ordersContext, "CustomerID")

	if orderIDPosition == -1 || customerIDPosition == -1 {
		t.Fatal("expected columns were not found in Orders")
	}

	if orderIDPosition > customerIDPosition {
		t.Error("columns are not in the expected position order")
	}
}

func TestSchemaContextService_GetContext_SchemaError(t *testing.T) {
	reader := &mockSchemaReader{
		err: errors.New("database connection failed"),
	}

	service := NewSchemaContextService(reader)

	_, err := service.GetContext(context.Background())

	if err == nil {
		t.Fatal("expected error, got nil")
	}
}

func TestSchemaContextService_GetContext_NilSchema(t *testing.T) {
	reader := &mockSchemaReader{
		schema: nil,
	}

	service := NewSchemaContextService(reader)

	_, err := service.GetContext(context.Background())

	if err == nil {
		t.Fatal("expected error for nil schema")
	}
}

func TestSchemaContextService_GetContext_EmptySchema(t *testing.T) {
	reader := &mockSchemaReader{
		schema: &domain.DatabaseSchema{
			Name:    "northwind",
			Type:    "SQLite",
			Objects: []domain.DatabaseObject{},
		},
	}

	service := NewSchemaContextService(reader)

	_, err := service.GetContext(context.Background())

	if err == nil {
		t.Fatal("expected error for empty schema")
	}
}
