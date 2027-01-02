// ----------------------------------------------------------------
// QueryRepository Interface
// Define operations to be done to execute queries to the datadabase
//
// Yamil Bracho
// Dic,26, 2026
// ----------------------------------------------------------------

package query

import "context"


// Define the interface for executing database queries	
type QueryRepository interface {
	ExecuteReadQuery(
		ctx context.Context,
		statement string,
		limit int,
		offset int,
	) (*QueryResults, error)
}
