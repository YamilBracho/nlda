// ----------------------------------------------------------------
// BusinessGlossary
// represents a business metric definition.
//
// Example: Revenue
// BusinessMetric{
//     Name:        "Revenue",
//     Description: "Income generated from product sales.",
//     Formula:     "UnitPrice * Quantity * (1 - Discount)",
//     RequiredColumns: []MetricColumn{
//         {Table: "Order Details", Column: "UnitPrice"},
//         {Table: "Order Details", Column: "Quantity"},
//         {Table: "Order Details", Column: "Discount"},
//     },
// }
//
// Yamil Bracho
// Dic,31, 2026
// ----------------------------------------------------------------

package nl2sql

// BusinessMetric represents a business metric definition.
type BusinessMetric struct {
	Name            string
	Description     string
	Formula         string
	RequiredColumns []MetricColumn
	Dependencies    []string
}

// MetricColumn identifies a column required by a business metric.
type MetricColumn struct {
	Table  string
	Column string
}
