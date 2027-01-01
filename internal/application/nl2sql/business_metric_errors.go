// ----------------------------------------------------------------
// BusinessMetricErrors
// Errors for Business Metric functions
//
// Yamil Bracho
// Dic,31, 2026
// ----------------------------------------------------------------

package nl2sql

import "errors"

var (
	ErrBusinessMetricNotFound = errors.New(
		"business metric not found",
	)

	ErrBusinessMetricCatalogUnavailable = errors.New(
		"business metric catalog unavailable",
	)
)
