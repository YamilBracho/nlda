// ----------------------------------------------------------------
// BusinessMetricValidator
// identify if a metric can be derivate it from available schema
//
// Yamil Bracho
// Dic,31, 2026
// ----------------------------------------------------------------

package nl2sql

import (
	"context"
	"errors"
	"fmt"
	"strings"
)

// BusinessMetricValidator verifies whether requested business
// metrics can be calculated using the available database schema.
type BusinessMetricValidator struct {
	catalog BusinessMetricCatalog
}

// ----------------------------------------------------------------
// NewBusinessMetricValidator creates a new validator.
// ----------------------------------------------------------------
func NewBusinessMetricValidator(
	catalog BusinessMetricCatalog,
) *BusinessMetricValidator {
	return &BusinessMetricValidator{
		catalog: catalog,
	}
}

// ----------------------------------------------------------------
// BusinessMetricUnavailableError represents a business metric
// that cannot be calculated with the available database schema.
// ----------------------------------------------------------------
type BusinessMetricUnavailableError struct {
	Metric      string
	Explanation string
}

func (e *BusinessMetricUnavailableError) Error() string {
	return fmt.Sprintf("%s: %s", e.Metric, e.Explanation)
}

// ----------------------------------------------------------------
// Validate checks whether the requested metric can be calculated.
// ----------------------------------------------------------------
func (v *BusinessMetricValidator) Validate(
	ctx context.Context,
	question string,
	schemaContext string,
) error {
	if err := ctx.Err(); err != nil {
		return err
	}

	question = strings.ToLower(strings.TrimSpace(question))

	if question == "" || strings.TrimSpace(schemaContext) == "" {
		return nil
	}

	if v == nil || v.catalog == nil {
		return ErrBusinessMetricCatalogUnavailable
	}

	requestedMetrics := identifyRequestedMetrics(question)

	for _, metricName := range requestedMetrics {
		if err := v.validateMetric(
			ctx,
			metricName,
			schemaContext,
			make(map[string]bool),
		); err != nil {
			return err
		}
	}

	return nil
}

// ----------------------------------------------------------------
// identifyRequestedMetrics identifies business metrics mentioned 
// in the question.
// ----------------------------------------------------------------
func identifyRequestedMetrics(question string) []string {
	var metrics []string

	// if containsAny(question,
	// 	"gross profit",
	// 	"gross profitability",
	// ) {
	// 	metrics = append(metrics, "Gross Profit")
	// } else if containsAny(question,
	// 	"net profit",
	// 	"profit",
	// 	"profitability",
	// ) {
	// 	metrics = append(metrics, "Profit")
	// }

	if containsAny(question, "gross profit") {
		metrics = append(metrics, "Gross Profit")
	} else if containsAny(question, "profit", "profitability") {
		metrics = append(metrics, "Profit")
	}

	if containsAny(question,
		"product cost",
		"product costs",
		"unit cost",
		"unit costs",
		"purchase price",
		"acquisition cost",
		"production cost",
		"cost of goods",
		"cost price",
		"average product cost",
	) {
		metrics = append(metrics, "Product Cost")
	}

	if containsAny(question,
		"shipping cost",
		"shipping costs",
		"freight cost",
		"freight costs",
	) {
		metrics = append(metrics, "Shipping Cost")
	}

	if containsAny(question,
		"revenue",
		"total sales",
		"sales revenue",
	) {
		metrics = append(metrics, "Revenue")
	}

	return metrics
}

// ----------------------------------------------------------------
// validateMetric validates a single metric and its dependencies.
// ----------------------------------------------------------------
func (v *BusinessMetricValidator) validateMetric(
	ctx context.Context,
	metricName string,
	schemaContext string,
	visited map[string]bool,
) error {

	if err := ctx.Err(); err != nil {
		return err
	}

	normalizedName := normalizeMetricName(metricName)

	if visited[normalizedName] {
		return nil
	}

	visited[normalizedName] = true

	metric, err := v.catalog.GetMetric(ctx, metricName)
	if err != nil {
		if errors.Is(err, ErrBusinessMetricNotFound) {
			return fmt.Errorf(
				"business metric %q is not registered: %w",
				metricName,
				err,
			)
		}

		return fmt.Errorf(
			"get business metric %q: %w",
			metricName,
			err,
		)
	}

	for _, dependency := range metric.Dependencies {
		if err := v.validateMetric(
			ctx,
			dependency,
			schemaContext,
			visited,
		); err != nil {
			var unavailable *BusinessMetricUnavailableError

			if errors.As(err, &unavailable) {
				return &BusinessMetricUnavailableError{
					Metric: metric.Name,
					Explanation: fmt.Sprintf(
						"Dependency %q is unavailable: %s",
						dependency,
						unavailable.Explanation,
					),
				}
			}

			return err
		}
	}

	for _, requiredColumn := range metric.RequiredColumns {
		if !hasTableColumn(
			schemaContext,
			requiredColumn.Table,
			requiredColumn.Column,
		) {
			return &BusinessMetricUnavailableError{
				Metric: metric.Name,
				Explanation: fmt.Sprintf(
					"Required column %s.%s is not available in the database schema.",
					requiredColumn.Table,
					requiredColumn.Column,
				),
			}
		}
	}

	return nil
}

// ----------------------------------------------------------------
// hasTableColumn checks if a specific column exists in a given table
// within the provided schema context.
// ----------------------------------------------------------------
func hasTableColumn(
	schemaContext string,
	tableName string,
	columnName string,
) bool {
	currentTable := ""

	for _, line := range strings.Split(schemaContext, "\n") {
		line = strings.TrimSpace(line)

		if strings.HasPrefix(line, "TABLE: ") ||
			strings.HasPrefix(line, "VIEW: ") {

			currentTable = strings.TrimSpace(
				strings.TrimPrefix(
					strings.TrimPrefix(line, "TABLE: "),
					"VIEW: ",
				),
			)
			continue
		}
		if !strings.EqualFold(currentTable, tableName) {
			continue
		}

		if !strings.HasPrefix(line, "- ") {
			continue
		}

		column := strings.TrimSpace(line[2:])

		if index := strings.Index(column, " ("); index >= 0 {
			column = column[:index]
		}

		if strings.EqualFold(
			strings.TrimSpace(column),
			columnName,
		) {
			return true
		}
	}

	return false
}

// ----------------------------------------------------------------
// containsAny checks if the given value contains any of the 
// specified terms.
// ----------------------------------------------------------------
func containsAny(value string, terms ...string) bool {
	for _, term := range terms {
		if strings.Contains(value, term) {
			return true
		}
	}

	return false
}
