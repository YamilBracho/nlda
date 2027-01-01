// ----------------------------------------------------------------
// BusinessMetricCatalog
// Provides access to business metric definitions
//
// Yamil Bracho
// Dic,31, 2026
// ----------------------------------------------------------------

package nl2sql

import "context"

// BusinessMetricCatalog provides access to business metric definitions.
type BusinessMetricCatalog interface {
	GetMetric(
		ctx context.Context,
		name string,
	) (*BusinessMetric, error)
}
