// ----------------------------------------------------------------
// QueryAuthorizer
// This allows us to implement a security policy directly within
// the engine, in addition to the `mode=ro` setting you
// already have.
//
// Yamil Bracho
// Dic,26, 2026
// ----------------------------------------------------------------

package sqlite

import (
	"fmt"
	"net/url"
	"strings"
	"sync"

	moderncsqlite "modernc.org/sqlite"
)

// allowedSQLFunctions defines the SQL functions
// available to NLDA-generated queries.
var allowedSQLFunctions = map[string]struct{}{
	// Aggregates
	"avg":          {},
	"count":        {},
	"group_concat": {},
	"max":          {},
	"min":          {},
	"sum":          {},
	"total":        {},

	// String functions
	"char":      {},
	"concat":    {},
	"concat_ws": {},
	"format":    {},
	"hex":       {},
	"instr":     {},
	"length":    {},
	"lower":     {},
	"ltrim":     {},
	"printf":    {},
	"quote":     {},
	"replace":   {},
	"rtrim":     {},
	"substr":    {},
	"substring": {},
	"trim":      {},
	"unhex":     {},
	"unicode":   {},
	"upper":     {},

	// Numeric functions
	"abs":     {},
	"ceil":    {},
	"ceiling": {},
	"floor":   {},
	"round":   {},
	"sign":    {},

	// Date and time
	"date":      {},
	"datetime":  {},
	"julianday": {},
	"strftime":  {},
	"time":      {},
	"timediff":  {},
	"unixepoch": {},

	// NULL and conditional functions
	"coalesce": {},
	"ifnull":   {},
	"iif":      {},
	"nullif":   {},

	// Type and comparison functions
	"glob":     {},
	"like":     {},
	"match":    {},
	"typeof":   {},
	"zeroblob": {},

	// JSON functions
	"json":              {},
	"json_array":        {},
	"json_array_length": {},
	"json_extract":      {},
	"json_insert":       {},
	"json_object":       {},
	"json_patch":        {},
	"json_remove":       {},
	"json_replace":      {},
	"json_type":         {},
	"json_valid":        {},

	// Window functions
	"dense_rank":  {},
	"first_value": {},
	"lag":         {},
	"last_value":  {},
	"lead":        {},
	"nth_value":   {},
	"ntile":       {},
	"rank":        {},
	"row_number":  {},
}

// allowedReadOnlyPragmas defines metadata-only PRAGMAs.
var allowedReadOnlyPragmas = map[string]struct{}{
	"table_info":       {},
	"table_xinfo":      {},
	"foreign_key_list": {},
	"index_list":       {},
	"index_info":       {},
	"index_xinfo":      {},
	"database_list":    {},
}

var authorizerOnce sync.Once

// ----------------------------------------------------------------
// registerReadOnlyAuthorizer registers a read-only authorizer
// with the SQLite driver. This authorizer enforces a security
// policy that restricts SQL operations to read-only actions,
// metadata inspection, and a predefined set of SQL functions.
// ----------------------------------------------------------------
func registerReadOnlyAuthorizer() {
	authorizerOnce.Do(func() {
		moderncsqlite.RegisterConnectionHook(
			func(
				driverConn moderncsqlite.ExecQuerierContext,
				dsn string,
			) error {

				// Apply the authorizer only to read-only connections.
				dbURL, err := url.Parse(dsn)
				if err != nil {
					return fmt.Errorf(
						"parse SQLite DSN: %w",
						err,
					)
				}

				if dbURL.Query().Get("mode") != "ro" {
					return nil
				}

				registerer, ok := driverConn.(moderncsqlite.AuthorizerRegisterer)
				if !ok {
					return fmt.Errorf(
						"SQLite driver does not support authorizer",
					)
				}

				return registerer.RegisterAuthorizer(
					readOnlyAuthorizer,
				)
			},
		)
	})
}

// ----------------------------------------------------------------
// isAllowedReadOnlyPragma checks whether a PRAGMA
// is permitted for schema inspection.
// ----------------------------------------------------------------
func isAllowedReadOnlyPragma(name string) bool {
	_, allowed := allowedReadOnlyPragmas[strings.ToLower(name)]

	return allowed
}

// readOnlyAuthorizer enforces a read-only SQL policy.
func readOnlyAuthorizer(
	action moderncsqlite.AuthorizerActionCode,
	//    arg1, arg2, databaseName, triggerOrView string,
	arg1, arg2, _, _ string,
) moderncsqlite.AuthorizerReturnCode {

	switch action {
	case moderncsqlite.AuthPragma:

		if isAllowedReadOnlyPragma(arg1) {
			return moderncsqlite.AuthorizerOK
		}

		return moderncsqlite.AuthorizerDeny

	case moderncsqlite.AuthSelect,
		moderncsqlite.AuthRead,
		moderncsqlite.AuthRecursive:

		return moderncsqlite.AuthorizerOK

	case moderncsqlite.AuthFunction:

		functionName := strings.ToLower(arg2)

		if _, allowed := allowedSQLFunctions[functionName]; allowed {
			return moderncsqlite.AuthorizerOK
		}

		return moderncsqlite.AuthorizerDeny

	default:
		return moderncsqlite.AuthorizerDeny
	}
}
