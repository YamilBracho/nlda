package nl2sql

import (
	"context"
	"errors"
	"testing"
)

func TestInMemoryBusinessMetricCatalog_GetMetric(t *testing.T) {
	metrics := []BusinessMetric{
		{
			Name:        "Revenue",
			Description: "Income generated from product sales.",
			Formula:     "UnitPrice * Quantity * (1 - Discount)",
		},
	}

	catalog := NewInMemoryBusinessMetricCatalog(metrics)

	tests := []struct {
		name        string
		metricName  string
		expected    string
		expectError error
	}{
		{
			name:       "metric found",
			metricName: "Revenue",
			expected:   "Revenue",
		},
		{
			name:       "case insensitive lookup",
			metricName: "revenue",
			expected:   "Revenue",
		},
		{
			name:       "whitespace normalization",
			metricName: "  Revenue  ",
			expected:   "Revenue",
		},
		{
			name:        "metric not found",
			metricName:  "Profit",
			expectError: ErrBusinessMetricNotFound,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			metric, err := catalog.GetMetric(
				context.Background(),
				tt.metricName,
			)

			if tt.expectError != nil {
				if !errors.Is(err, tt.expectError) {
					t.Fatalf(
						"expected error %v, got %v",
						tt.expectError,
						err,
					)
				}
				return
			}

			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}

			if metric == nil {
				t.Fatal("expected metric, got nil")
			}

			if metric.Name != tt.expected {
				t.Errorf(
					"expected metric %q, got %q",
					tt.expected,
					metric.Name,
				)
			}
		})
	}
}

func TestInMemoryBusinessMetricCatalog_ContextCancelled(t *testing.T) {
	catalog := NewInMemoryBusinessMetricCatalog(nil)

	ctx, cancel := context.WithCancel(context.Background())
	cancel()

	_, err := catalog.GetMetric(ctx, "Revenue")

	if !errors.Is(err, context.Canceled) {
		t.Errorf("expected context.Canceled, got %v", err)
	}
}

func TestInMemoryBusinessMetricCatalog_NilCatalog(t *testing.T) {
	var catalog *InMemoryBusinessMetricCatalog

	_, err := catalog.GetMetric(context.Background(), "Revenue")

	if !errors.Is(err, ErrBusinessMetricCatalogUnavailable) {
		t.Errorf(
			"expected ErrBusinessMetricCatalogUnavailable, got %v",
			err,
		)
	}
}

func TestInMemoryBusinessMetricCatalog_EmptyName(t *testing.T) {
	catalog := NewInMemoryBusinessMetricCatalog(nil)

	_, err := catalog.GetMetric(context.Background(), "")

	if !errors.Is(err, ErrBusinessMetricNotFound) {
		t.Errorf("expected ErrBusinessMetricNotFound, got %v", err)
	}
}
