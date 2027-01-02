package query

import (
	"context"
	"errors"
	"testing"

	domquery "nlda/internal/domain/query"
)

// ----------------------------------------------------------------
// Mock QueryRepository
// ----------------------------------------------------------------

type mockQueryRepository struct {
	called         bool
	receivedLimit  int
	receivedOffset int
	receivedSQL    string
	results        *domquery.QueryResults
	err            error
}

func (m *mockQueryRepository) ExecuteReadQuery(
	ctx context.Context,
	statement string,
	limit int,
	offset int,
) (*domquery.QueryResults, error) {

	m.called = true
	m.receivedLimit = limit
	m.receivedOffset = offset
	m.receivedSQL = statement

	return m.results, m.err
}

// ----------------------------------------------------------------
// Test: Negative limit
// ----------------------------------------------------------------

func TestExecuteReadQuery_NegativeLimit(t *testing.T) {
	repo := &mockQueryRepository{}

	service := NewQueryService(repo, 15, 1000)

	_, err := service.ExecuteReadQuery(
		context.Background(),
		"SELECT * FROM Customers",
		-1,
		0,
	)

	if err == nil {
		t.Fatal("expected error for negative limit")
	}

	if repo.called {
		t.Fatal("repository should not be called")
	}
}

// ----------------------------------------------------------------
// Test: Zero limit uses defaultLimit
// ----------------------------------------------------------------

func TestExecuteReadQuery_ZeroLimit(t *testing.T) {
	repo := &mockQueryRepository{
		results: &domquery.QueryResults{},
	}

	service := NewQueryService(repo, 15, 1000)

	_, err := service.ExecuteReadQuery(
		context.Background(),
		"SELECT * FROM Customers",
		0,
		0,
	)

	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if !repo.called {
		t.Fatal("repository should have been called")
	}

	if repo.receivedLimit != 15 {
		t.Errorf(
			"expected limit 15, got %d",
			repo.receivedLimit,
		)
	}
}

// ----------------------------------------------------------------
// Test: Valid limit
// ----------------------------------------------------------------

func TestExecuteReadQuery_ValidLimit(t *testing.T) {
	repo := &mockQueryRepository{
		results: &domquery.QueryResults{},
	}

	service := NewQueryService(repo, 15, 1000)

	_, err := service.ExecuteReadQuery(
		context.Background(),
		"SELECT * FROM Customers",
		5,
		0,
	)

	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if repo.receivedLimit != 5 {
		t.Errorf("expected limit 5, got %d", repo.receivedLimit)
	}
}

// ----------------------------------------------------------------
// Test: Limit exceeds maxRows
// ----------------------------------------------------------------

func TestExecuteReadQuery_ExceedsMaxRows(t *testing.T) {
	repo := &mockQueryRepository{}

	service := NewQueryService(repo, 15, 1000)

	_, err := service.ExecuteReadQuery(
		context.Background(),
		"SELECT * FROM Customers",
		1001,
		0,
	)

	if err == nil {
		t.Fatal("expected error for limit exceeding maxRows")
	}

	if repo.called {
		t.Fatal("repository should not be called")
	}
}

// ----------------------------------------------------------------
// Test: Invalid defaultLimit
// ----------------------------------------------------------------

func TestExecuteReadQuery_InvalidDefaultLimit(t *testing.T) {
	repo := &mockQueryRepository{}

	service := NewQueryService(repo, 0, 1000)

	_, err := service.ExecuteReadQuery(
		context.Background(),
		"SELECT * FROM Customers",
		0,
		0,
	)

	if err == nil {
		t.Fatal("expected error for invalid defaultLimit")
	}

	if repo.called {
		t.Fatal("repository should not be called")
	}
}

// ----------------------------------------------------------------
// Test: Negative defaultLimit
// ----------------------------------------------------------------

func TestExecuteReadQuery_NegativeDefaultLimit(t *testing.T) {
	repo := &mockQueryRepository{}

	service := NewQueryService(repo, -1, 1000)

	_, err := service.ExecuteReadQuery(
		context.Background(),
		"SELECT * FROM Customers",
		0,
		0,
	)

	if err == nil {
		t.Fatal("expected error for negative defaultLimit")
	}

	if repo.called {
		t.Fatal("repository should not be called")
	}
}

// ----------------------------------------------------------------
// Test: Default limit exceeds maxRows
// ----------------------------------------------------------------

func TestExecuteReadQuery_DefaultLimitExceedsMaxRows(t *testing.T) {
	repo := &mockQueryRepository{}

	service := NewQueryService(repo, 1500, 1000)

	_, err := service.ExecuteReadQuery(
		context.Background(),
		"SELECT * FROM Customers",
		0,
		0,
	)

	if err == nil {
		t.Fatal("expected error when defaultLimit exceeds maxRows")
	}

	if repo.called {
		t.Fatal("repository should not be called")
	}
}

// ----------------------------------------------------------------
// Test: Repository error is propagated
// ----------------------------------------------------------------

func TestExecuteReadQuery_RepositoryError(t *testing.T) {
	expectedErr := errors.New("database execution failed")

	repo := &mockQueryRepository{
		err: expectedErr,
	}

	service := NewQueryService(repo, 15, 1000)

	_, err := service.ExecuteReadQuery(
		context.Background(),
		"SELECT * FROM Customers",
		5,
		0,
	)

	if !errors.Is(err, expectedErr) {
		t.Fatalf(
			"expected repository error %v, got %v",
			expectedErr,
			err,
		)
	}

	if !repo.called {
		t.Fatal("repository should have been called")
	}
}

func TestExecuteReadQuery_ValidOffset(t *testing.T) {
	repo := &mockQueryRepository{
		results: &domquery.QueryResults{},
	}

	service := NewQueryService(repo, 15, 1000)

	_, err := service.ExecuteReadQuery(
		context.Background(),
		"SELECT * FROM Customers",
		5,
		20,
	)

	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if repo.receivedLimit != 5 {
		t.Errorf("expected limit 5, got %d", repo.receivedLimit)
	}

	if repo.receivedOffset != 20 {
		t.Errorf("expected offset 20, got %d", repo.receivedOffset)
	}
}

func TestExecuteReadQuery_NegativeOffset(t *testing.T) {
	repo := &mockQueryRepository{}

	service := NewQueryService(repo, 15, 1000)

	_, err := service.ExecuteReadQuery(
		context.Background(),
		"SELECT * FROM Customers",
		5,
		-1,
	)

	if err == nil {
		t.Fatal("expected error for negative offset")
	}

	if repo.called {
		t.Fatal("repository should not be called")
	}
}
