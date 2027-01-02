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
	"fmt"
	domquery "nlda/internal/domain/query"
)

// Service definition
type QueryService struct {
	repository   domquery.QueryRepository
	defaultLimit int
	maxRows      int
}

// ----------------------------------------------------------------
// Constructor
// ----------------------------------------------------------------
func NewQueryService(
	repository domquery.QueryRepository,
	defaultLimit int,
	maxRows int,
) *QueryService {
	return &QueryService{
		repository:   repository,
		defaultLimit: defaultLimit,
		maxRows:      maxRows,
	}
}

// ----------------------------------------------------------------
// ExecuteReadQuery executes a read-only SQL query.
// ----------------------------------------------------------------
func (s *QueryService) ExecuteReadQuery(
	ctx context.Context,
	statement string,
	limit int,
	offset int,
) (*domquery.QueryResults, error) {

	// 1. Reject negative limits.
	if limit < 0 {
		return nil, fmt.Errorf("limit must not be negative")
	}

	if offset < 0 {
		return nil, fmt.Errorf("offset must not be negative")
	}

	// 2. Use defaultLimit when limit is zero.
	if limit == 0 {
		if s.defaultLimit <= 0 {
			return nil, fmt.Errorf("configured default limit must be greater than zero")
		}
		limit = s.defaultLimit
	}

	// 3. Validate the effective limit.
	if limit > s.maxRows {
		return nil, fmt.Errorf(
			"query limit exceeds maximum allowed rows: requested %d, maximum %d",
			limit,
			s.maxRows,
		)
	}

	return s.repository.ExecuteReadQuery(
		ctx,
		statement,
		limit,
		offset)
}
