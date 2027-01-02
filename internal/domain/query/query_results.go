// ----------------------------------------------------------------
// QueryResults Interface
// Define output of QueryResult.ExecuteReadQuerye
//
// Yamil Bracho
// Dic,26, 2026
// ----------------------------------------------------------------

package query


// Define Results of  query execution
type QueryResults struct {
	RowCount int              `json:"row_count"`
	Columns  []string         `json:"columns"`
	Rows     []map[string]any `json:"rows"`
	HasMore  bool             `json:"has_more"`
	Limit    int              `json:"limit"`
	Offset   int              `json:"offset"`
}
