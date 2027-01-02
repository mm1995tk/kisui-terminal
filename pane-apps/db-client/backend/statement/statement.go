// Package statement tells what one SQL statement is, by its words, and writes the
// statement that reads its rows again, a page at a time or sorted. It sends
// nothing to a database (package driver does) and does not parse SQL: a small
// scanner knows the comments and the quotes of both databases. The kind of a
// database is the one of a connection (connection.DBPostgres or
// connection.DBMySQL).
package statement

import (
	"fmt"
	"strings"
	"unicode"

	"github.com/mm1995tk/kisui-terminal/pane-apps/db-client/backend/connection"
)

// Wrapping a statement (#373): to show the rows of a SELECT after the first
// page, the statement is run again inside another one,
//
//	SELECT * FROM (
//	<the statement>
//	) AS q LIMIT <rows of a page + 1> OFFSET <rows before the page>
//
// To sort the rows by a column of the result (#377), the same wrapper takes an
// ORDER BY, so the database sorts all the rows and the pages follow that order:
//
//	SELECT * FROM (
//	<the statement>
//	) AS q ORDER BY <the position of the column> [DESC] LIMIT ... OFFSET ...
//
// The column is given by its position (1 is the first), not by its name: no
// quoting is needed for either database, and two columns of the same name
// (which PostgreSQL lets a derived table have) cannot be mixed up.
//
// because a session is closed after each statement (see package driver), so
// there is no cursor to read on from. The database does the skipping, and
// the extra row tells whether there is a page after.
//
// Only a SELECT (or a WITH ... SELECT) can be wrapped.

// wrapAlias is the name of the wrapped statement in the outer one.
const wrapAlias = "q"

// stmt is what the scanner found in one statement.
type stmt struct {
	// body is the statement up to the end of its last token: without a
	// trailing `;` and the white space and comments around it.
	body string
	// first is the first word after any `(` and comments, in lower case;
	// "" when the statement starts with something else (a quoted name).
	first string
	// multi is true when another statement follows a `;`.
	multi bool
	// modifying is true when INSERT, UPDATE, DELETE or MERGE follows a `(`:
	// a PostgreSQL WITH whose sub statement writes, which may only stand at
	// the top level.
	modifying bool
}

// Wrappable is true when sql, which gave the columns with these names, can be run
// again wrapped (Wrap). MySQL refuses a derived table with two columns of
// the same name (names are compared without case), which a SELECT * of a
// join often has; PostgreSQL takes it.
func Wrappable(kind, sql string, columns []string) bool {
	if len(columns) == 0 || !scan(kind, sql).canWrap() {
		return false
	}
	if kind == connection.DBMySQL {
		seen := make(map[string]bool, len(columns))
		for _, name := range columns {
			k := strings.ToLower(name)
			if seen[k] {
				return false
			}
			seen[k] = true
		}
	}
	return true
}

func (s stmt) canWrap() bool {
	return !s.multi && (s.first == "select" || (s.first == "with" && !s.modifying))
}

// Wrap gives sql wrapped to read limit rows after the first offset, sorted
// by the column at position orderBy (1 is the first; 0 is no sorting), in
// descending order when desc. ok is false when sql cannot be wrapped.
func Wrap(kind, sql string, offset, limit, orderBy int, desc bool) (wrapped string, ok bool) {
	s := scan(kind, sql)
	if !s.canWrap() {
		return "", false
	}
	// The line breaks keep a `--` comment at the end of a line of the
	// statement from swallowing the closing parenthesis.
	order := ""
	if orderBy > 0 {
		order = fmt.Sprintf(" ORDER BY %d", orderBy)
		if desc {
			order += " DESC"
		}
	}
	return fmt.Sprintf("SELECT * FROM (\n%s\n) AS %s%s LIMIT %d OFFSET %d", s.body, wrapAlias, order, limit, offset), true
}

// KeepsState is true for a statement that is run for what it leaves in the
// session: a SET (a variable or a setting), or a MySQL SELECT ... INTO @name.
// Without the session, a MySQL variable is NULL in the next statement, which
// then finds no rows and gives no error.
func KeepsState(kind, sql string) bool {
	if scan(kind, sql).first == "set" {
		return true
	}
	if kind != connection.DBMySQL {
		return false
	}
	prev := ""
	for i := 0; ; {
		tok, next, ok := nextToken(kind, sql, i)
		if !ok {
			return false
		}
		if prev == "into" && tok == "@" {
			return true
		}
		prev, i = tok, next
	}
}

// IsCopy is true for a COPY statement. It is refused before it is sent:
// `COPY ... FROM STDIN` makes the server wait for data that nobody sends, so
// the statement would never return, and `COPY ... TO STDOUT` sends its rows
// in a form that is not a result, so they would be lost. COPY to or from a
// file of the server is refused with them; telling it apart needs a parser.
func IsCopy(sql string) bool {
	return strings.EqualFold(firstWord(sql), "copy")
}

// firstWord is the first word of a statement, after white space and
// comments (`-- ...` and `/* ... */`, which PostgreSQL lets nest).
func firstWord(sql string) string {
	for {
		sql = strings.TrimLeft(sql, " \t\r\n\f")
		switch {
		case strings.HasPrefix(sql, "--"):
			_, sql, _ = strings.Cut(sql, "\n")
		case strings.HasPrefix(sql, "/*"):
			depth, i := 1, 2
			for ; depth > 0 && i < len(sql); i++ {
				switch {
				case strings.HasPrefix(sql[i:], "/*"):
					depth++
					i++
				case strings.HasPrefix(sql[i:], "*/"):
					depth--
					i++
				}
			}
			sql = sql[i:]
		default:
			end := strings.IndexFunc(sql, func(r rune) bool { return !unicode.IsLetter(r) && !unicode.IsDigit(r) && r != '_' })
			if end < 0 {
				return sql
			}
			return sql[:end]
		}
	}
}

// quoted is the token nextToken gives for a quoted string or name.
const quoted = "\x00"

// scan tells what the statement sql is, from its tokens (nextToken).
func scan(kind, sql string) stmt {
	var s stmt
	end := 0        // the end of the last token that is not `;`
	prev := ""      // the token before
	opening := true // only `(` so far
	semi := false
	for i := 0; ; {
		tok, next, ok := nextToken(kind, sql, i)
		if !ok {
			break
		}
		i = next
		if tok == ";" {
			semi = true
			continue
		}
		if semi {
			s.multi = true
		}
		if opening && tok != "(" {
			opening = false
			if tok != quoted && isWordByte(tok[0]) {
				s.first = tok
			}
		}
		if prev == "(" && (tok == "insert" || tok == "update" || tok == "delete" || tok == "merge") {
			s.modifying = true
		}
		prev = tok
		end = i
	}
	s.body = sql[:end]
	return s
}

// nextToken reads the token of sql at or after i, as the database kind
// would split it, skipping white space and comments. tok is a word in lower
// case, quoted for a quoted string or name (or a MySQL /*! */, whose inside
// runs), or else one character; next is
// the index after it. ok is false when only white space and comments are
// left.
//
// The comments: `--` to the end of the line (MySQL wants white space after
// it), `#` to the end of the line (MySQL), `/* */` (PostgreSQL lets them
// nest). The quotes: '...' and "..." with a doubled quote inside (MySQL also
// takes a backslash, and so does a PostgreSQL E'...'), `...` (MySQL) and
// $tag$...$tag$ (PostgreSQL).
func nextToken(kind, sql string, i int) (tok string, next int, ok bool) {
	my := kind == connection.DBMySQL
	n := len(sql)
	for i < n {
		c := sql[i]
		switch {
		case c == ' ' || c == '\t' || c == '\n' || c == '\r' || c == '\f' || c == '\v':
			i++
		case c == '-' && i+1 < n && sql[i+1] == '-' && (!my || i+2 == n || sql[i+2] <= ' '),
			c == '#' && my:
			if j := strings.IndexByte(sql[i:], '\n'); j >= 0 {
				i += j + 1
			} else {
				i = n
			}
		case c == '/' && i+1 < n && sql[i+1] == '*':
			// MySQL runs what is inside /*! */ (and /*!50700 */), so it is a
			// part of the statement, not a comment.
			if my && i+2 < n && sql[i+2] == '!' {
				return quoted, skipComment(sql, i, false), true
			}
			i = skipComment(sql, i, !my)
		case c == '\'':
			return quoted, skipQuoted(sql, i, '\'', my), true
		case c == '"':
			return quoted, skipQuoted(sql, i, '"', my), true
		case c == '`' && my:
			return quoted, skipQuoted(sql, i, '`', false), true
		case c == '$' && !my && dollarTag(sql, i) != "":
			tag := dollarTag(sql, i)
			if j := strings.Index(sql[i+len(tag):], tag); j >= 0 {
				return quoted, i + len(tag) + j + len(tag), true
			}
			return quoted, n, true
		case isWordByte(c) && !isDigit(c):
			j := i + 1
			for j < n && (isWordByte(sql[j]) || (!my && sql[j] == '$')) {
				j++
			}
			word := strings.ToLower(sql[i:j])
			// A PostgreSQL E'...' takes a backslash.
			if !my && word == "e" && j < n && sql[j] == '\'' {
				return quoted, skipQuoted(sql, j, '\'', true), true
			}
			return word, j, true
		default:
			return string(c), i + 1, true
		}
	}
	return "", n, false
}

// skipComment is the index after the /* */ comment that starts at i.
func skipComment(sql string, i int, nest bool) int {
	depth := 0
	for i < len(sql) {
		switch {
		case strings.HasPrefix(sql[i:], "/*") && (nest || depth == 0):
			depth++
			i += 2
		case strings.HasPrefix(sql[i:], "*/"):
			depth--
			i += 2
			if depth == 0 {
				return i
			}
		default:
			i++
		}
	}
	return i
}

// skipQuoted is the index after the quoted string or name that starts at i
// with q. A doubled q stands for one; backslash also escapes the next byte.
func skipQuoted(sql string, i int, q byte, backslash bool) int {
	for j := i + 1; j < len(sql); j++ {
		switch {
		case backslash && sql[j] == '\\':
			j++
		case sql[j] == q:
			if j+1 < len(sql) && sql[j+1] == q {
				j++
				continue
			}
			return j + 1
		}
	}
	return len(sql)
}

// dollarTag is the $tag$ that opens a PostgreSQL dollar quote at i, or "".
// `$1` (a parameter) is not one.
func dollarTag(sql string, i int) string {
	j := i + 1
	if j < len(sql) && isDigit(sql[j]) {
		return ""
	}
	for j < len(sql) && isWordByte(sql[j]) {
		j++
	}
	if j < len(sql) && sql[j] == '$' {
		return sql[i : j+1]
	}
	return ""
}

// isWordByte is true for a byte of a word: a letter, a digit, `_`, or a
// byte of a character that is not ASCII.
func isWordByte(c byte) bool {
	return c == '_' || c >= 0x80 || isDigit(c) || (c|0x20 >= 'a' && c|0x20 <= 'z')
}

func isDigit(c byte) bool { return c >= '0' && c <= '9' }
