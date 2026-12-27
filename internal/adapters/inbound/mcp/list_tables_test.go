package mcp

import (
	"context"
	"errors"
	"nlda/internal/domain"
	"strings"
	"testing"
)

type mockTableLister struct {
	objects []domain.DatabaseObject
	err     error
}

func (m *mockTableLister) GetTables(
	ctx context.Context,
) ([]domain.DatabaseObject, error) {
	return m.objects, m.err
}

func TestListTablesHandler_Handle(t *testing.T) {

	t.Run("should return table names", func(t *testing.T) {

		service := &mockTableLister{
			objects: []domain.DatabaseObject{
				{Name: "Customers", Type: "table"},
				{Name: "Employees", Type: "table"},
				{Name: "Orders", Type: "table"},
			},
		}

		handler := NewListTablesHandler(service)

		_, output, err := handler.Handle(
			context.Background(),
			nil,
			struct{}{},
		)

		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}

		if len(output.Tables) != 3 {
			t.Fatalf("expected 3 tables, got %d",
				len(output.Tables))
		}

		if output.Tables[0] != "Customers" {
			t.Errorf("expected Customers, got %s",
				output.Tables[0])
		}
	})

	t.Run("should return error when service fails", func(t *testing.T) {

		service := &mockTableLister{
			err: errors.New("database error"),
		}

		handler := NewListTablesHandler(service)

		_, _, err := handler.Handle(
			context.Background(),
			nil,
			struct{}{},
		)

		if err == nil {
			t.Fatal("expected an error, got nil")
		}

		if !strings.Contains(err.Error(), "database error") {
			t.Errorf("unexpected error: %v", err)
		}
	})

	t.Run("should return empty list when no tables exist", func(t *testing.T) {

		service := &mockTableLister{
			objects: []domain.DatabaseObject{},
		}

		handler := NewListTablesHandler(service)

		_, output, err := handler.Handle(
			context.Background(),
			nil,
			struct{}{},
		)

		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}

		if len(output.Tables) != 0 {
			t.Errorf("expected empty list, got %d tables",
				len(output.Tables))
		}
	})
}
