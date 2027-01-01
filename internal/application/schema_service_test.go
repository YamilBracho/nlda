package application

import (
	"context"
	"errors"
	"nlda/internal/domain"
	"testing"
)

// Fake repository for unit testing.
type fakeSchemaRepository struct {
	schema *domain.DatabaseSchema
	err    error
}

func (f *fakeSchemaRepository) GetSchema(
	ctx context.Context,
) (*domain.DatabaseSchema, error) {
	if f.err != nil {
		return nil, f.err
	}

	return f.schema, nil
}

func newTestSchema() *domain.DatabaseSchema {
	return &domain.DatabaseSchema{
		Name: "northwind",
		Type: "SQLite",
		Objects: []domain.DatabaseObject{
			{
				Name: "Customers",
				Type: "table",
				Columns: []domain.Column{
					{Name: "CustomerID", DataType: "TEXT"},
					{Name: "CompanyName", DataType: "TEXT"},
				},
			},
			{
				Name: "Orders",
				Type: "table",
			},
			{
				Name: "CustomerOrders",
				Type: "view",
			},
		},
	}
}

func TestGetDatabaseSchema(t *testing.T) {
	repository := &fakeSchemaRepository{
		schema: newTestSchema(),
	}

	service := NewSchemaService(repository)

	schema, err := service.GetDatabaseSchema(context.Background())

	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if len(schema.Objects) != 3 {
		t.Errorf("expected 3 objects, got %d", len(schema.Objects))
	}
}

func TestGetTables(t *testing.T) {
	repository := &fakeSchemaRepository{
		schema: newTestSchema(),
	}

	service := NewSchemaService(repository)

	tables, err := service.GetTables(context.Background())

	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if len(tables) != 2 {
		t.Fatalf("expected 2 tables, got %d", len(tables))
	}

	for _, table := range tables {
		if table.Type != "table" {
			t.Errorf("expected table type, got %s", table.Type)
		}
	}
}

func TestGetViews(t *testing.T) {
	repository := &fakeSchemaRepository{
		schema: newTestSchema(),
	}

	service := NewSchemaService(repository)

	views, err := service.GetViews(context.Background())

	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if len(views) != 1 {
		t.Fatalf("expected 1 view, got %d", len(views))
	}

	if views[0].Name != "CustomerOrders" {
		t.Errorf("unexpected view name: %s", views[0].Name)
	}
}

func TestGetTableDetails(t *testing.T) {
	repository := &fakeSchemaRepository{
		schema: newTestSchema(),
	}

	service := NewSchemaService(repository)

	table, err := service.GetTableDetails(
		context.Background(),
		"customers",
	)

	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if table.Name != "Customers" {
		t.Errorf("expected Customers, got %s", table.Name)
	}

	if len(table.Columns) != 2 {
		t.Errorf("expected 2 columns, got %d", len(table.Columns))
	}
}

func TestGetTableDetailsNotFound(t *testing.T) {
	repository := &fakeSchemaRepository{
		schema: newTestSchema(),
	}

	service := NewSchemaService(repository)

	_, err := service.GetTableDetails(
		context.Background(),
		"UnknownTable",
	)

	if err == nil {
		t.Fatal("expected error for unknown table")
	}
}

func TestGetTableDetailsEmptyName(t *testing.T) {
	repository := &fakeSchemaRepository{
		schema: newTestSchema(),
	}

	service := NewSchemaService(repository)

	_, err := service.GetTableDetails(
		context.Background(),
		"   ",
	)

	if err == nil {
		t.Fatal("expected error for empty table name")
	}
}

func TestSchemaRepositoryError(t *testing.T) {
	expectedErr := errors.New("database unavailable")

	repository := &fakeSchemaRepository{
		err: expectedErr,
	}

	service := NewSchemaService(repository)

	_, err := service.GetDatabaseSchema(context.Background())

	if !errors.Is(err, expectedErr) {
		t.Errorf("expected wrapped repository error, got %v", err)
	}
}
