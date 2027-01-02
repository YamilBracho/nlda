package sqlite

import "testing"

func TestValidateReadOnlyQuery(t *testing.T) {
	tests := []struct {
		name    string
		query   string
		wantErr bool
	}{
		{
			name:    "simple SELECT",
			query:   "SELECT * FROM Customers",
			wantErr: false,
		},
		{
			name:    "lowercase SELECT",
			query:   "select * from Customers",
			wantErr: false,
		},
		{
			name:    "SELECT with trailing semicolon",
			query:   "SELECT * FROM Customers;",
			wantErr: false,
		},
		{
			name:    "SELECT with leading comment",
			query:   "-- customer query\nSELECT * FROM Customers",
			wantErr: false,
		},
		{
			name:    "SELECT with semicolon inside string",
			query:   "SELECT ';' AS separator",
			wantErr: false,
		},
		{
			name:    "SELECT with trailing comment",
			query:   "SELECT 1; -- end of query",
			wantErr: false,
		},
		{
			name:    "INSERT rejected",
			query:   "INSERT INTO Customers VALUES (1)",
			wantErr: true,
		},
		{
			name:    "UPDATE rejected",
			query:   "UPDATE Customers SET CompanyName = 'Test'",
			wantErr: true,
		},
		{
			name:    "DELETE rejected",
			query:   "DELETE FROM Customers",
			wantErr: true,
		},
		{
			name:    "DROP rejected",
			query:   "DROP TABLE Customers",
			wantErr: true,
		},
		{
			name:    "WITH accepted",
			query:   "WITH cte AS (SELECT 1) SELECT * FROM cte",
			wantErr: false,
		},
		{
			name:    "WITH RECURSIVE accepted",
			query:   "WITH RECURSIVE numbers(n) AS (SELECT 1 UNION ALL SELECT n + 1 FROM numbers WHERE n < 3) SELECT n FROM numbers",
			wantErr: false,
		},
		{
			name:    "WITH with trailing semicolon accepted",
			query:   "WITH cte AS (SELECT 1) SELECT * FROM cte;",
			wantErr: false,
		},
		{
			name:    "multiple statements rejected",
			query:   "SELECT 1; DELETE FROM Customers",
			wantErr: true,
		},
		{
			name: "multiple CTEs accepted",
			query: `
				WITH
					FirstCTE AS (
						SELECT CustomerID FROM Orders
					),
					SecondCTE AS (
						SELECT CustomerID, COUNT(*) AS Total
						FROM Orders
						GROUP BY CustomerID
					)
				SELECT * FROM SecondCTE
			`,
			wantErr: false,
		},
		{
			name: "nested subqueries accepted",
			query: `
				WITH CustomerData AS (
					SELECT CustomerID
					FROM Orders
					WHERE CustomerID IN (
						SELECT CustomerID FROM Customers
					)
				)
				SELECT * FROM CustomerData
			`,
			wantErr: false,
		},
		{
			name: "CTE followed by UPDATE rejected",
			query: `
				WITH CustomerData AS (
					SELECT CustomerID FROM Customers
				)
				UPDATE Customers
				SET CompanyName = 'Test'
			`,
			wantErr: true,
		},
		{
			name: "CTE followed by DELETE rejected",
			query: `
				WITH CustomerData AS (
					SELECT CustomerID FROM Customers
				)
				DELETE FROM Customers
			`,
			wantErr: true,
		},
		{
			name: "CTE followed by INSERT rejected",
			query: `
				WITH CustomerData AS (
					SELECT CustomerID FROM Customers
				)
				INSERT INTO Customers (CustomerID)
				VALUES ('TEST')
			`,
			wantErr: true,
		},
		{
			name: "UPDATE keyword inside string accepted",
			query: `
				WITH CustomerData AS (
					SELECT 'UPDATE' AS Description
				)
				SELECT * FROM CustomerData
			`,
			wantErr: false,
		},
		{
			name: "CTE followed by REPLACE rejected",
			query: `
				WITH CustomerData AS (
					SELECT CustomerID FROM Customers
				)
				REPLACE INTO Customers (CustomerID)
				VALUES ('TEST')
			`,
			wantErr: true,
		},
		{
			name:    "empty statement rejected",
			query:   "",
			wantErr: true,
		},
		{
			name:    "comments only rejected",
			query:   "-- only a comment",
			wantErr: true,
		},
		{
			name:    "unterminated comment rejected",
			query:   "SELECT 1 /* comment",
			wantErr: true,
		},
		{
			name:    "unterminated string rejected",
			query:   "SELECT 'unfinished",
			wantErr: true,
		},
		{
			name:    "UPDATE inside quoted identifier accepted",
			query:   `SELECT "UPDATE" FROM Customers`,
			wantErr: false,
		},
		{
			name:    "escaped quotes inside string accepted",
			query:   `SELECT 'It''s a SELECT; UPDATE example' AS Description`,
			wantErr: false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := validateReadOnlyQuery(tt.query)

			if tt.wantErr && err == nil {
				t.Fatal("expected error, got nil")
			}

			if !tt.wantErr && err != nil {
				t.Fatalf("unexpected error: %v", err)
			}
		})
	}
}

func TestNormalizeReadOnlyQuery(t *testing.T) {
	tests := []struct {
		name  string
		input string
		want  string
	}{
		{
			name:  "trailing line comment without semicolon",
			input: "SELECT * FROM Customers -- end",
			want:  "SELECT * FROM Customers",
		},
		{
			name:  "trailing block comment without semicolon",
			input: "SELECT * FROM Customers /* end */",
			want:  "SELECT * FROM Customers",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := normalizeReadOnlyQuery(tt.input)

			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}

			if got != tt.want {
				t.Errorf("got %q, want %q", got, tt.want)
			}
		})
	}
}
