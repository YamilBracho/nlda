// ----------------------------------------------------------------
// QueryValidator
// Checks if sql statement to be executed is not and update
// statemnet (insert, delete, update)
// Only allows SELECTs
//
// Yamil Bracho
// Dic,26, 2026
// ----------------------------------------------------------------

package sqlite

import (
	"fmt"
	"strings"
)

// ----------------------------------------------------------------
// Validates query for action statements
// ----------------------------------------------------------------
func validateReadOnlyQuery(statement string) error {
	statement = strings.TrimSpace(statement)

	// Validate empty statement
	if statement == "" {
		return fmt.Errorf("SQL statement cannot be empty")
	}

	// Skip leading whitespace and SQL comments.
	start, err := skipSQLTrivia(statement, 0)
	if err != nil {
		return err
	}

	if start >= len(statement) {
		return fmt.Errorf("SQL statement cannot be empty")
	}

	// Extract the first SQL keyword.
	end := start

	for end < len(statement) &&
		isSQLIdentifierChar(statement[end]) {
		end++
	}

	if end == start {
		return fmt.Errorf("invalid SQL statement")
	}

	keyword := strings.ToUpper(statement[start:end])

	switch keyword {
	case "SELECT":
	case "WITH":
		if err := validateWithMainStatement(statement, end); err != nil {
			return err
		}

	default:
		return fmt.Errorf("only SELECT and WITH statements are allowed")
	}

	// Ensure there is only one SQL statement.
	return validateSingleStatement(statement)
}

// ----------------------------------------------------------------
// validateWithMainStatement checks that a WITH statement is 
// followed by a SELECT statement
// ----------------------------------------------------------------
func validateWithMainStatement(statement string, start int) error {
	depth := 0

	for i := start; i < len(statement); {
		next, err := skipSQLTrivia(statement, i)
		if err != nil {
			return err
		}

		i = next

		if i >= len(statement) {
			break
		}

		switch statement[i] {
		case '\'', '"', '`':
			next, ok := consumeQuoted(statement, i, statement[i])
			if !ok {
				return fmt.Errorf("unterminated SQL quoted value")
			}
			i = next
			continue

		case '[':
			next, ok := consumeUntil(statement, i+1, "]")
			if !ok {
				return fmt.Errorf("unterminated SQL identifier")
			}
			i = next
			continue

		case '(':
			depth++
			i++
			continue

		case ')':
			depth--
			if depth < 0 {
				return fmt.Errorf("invalid SQL parentheses")
			}
			i++
			continue
		}

		if depth == 0 && isSQLIdentifierChar(statement[i]) {
			end := i

			for end < len(statement) &&
				isSQLIdentifierChar(statement[end]) {
				end++
			}

			keyword := strings.ToUpper(statement[i:end])

			switch keyword {
			case "SELECT":
				return nil

			case "INSERT", "UPDATE", "DELETE", "REPLACE":
				return fmt.Errorf(
					"WITH statements must end with a SELECT query",
				)
			}

			i = end
			continue
		}

		i++
	}

	return fmt.Errorf(
		"WITH statement must contain a SELECT query",
	)
}

// ----------------------------------------------------------------
// normalizeReadOnlyQuery removes trailing SQL whitespace/comments
// and an optional statement terminator.
// ----------------------------------------------------------------
func normalizeReadOnlyQuery(statement string) (string, error) {
	statement = strings.TrimSpace(statement)

	if err := validateReadOnlyQuery(statement); err != nil {
		return "", err
	}

	lastSignificantEnd := 0

	for i := 0; i < len(statement); {
		// Skip whitespace and comments.
		next, err := skipSQLTrivia(statement, i)
		if err != nil {
			return "", err
		}

		if next > i {
			i = next
			continue
		}

		if i >= len(statement) {
			break
		}

		switch statement[i] {
		case '\'', '"', '`':
			next, ok := consumeQuoted(statement, i, statement[i])
			if !ok {
				return "", fmt.Errorf("unterminated SQL quoted value")
			}
			i = next

		case '[':
			next, ok := consumeUntil(statement, i+1, "]")
			if !ok {
				return "", fmt.Errorf("unterminated SQL identifier")
			}
			i = next

		default:
			i++
		}

		lastSignificantEnd = i
	}

	if lastSignificantEnd == 0 {
		return "", fmt.Errorf("SQL statement cannot be empty")
	}

	normalized := strings.TrimSpace(statement[:lastSignificantEnd])

	// Remove the optional final statement terminator.
	if strings.HasSuffix(normalized, ";") {
		normalized = strings.TrimSpace(normalized[:len(normalized)-1])
	}

	if normalized == "" {
		return "", fmt.Errorf("SQL statement cannot be empty")
	}

	return normalized, nil
}

// ----------------------------------------------------------------
// check is character is valid (_ 0..9 A..z)
// ----------------------------------------------------------------
func isSQLIdentifierChar(c byte) bool {
	return (c >= 'a' && c <= 'z') ||
		(c >= 'A' && c <= 'Z') ||
		(c >= '0' && c <= '9') ||
		c == '_'
}

// ----------------------------------------------------------------
// advances the `pos` index within `statement` by skipping all
// consecutive SQL trivia (whitespace, single-line comments `--`,
// and block comments `/* ... */`), returning the position of
// the first non-trivial byte, or an error if it encounters
// an unclosed block comment.
// ----------------------------------------------------------------
func skipSQLTrivia(statement string, pos int) (int, error) {
	n := len(statement)

	for pos < n {
		if isSQLWhitespace(statement[pos]) {
			pos++
			continue
		}

		if hasPrefixAt(statement, pos, "--") {
			pos += 2
			if i := strings.IndexAny(statement[pos:], "\r\n"); i >= 0 {
				pos += i
			} else {
				pos = n
			}
			continue
		}

		if hasPrefixAt(statement, pos, "/*") {
			pos += 2
			end := strings.Index(statement[pos:], "*/")
			if end < 0 {
				return 0, fmt.Errorf("unterminated SQL comment")
			}
			pos += end + 2
			continue
		}

		break
	}

	return pos, nil
}

// ----------------------------------------------------------------
// checks whether the string s contains prefix starting
// exactly at index pos, returning true if it matches and false
// otherwise (including cases where pos is out of range or there is
// insufficient space remaining).
// ----------------------------------------------------------------
func hasPrefixAt(s string, pos int, prefix string) bool {
	return pos+len(prefix) <= len(s) && s[pos:pos+len(prefix)] == prefix
}

// ----------------------------------------------------------------
// checks whether a byte (c) is one of the ASCII
// whitespace characters that your SQL scanner treats as invisible
// separators (trivia), returning true if it matches and false
// otherwise.
// ----------------------------------------------------------------
func isSQLWhitespace(c byte) bool {
	return c == ' ' || c == '\t' ||
		c == '\n' || c == '\r' || c == '\f'
}

// ----------------------------------------------------------------
// checks that an SQL string contains at most one statement and that
// it does not include any comments or improperly closed
// literals/identifiers.
// ----------------------------------------------------------------
func validateSingleStatement(statement string) error {

	for i := 0; i < len(statement); {
		switch statement[i] {
		case ';':
			next, err := skipSQLTrivia(statement, i+1)
			if err != nil {
				return err
			}
			if next < len(statement) {
				return fmt.Errorf("multiple SQL statements are not allowed")
			}
			return nil

		case '\'', '"', '`':
			next, ok := consumeQuoted(statement, i, statement[i])
			if !ok {
				return fmt.Errorf("unterminated SQL quoted value")
			}
			i = next

		case '[':
			next, ok := consumeUntil(statement, i+1, "]")
			if !ok {
				return fmt.Errorf("unterminated SQL identifier")
			}
			i = next

		default:
			next, err := skipSQLTrivia(statement, i)
			if err != nil {
				return err
			}
			if next > i {
				i = next
				continue
			}
			i++
		}
	}

	return nil
}

// ----------------------------------------------------------------
// It traverses a literal or identifier delimited by quotation
// marks ('...', "..." or `...`), accounting for SQL-style escaping
// via duplication (”, "", “), and returns the index immediately
// following the closing quotation mark, along with `true` (or
// `0`/`false` if it is never closed).
// ----------------------------------------------------------------
func consumeQuoted(s string, start int, quote byte) (int, bool) {

	i := start + 1
	for i < len(s) {
		if s[i] != quote {
			i++
			continue
		}
		if i+1 < len(s) && s[i+1] == quote {
			i += 2
			continue
		}
		return i + 1, true
	}
	return 0, false
}

// ----------------------------------------------------------------
// Searchs first occurence of delim starting at start inside s.
// returns pos after last closing delim with true if found, else
// otherwise
// ----------------------------------------------------------------
func consumeUntil(s string, start int, delim string) (int, bool) {

	idx := strings.Index(s[start:], delim)
	if idx < 0 {
		return 0, false
	}
	return start + idx + len(delim), true
}
