// ----------------------------------------------------------------
// BusinessMetricCatalog
// Provides access to business metric definitions
//
// Yamil Bracho
// Dic,31, 2026
// ----------------------------------------------------------------

package nl2sql

import (
	"context"
	"strings"
)

// InMemoryBusinessMetricCatalog stores business metrics in memory.
type InMemoryBusinessMetricCatalog struct {
	metrics map[string]BusinessMetric
}

// ----------------------------------------------------------------
// NewInMemoryBusinessMetricCatalog creates an in-memory metric 
// catalog.
// ----------------------------------------------------------------
func NewInMemoryBusinessMetricCatalog(
	metrics []BusinessMetric,
) *InMemoryBusinessMetricCatalog {

	catalog := &InMemoryBusinessMetricCatalog{
		metrics: make(map[string]BusinessMetric, len(metrics)),
	}

	for _, metric := range metrics {
		name := normalizeMetricName(metric.Name)

		if name == "" {
			continue
		}

		catalog.metrics[name] = metric
	}

	return catalog
}

// ----------------------------------------------------------------
// GetMetric retrieves a metric by name.
// ----------------------------------------------------------------
func (c *InMemoryBusinessMetricCatalog) GetMetric(
	ctx context.Context,
	name string,
) (*BusinessMetric, error) {

	if err := ctx.Err(); err != nil {
		return nil, err
	}

	if c == nil {
		return nil, ErrBusinessMetricCatalogUnavailable
	}

	normalizedName := normalizeMetricName(name)

	metric, exists := c.metrics[normalizedName]
	if !exists {
		return nil, ErrBusinessMetricNotFound
	}

	return &metric, nil
}

// ----------------------------------------------------------------
// normalizeMetricName normalizes a metric name by trimming 
// whitespace
// ----------------------------------------------------------------
func normalizeMetricName(name string) string {
	return strings.ToLower(strings.TrimSpace(name))
}
