package application

import (
	"context"
	"errors"
	"reflect"
	"testing"

	"nlda/internal/domain"
)

// Mock implementation of databaseSchemaReader.
type mockDatabaseSchemaReader struct {
	schema *domain.DatabaseSchema
	err    error
}

func (m *mockDatabaseSchemaReader) GetDatabaseSchema(
	ctx context.Context,
) (*domain.DatabaseSchema, error) {
	if m.err != nil {
		return nil, m.err
	}

	return m.schema, nil
}

func newTestDatabaseSchema() *domain.DatabaseSchema {
	return &domain.DatabaseSchema{
		Name: "northwind",
		Type: "SQLite",
		Objects: []domain.DatabaseObject{
			{
				Name: "Customers",
				Type: "table",
			},
			{
				Name: "Orders",
				Type: "table",
				ForeignKeys: []domain.ForeignKey{
					{
						ID:              0,
						Sequence:        0,
						ReferencedTable: "Customers",
						FromColumn:      "CustomerID",
						ToColumn:        "CustomerID",
						OnUpdate:        "NO ACTION",
						OnDelete:        "NO ACTION",
					},
				},
			},
			{
				Name: "OrderDetails",
				Type: "table",
				ForeignKeys: []domain.ForeignKey{
					{
						ID:              0,
						Sequence:        0,
						ReferencedTable: "Orders",
						FromColumn:      "OrderID",
						ToColumn:        "OrderID",
						OnUpdate:        "NO ACTION",
						OnDelete:        "NO ACTION",
					},
				},
			},
			{
				Name: "Products",
				Type: "table",
			},
			{
				Name: "CustomerSummary",
				Type: "view",
			},
		},
	}
}

func TestGetTableRelationships(t *testing.T) {
	tests := []struct {
		name          string
		tableName     string
		expected      []TableRelationship
		expectedError bool
	}{
		{
			name:      "outgoing relationships",
			tableName: "OrderDetails",
			expected: []TableRelationship{
				{
					SourceTable:  "OrderDetails",
					TargetTable:  "Orders",
					SourceColumn: "OrderID",
					TargetColumn: "OrderID",
					Direction:    "outgoing",
					OnUpdate:     "NO ACTION",
					OnDelete:     "NO ACTION",
				},
			},
		},
		{
			name:      "incoming relationships",
			tableName: "Customers",
			expected: []TableRelationship{
				{
					SourceTable:  "Orders",
					TargetTable:  "Customers",
					SourceColumn: "CustomerID",
					TargetColumn: "CustomerID",
					Direction:    "incoming",
					OnUpdate:     "NO ACTION",
					OnDelete:     "NO ACTION",
				},
			},
		},
		{
			name:      "incoming and outgoing relationships",
			tableName: "Orders",
			expected: []TableRelationship{
				{
					SourceTable:  "Orders",
					TargetTable:  "Customers",
					SourceColumn: "CustomerID",
					TargetColumn: "CustomerID",
					Direction:    "outgoing",
					OnUpdate:     "NO ACTION",
					OnDelete:     "NO ACTION",
				},
				{
					SourceTable:  "OrderDetails",
					TargetTable:  "Orders",
					SourceColumn: "OrderID",
					TargetColumn: "OrderID",
					Direction:    "incoming",
					OnUpdate:     "NO ACTION",
					OnDelete:     "NO ACTION",
				},
			},
		},
		{
			name:      "table without relationships",
			tableName: "Products",
			expected:  []TableRelationship{},
		},
		{
			name:          "table does not exist",
			tableName:     "UnknownTable",
			expectedError: true,
		},
		{
			name:          "empty table name",
			tableName:     "",
			expectedError: true,
		},
		{
			name:          "view is not a table",
			tableName:     "CustomerSummary",
			expectedError: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			reader := &mockDatabaseSchemaReader{
				schema: newTestDatabaseSchema(),
			}

			service := NewRelationshipService(reader)

			got, err := service.GetTableRelationships(
				context.Background(),
				tt.tableName,
			)

			if tt.expectedError {
				if err == nil {
					t.Fatal("expected an error, got nil")
				}
				return
			}

			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}

			if !reflect.DeepEqual(got, tt.expected) {
				t.Errorf(
					"unexpected relationships:\n got: %#v\nwant: %#v",
					got,
					tt.expected,
				)
			}
		})
	}
}

func TestGetTableRelationshipsSchemaError(t *testing.T) {
	expectedErr := errors.New("database unavailable")

	reader := &mockDatabaseSchemaReader{
		err: expectedErr,
	}

	service := NewRelationshipService(reader)

	_, err := service.GetTableRelationships(
		context.Background(),
		"Customers",
	)

	if err == nil {
		t.Fatal("expected an error, got nil")
	}

	if !errors.Is(err, expectedErr) {
		t.Errorf("expected wrapped error %v, got %v", expectedErr, err)
	}
}

func TestGetTableRelationshipsNilSchema(t *testing.T) {
	reader := &mockDatabaseSchemaReader{
		schema: nil,
	}

	service := NewRelationshipService(reader)

	_, err := service.GetTableRelationships(
		context.Background(),
		"Customers",
	)

	if err == nil {
		t.Fatal("expected an error for nil schema, got nil")
	}
}
