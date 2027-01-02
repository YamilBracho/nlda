// ----------------------------------------------------------------
// DefaultBusinessMetrics
// Default Business metrics
//
// Yamil Bracho
// Dic,31, 2026
// ----------------------------------------------------------------

package nl2sql

// ----------------------------------------------------------------
// NewDefaultBusinessMetricCatalog creates the initial
// in-memory catalog of business metrics.
// ----------------------------------------------------------------
func NewDefaultBusinessMetricCatalog() BusinessMetricCatalog {
	metrics := []BusinessMetric{
		{
			Name:        "Revenue",
			Description: "Income generated from product sales.",
			Formula:     "UnitPrice * Quantity * (1 - Discount)",
			RequiredColumns: []MetricColumn{
				{Table: "Order Details", Column: "UnitPrice"},
				{Table: "Order Details", Column: "Quantity"},
				{Table: "Order Details", Column: "Discount"},
			},
		},
		{
			Name:        "Product Cost",
			Description: "Cost of acquiring or producing a product.",
			Formula:     "Product acquisition or production cost",
			RequiredColumns: []MetricColumn{
				{Table: "Products", Column: "ProductCost"},
			},
		},
		{
			Name:        "Profit",
			Description: "Revenue minus product costs.",
			Formula:     "Revenue - Product Cost",
			Dependencies: []string{
				"Revenue",
				"Product Cost",
			},
		},
		{
			Name:        "Gross Profit",
			Description: "Revenue minus the cost of goods sold.",
			Formula:     "Revenue - Cost of Goods Sold",
			Dependencies: []string{
				"Revenue",
				"Product Cost",
			},
		},
		{
			Name:        "Shipping Cost",
			Description: "Shipping expenses recorded for orders.",
			Formula:     "Freight",
			RequiredColumns: []MetricColumn{
				{Table: "Orders", Column: "Freight"},
			},
		},
		{
			Name:        "Discount",
			Description: "Reduction applied to the selling price.",
			Formula:     "UnitPrice * Quantity * Discount",
			RequiredColumns: []MetricColumn{
				{Table: "Order Details", Column: "UnitPrice"},
				{Table: "Order Details", Column: "Quantity"},
				{Table: "Order Details", Column: "Discount"},
			},
		},
	}

	return NewInMemoryBusinessMetricCatalog(metrics)
}
