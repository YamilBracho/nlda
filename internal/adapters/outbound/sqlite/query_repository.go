// ----------------------------------------------------------------
// QueryRepository
// Repository to execute query statements.
// Only allows SELECTs
//
// Yamil Bracho
// Dic,26, 2026
// ----------------------------------------------------------------

package sqlite

import (
	"context"
	"database/sql"
	"fmt"
	"time"

	"nlda/internal/domain/query"
)

// ----------------------------------------------------------------
// Database abstraction
// ----------------------------------------------------------------
type DBTX interface {
	QueryContext(
		ctx context.Context,
		query string,
		args ...any,
	) (*sql.Rows, error)
}

// ----------------------------------------------------------------
// QueryRepository definition
// ----------------------------------------------------------------
type QueryRepository struct {
	db      DBTX
	timeout time.Duration
	maxRows int
}

// ----------------------------------------------------------------
// Constructor
// ----------------------------------------------------------------
func NewQueryRepository(
	db DBTX,
	timeout time.Duration,
	maxRows int,
) *QueryRepository {
	return &QueryRepository{
		db:      db,
		timeout: timeout,
		maxRows: maxRows,
	}
}

// ----------------------------------------------------------------
// Executes query
// ----------------------------------------------------------------
func (qr *QueryRepository) ExecuteReadQuery(
	ctx context.Context,
	statement string,
	limit int,
	offset int,
) (*query.QueryResults, error) {

	if limit <= 0 {
		return nil, fmt.Errorf("query limit must be greater than zero")
	}

	if offset < 0 {
		return nil, fmt.Errorf("query offset must not be negative")
	}

	if limit > qr.maxRows {
		return nil, fmt.Errorf(
			"query limit exceeds maximum allowed rows: requested %d, maximum %d",
			limit,
			qr.maxRows,
		)
	}

	if err := validateReadOnlyQuery(statement); err != nil {
		return nil, fmt.Errorf("validate SQL query: %w", err)
	}

	queryCtx, cancel := context.WithTimeout(ctx, qr.timeout)
	defer cancel()

	normalizedSQL, err := normalizeReadOnlyQuery(statement)
	if err != nil {
		return nil, fmt.Errorf("normalize SQL query: %w", err)
	}

	paginatedSQL := fmt.Sprintf(
		"SELECT * FROM (%s) AS nlda_page LIMIT ? OFFSET ?",
		normalizedSQL,
	)

	rows, err := qr.db.QueryContext(
		queryCtx,
		paginatedSQL,
		limit+1,
		offset,
	)
	if err != nil {
		return nil, fmt.Errorf("execute read query: %w", err)
	}
	defer rows.Close()

	columns, err := rows.Columns()
	if err != nil {
		return nil, fmt.Errorf("retrieve query columns: %w", err)
	}

	results := &query.QueryResults{
		RowCount: 0,
		Columns:  columns,
		Rows:     make([]map[string]any, 0),
		HasMore:  false,
		Limit:    limit,
		Offset:   offset,
	}

	for rows.Next() {

		// An additional row indicates that the result was truncated.
		if results.RowCount == limit {
			results.HasMore = true
			break
		}

		values := make([]any, len(columns))
		valuePointers := make([]any, len(columns))

		for i := range values {
			valuePointers[i] = &values[i]
		}

		if err := rows.Scan(valuePointers...); err != nil {
			return nil, fmt.Errorf("scan query row: %w", err)
		}

		row := make(map[string]any, len(columns))

		for i, column := range columns {
			row[column] = values[i]
		}

		results.Rows = append(results.Rows, row)
		results.RowCount++
	}

	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("iterate query rows: %w", err)
	}

	return results, nil
}
