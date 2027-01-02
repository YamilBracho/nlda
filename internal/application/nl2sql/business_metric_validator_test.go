package nl2sql

import (
	"context"
	"errors"
	"strings"
	"testing"
)

func TestBusinessMetricValidator_ProfitUnavailable(t *testing.T) {
	validator := NewBusinessMetricValidator(
		NewDefaultBusinessMetricCatalog(),
	)

	err := validator.Validate(
		context.Background(),
		"What are the top 5 customers by profit?",
		testNorthwindSchemaContext(),
	)

	var unavailable *BusinessMetricUnavailableError
	if !errors.As(err, &unavailable) {
		t.Fatalf("expected BusinessMetricUnavailableError, got %v", err)
	}

	if unavailable.Metric != "Profit" {
		t.Errorf("expected metric Profit, got %q", unavailable.Metric)
	}
}

func TestBusinessMetricValidator_GrossProfitUnavailable(t *testing.T) {
	validator := NewBusinessMetricValidator(
		NewDefaultBusinessMetricCatalog(),
	)

	err := validator.Validate(
		context.Background(),
		"What are the top 5 customers by gross profit?",
		testNorthwindSchemaContext(),
	)

	var unavailable *BusinessMetricUnavailableError
	if !errors.As(err, &unavailable) {
		t.Fatalf("expected BusinessMetricUnavailableError, got %v", err)
	}

	if unavailable.Metric != "Gross Profit" {
		t.Errorf("expected metric Gross Profit, got %q", unavailable.Metric)
	}
}

func TestBusinessMetricValidator_ProductCostUnavailable(t *testing.T) {
	validator := NewBusinessMetricValidator(
		NewDefaultBusinessMetricCatalog(),
	)

	err := validator.Validate(
		context.Background(),
		"What is the product cost of each product?",
		testNorthwindSchemaContext(),
	)

	var unavailable *BusinessMetricUnavailableError
	if !errors.As(err, &unavailable) {
		t.Fatalf("expected BusinessMetricUnavailableError, got %v", err)
	}

	if unavailable.Metric != "Product Cost" {
		t.Errorf("expected metric Product Cost, got %q", unavailable.Metric)
	}
}

func TestBusinessMetricValidator_RevenueAllowed(t *testing.T) {
	validator := NewBusinessMetricValidator(
		NewDefaultBusinessMetricCatalog(),
	)

	err := validator.Validate(
		context.Background(),
		"What are the top 5 customers by revenue?",
		testNorthwindSchemaContext(),
	)

	if err != nil {
		t.Fatalf("expected revenue to be allowed, got %v", err)
	}
}

func TestBusinessMetricValidator_TotalSalesAllowed(t *testing.T) {
	validator := NewBusinessMetricValidator(
		NewDefaultBusinessMetricCatalog(),
	)

	err := validator.Validate(
		context.Background(),
		"What are the top 5 products by total sales?",
		testNorthwindSchemaContext(),
	)

	if err != nil {
		t.Fatalf("expected total sales to be allowed, got %v", err)
	}
}

func TestBusinessMetricValidator_ShippingCostAllowed(t *testing.T) {
	validator := NewBusinessMetricValidator(
		NewDefaultBusinessMetricCatalog(),
	)

	err := validator.Validate(
		context.Background(),
		"What is the shipping cost of each order?",
		testNorthwindSchemaContext(),
	)

	if err != nil {
		t.Fatalf("expected shipping cost to be allowed, got %v", err)
	}
}

func TestBusinessMetricValidator_ContextCancelled(t *testing.T) {
	validator := NewBusinessMetricValidator(
		NewDefaultBusinessMetricCatalog(),
	)

	ctx, cancel := context.WithCancel(context.Background())
	cancel()

	err := validator.Validate(
		ctx,
		"What are the top 5 customers by profit?",
		testNorthwindSchemaContext(),
	)

	if !errors.Is(err, context.Canceled) {
		t.Fatalf("expected context.Canceled, got %v", err)
	}
}

func TestBusinessMetricValidator_EmptyQuestion(t *testing.T) {
	validator := NewBusinessMetricValidator(
		NewDefaultBusinessMetricCatalog(),
	)

	err := validator.Validate(
		context.Background(),
		"   ",
		testNorthwindSchemaContext(),
	)

	if err != nil {
		t.Fatalf("expected no error for empty question, got %v", err)
	}
}
func TestBusinessMetricValidator_ProductCostAvailable(t *testing.T) {
	validator := NewBusinessMetricValidator(
		NewDefaultBusinessMetricCatalog(),
	)

	schemaContext := strings.Replace(
		testNorthwindSchemaContext(),
		"  - UnitPrice (NUMERIC)",
		"  - UnitPrice (NUMERIC)\n  - ProductCost (NUMERIC)",
		1,
	)

	err := validator.Validate(
		context.Background(),
		"What are the top 5 customers by profit?",
		schemaContext,
	)

	if err != nil {
		t.Fatalf(
			"expected profit to be allowed when product cost exists, got %v",
			err,
		)
	}
}

func testNorthwindSchemaContext() string {
	return strings.Join([]string{
		"DATABASE: Northwind",
		"DATABASE TYPE: SQLite",
		"",
		"DATABASE OBJECTS",
		"================",
		"",
		"TABLE: Products",
		"  - ProductID (INTEGER, PRIMARY KEY)",
		"  - ProductName (TEXT)",
		"  - UnitPrice (NUMERIC)\n",
		"",
		"TABLE: Orders",
		"  - OrderID (INTEGER, PRIMARY KEY)",
		"  - CustomerID (TEXT)",
		"  - Freight (NUMERIC)",
		"",
		"TABLE: Order Details",
		"  - OrderID (INTEGER)",
		"  - ProductID (INTEGER)",
		"  - UnitPrice (NUMERIC)",
		"  - Quantity (INTEGER)",
		"  - Discount (REAL)",
	}, "\n")
}

func TestIdentifyRequestedMetrics(t *testing.T) {
	tests := []struct {
		name     string
		question string
		expected []string
	}{
		{
			name:     "profit",
			question: "What are the top 5 customers by profit?",
			expected: []string{"Profit"},
		},
		{
			name:     "product cost",
			question: "What is the product cost of each product?",
			expected: []string{"Product Cost"},
		},
		{
			name:     "shipping cost",
			question: "What is the shipping cost of each order?",
			expected: []string{"Shipping Cost"},
		},
		{
			name:     "revenue",
			question: "What are the top 5 customers by revenue?",
			expected: []string{"Revenue"},
		},
		{
			name:     "gross profit",
			question: "What are the top 5 customers by gross profit?",
			expected: []string{"Gross Profit"},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			actual := identifyRequestedMetrics(
				strings.ToLower(strings.TrimSpace(tt.question)),
			)

			if len(actual) != len(tt.expected) {
				t.Fatalf(
					"expected %v, got %v",
					tt.expected,
					actual,
				)
			}

			for i := range tt.expected {
				if actual[i] != tt.expected[i] {
					t.Errorf(
						"expected %q, got %q",
						tt.expected[i],
						actual[i],
					)
				}
			}
		})
	}
}
