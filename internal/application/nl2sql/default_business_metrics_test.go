package nl2sql

import (
	"context"
	"testing"
)

func TestDefaultBusinessMetricCatalog(t *testing.T) {
	catalog := NewDefaultBusinessMetricCatalog()

	tests := []struct {
		name string
	}{
		{name: "Revenue"},
		{name: "Product Cost"},
		{name: "Profit"},
		{name: "Shipping Cost"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			metric, err := catalog.GetMetric(
				context.Background(),
				tt.name,
			)

			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}

			if metric == nil {
				t.Fatal("expected metric, got nil")
			}

			if metric.Name != tt.name {
				t.Errorf(
					"expected metric name %q, got %q",
					tt.name,
					metric.Name,
				)
			}
		})
	}
}

func TestDefaultBusinessMetricCatalog_ProfitDependencies(t *testing.T) {
	catalog := NewDefaultBusinessMetricCatalog()

	metric, err := catalog.GetMetric(
		context.Background(),
		"Profit",
	)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	expected := []string{"Revenue", "Product Cost"}

	if len(metric.Dependencies) != len(expected) {
		t.Fatalf(
			"expected %d dependencies, got %d",
			len(expected),
			len(metric.Dependencies),
		)
	}

	for i, dependency := range expected {
		if metric.Dependencies[i] != dependency {
			t.Errorf(
				"expected dependency %q, got %q",
				dependency,
				metric.Dependencies[i],
			)
		}
	}
}
