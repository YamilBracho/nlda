package mcp

import (
	"context"
	"errors"
	"testing"

	"nlda/internal/domain"

	sdk "github.com/modelcontextprotocol/go-sdk/mcp"
)

type mockTableDetailReader struct {
	table      *domain.DatabaseObject
	err        error
	calledWith string
}

func (m *mockTableDetailReader) GetTableDetails(
	_ context.Context,
	tableName string,
) (*domain.DatabaseObject, error) {
	m.calledWith = tableName
	return m.table, m.err
}

func TestGetTableDetailsHandler(t *testing.T) {
	tests := []struct {
		name        string
		input       GetTableDetailsInput
		mockTable   *domain.DatabaseObject
		mockError   error
		wantError   bool
		wantColumns int
		wantFKs     int
	}{
		{
			name: "table found",
			input: GetTableDetailsInput{
				TableName: "Orders",
			},
			mockTable: &domain.DatabaseObject{
				Name: "Orders",
				Type: "table",
				Columns: []domain.Column{
					{Name: "OrderID", DataType: "INTEGER"},
					{Name: "CustomerID", DataType: "INTEGER"},
				},
				ForeignKeys: []domain.ForeignKey{
					{
						ReferencedTable: "Customers",
						FromColumn:      "CustomerID",
						ToColumn:        "CustomerID",
					},
				},
			},
			wantColumns: 2,
			wantFKs:     1,
		},
		{
			name: "table not found",
			input: GetTableDetailsInput{
				TableName: "Unknown",
			},
			mockError: errors.New(`table "Unknown" not found`),
			wantError: true,
		},
		{
			name: "service error",
			input: GetTableDetailsInput{
				TableName: "Orders",
			},
			mockError: errors.New("database connection error"),
			wantError: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			mock := &mockTableDetailReader{
				table: tt.mockTable,
				err:   tt.mockError,
			}

			handler := NewGetTableDetailsHandler(mock)

			_, output, err := handler.Handle(
				context.Background(),
				&sdk.CallToolRequest{},
				tt.input,
			)

			if (err != nil) != tt.wantError {
				t.Fatalf("unexpected error: %v", err)
			}

			if tt.wantError {
				return
			}

			if output.Table.Name != tt.mockTable.Name {
				t.Errorf(
					"expected table %q, got %q",
					tt.mockTable.Name,
					output.Table.Name,
				)
			}

			if len(output.Table.Columns) != tt.wantColumns {
				t.Errorf(
					"expected %d columns, got %d",
					tt.wantColumns,
					len(output.Table.Columns),
				)
			}

			if len(output.Table.ForeignKeys) != tt.wantFKs {
				t.Errorf(
					"expected %d foreign keys, got %d",
					tt.wantFKs,
					len(output.Table.ForeignKeys),
				)
			}

			if mock.calledWith != tt.input.TableName {
				t.Errorf(
					"expected service called with %q, got %q",
					tt.input.TableName,
					mock.calledWith,
				)
			}
		})
	}
}
