// ----------------------------------------------------------------
// QueryService Service
// Service to handle operations for query information in the
// database (i.e. SELECT statements)
//
// Yamil Bracho
// Dic,26, 2026
// ----------------------------------------------------------------

package query

import (
	"context"
	domquery "nlda/internal/domain/query"
)

// Service definition
type QueryService struct {
	repository domquery.QueryRepository
}

// ----------------------------------------------------------------
// Constructor
// ----------------------------------------------------------------
func NewQueryService(repository domquery.QueryRepository) *QueryService {
	return &QueryService{
		repository: repository,
	}
}

// ----------------------------------------------------------------
// ExecuteReadQuery executes a read-only SQL query.
// ----------------------------------------------------------------
func (s *QueryService) ExecuteReadQuery(
	ctx context.Context,
	statement string,
	limit int,
) (*domquery.QueryResults, error) {

	return s.repository.ExecuteReadQuery(ctx, statement, limit)
}
