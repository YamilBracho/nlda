// ----------------------------------------------------------------
// QueryExecutor
// This continterface allows NL2SQL to use your QueryService
// without knowing the details of current RDBMS.
//
// Yamil Bracho
// Dic,28, 2026
// ----------------------------------------------------------------

package nl2sql

import (
	"context"
	domquery "nlda/internal/domain/query"
)

type ReadQueryExecutor interface {
	ExecuteReadQuery(
		ctx context.Context,
		statement string,
		limit int,
		offset int,
	) (*domquery.QueryResults, error)
}
