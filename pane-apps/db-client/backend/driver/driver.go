// Package driver connects `kisui serve` to the databases of the user (MySQL and
// PostgreSQL) and runs SQL on them. It knows nothing of the protocol the
// window speaks (package backend does that) and nothing of the settings files
// (connection.LoadDB reads [[db.connections]]).
//
// The parts:
//
//   - Passwords finds the password of a connection (password.go).
//   - Open logs in and gives a Session; Session.Query runs one statement and
//     gives a Result (postgres.go, mysql.go). To read the rows of a SELECT
//     after its first page, Query runs it wrapped in another SELECT
//     (package statement).
//   - ReadCatalog lists the schemas, tables and columns over a Session
//     (catalog.go), and ReadStructure the columns, indexes and foreign
//     keys of one table (structure.go).
//   - History keeps the statements run on each connection in files
//     (history.go).
//
// A Session is one login of its own, used for a short while and closed. There
// is no pool: what a statement leaves behind in a session (SET, USE, an open
// transaction, a temporary table) must never reach the next statement of
// another tab, and a login nobody uses must not stay open on a production
// database. The one exception is a tab that ran a statement whose only use is
// what it leaves behind (statement.KeepsState): package backend (tab.go) keeps the Session
// for the next statements of that same tab, for a limited time.
package driver

import (
	"context"
	"fmt"
	"time"

	"github.com/mm1995tk/kisui-terminal/pane-apps/db-client/backend/connection"
	"github.com/mm1995tk/kisui-terminal/pane-apps/db-client/backend/statement"
)

// Session is one login to a database. It is not safe for concurrent use.
type Session interface {
	// Query runs one statement and reads its result. sql is sent as it is,
	// with no parameters, and must be one statement: the database refuses
	// several statements in one request.
	//
	// When ctx ends, the database is told to stop the statement and Query
	// returns an *Error of kind KindCancelled.
	//
	// When the session is read-only (connection.DBLogin.ReadOnly), the
	// statement runs in a read-only transaction that is rolled back.
	Query(ctx context.Context, sql string, o QueryOptions) (*Result, error)
	// Settle ends what must not stay open while the session waits for its
	// next statement: an open transaction is committed (with autocommit off,
	// what the statement wrote would be lost otherwise) and locked tables are
	// unlocked. Variables and settings stay.
	Settle(ctx context.Context) error
	// Ping tells whether the login still works.
	Ping(ctx context.Context) error
	// Close logs out. It is safe to call twice.
	Close()
}

// QueryOptions are the limits of one Query.
type QueryOptions struct {
	// MaxRows is the most rows Result.Rows holds. 0 means DefaultMaxRows;
	// more than MaxMaxRows means MaxMaxRows.
	MaxRows int
	// Offset, when above 0, asks for the rows of a SELECT after the first
	// Offset: the statement is run wrapped (package statement), and Query fails with
	// an *Error of kind KindQuery when it cannot be wrapped (Result.Wrappable
	// of the first run tells). A page holds as many rows as the limits here
	// let in.
	Offset int
	// OrderBy, when above 0, sorts the rows of a SELECT by the column at that
	// position (1 is the first column of the result), in descending order when
	// Desc (#377). The statement is run wrapped with an ORDER BY (package statement), so
	// the database sorts all its rows and the pages of Offset follow that
	// order. It fails like Offset when the statement cannot be wrapped.
	OrderBy int
	Desc    bool
	// Schema, when not "", is where the statement looks first for the names
	// it does not qualify with a schema (#378): PostgreSQL puts it before the
	// search_path of the login, MySQL runs USE with it. It is set before
	// the statement, because a statement usually has a login of its own (see
	// the package comment). On a session that ran statements before,
	// it is set only when it differs from the one before, so that a SET
	// search_path or a USE of the user stays.
	Schema string
	// rowLimit, when above 0, is the most rows instead of MaxRows, with no
	// upper bound. Only the queries of this package set it (ReadCatalog),
	// for lists that are long but small per row.
	rowLimit int
}

// The limits of a result. A result goes to the window as one JSON-RPC
// message, so it must stay well under the size of one (rpc.DefaultMaxLine,
// 64 MiB) and small enough for the window to show.
const (
	DefaultMaxRows = 1000
	MaxMaxRows     = 10000
	// maxResultBytes is the most text Result.Rows holds; rows after that are
	// left out like rows after MaxRows.
	maxResultBytes = 8 << 20
	// maxCellBytes is the most text one cell holds; the rest is cut.
	maxCellBytes = 1 << 20
)

func (o QueryOptions) maxRows() int {
	switch {
	case o.rowLimit > 0:
		return o.rowLimit
	case o.MaxRows <= 0:
		return DefaultMaxRows
	case o.MaxRows > MaxMaxRows:
		return MaxMaxRows
	}
	return o.MaxRows
}

// Result is what one statement gave. Its JSON form is the result of the
// request db.query (docs/design/gui-protocol.md).
type Result struct {
	// Columns is empty for a statement that gives no rows (UPDATE, CREATE).
	Columns []Column `json:"columns"`
	// Rows holds each cell as the text the database writes for it (what psql
	// and mysql print), or nil for NULL. Numbers are text too, so that a
	// bigint or a decimal loses no digits on the way to the window. The two
	// exceptions, so that both databases look the same: a PostgreSQL boolean
	// is "true" or "false", and a binary value is "0x" and hexadecimal digits.
	Rows [][]*string `json:"rows"`
	// RowCount is len(Rows).
	RowCount int `json:"rowCount"`
	// Truncated is true when the statement gave more rows than Rows holds.
	Truncated bool `json:"truncated"`
	// Wrappable is true when the statement can be run again wrapped, to get
	// the rows after these (QueryOptions.Offset): it is a SELECT that gave
	// columns, and MySQL can take its columns as a derived table.
	Wrappable bool `json:"wrappable,omitempty"`
	// Offset is QueryOptions.Offset: how many rows of the statement come
	// before Rows.
	Offset int `json:"offset,omitempty"`
	// TruncatedCells is true when a cell was longer than the limit and cut.
	TruncatedCells bool `json:"truncatedCells,omitempty"`
	// RowsAffected is how many rows the statement changed. nil for a
	// statement that only reads.
	RowsAffected *int64 `json:"rowsAffected,omitempty"`
	// ElapsedMs is how long the statement took, from sending it to reading
	// its last row, in milliseconds. Logging in is not counted.
	ElapsedMs float64 `json:"elapsedMs"`
	// LoginKept is true when the login of the statement is kept for the next
	// statements of its tab. Query leaves it false: package backend sets it.
	LoginKept bool `json:"loginKept,omitempty"`
}

// Column is one column of a Result.
type Column struct {
	Name string `json:"name"`
	// Type is the type as the database names it, in lower case: "integer",
	// "character varying(20)", "text[]" (PostgreSQL), "int unsigned",
	// "varchar" (MySQL). It is for showing, not for telling types apart.
	Type string `json:"type"`
	// Kind tells how to read the text of the cells.
	Kind ColumnKind `json:"kind"`
}

// ColumnKind is the coarse sort of a column, the same for both databases.
type ColumnKind string

const (
	// KindNumber: the text is a number (an integer, a decimal or a float;
	// PostgreSQL can also write NaN, Infinity and -Infinity).
	KindNumber ColumnKind = "number"
	// KindBoolean: the text is "true" or "false". Only PostgreSQL has it.
	KindBoolean ColumnKind = "boolean"
	// KindBinary: the text is "0x" and hexadecimal digits.
	KindBinary ColumnKind = "binary"
	// KindText: everything else (strings, dates, JSON, arrays, ...).
	KindText ColumnKind = "text"
)

// ErrorKind tells where an Error came from.
type ErrorKind string

const (
	// KindConnect: the database could not be reached or refused the login
	// for a reason other than the password.
	KindConnect ErrorKind = "connect"
	// KindAuth: the database refused the user or the password.
	KindAuth ErrorKind = "auth"
	// KindQuery: the database refused or failed the statement.
	KindQuery ErrorKind = "query"
	// KindCancelled: the statement was stopped because its context ended.
	KindCancelled ErrorKind = "cancelled"
	// KindLoginClosed: the statement was not run, because the login kept for
	// it is gone or cannot be used for it. It needs a new login.
	KindLoginClosed ErrorKind = "login_closed"
)

// Error is a failure of Open or Query.
type Error struct {
	Kind ErrorKind
	// SQLState is the five characters the database gave, or "".
	SQLState string
	// Message is the database's own words. It is not translated.
	Message string
}

func (e *Error) Error() string { return e.Message }

// connectTimeout is how long logging in may take.
const connectTimeout = 10 * time.Second

// Open logs in to c with password. The error is an *Error: of kind KindAuth
// when the database refused the user or the password, else KindConnect.
func Open(ctx context.Context, c connection.DBLogin, password string) (Session, error) {
	switch c.Kind {
	case connection.DBPostgres:
		return openPostgres(ctx, c, password)
	case connection.DBMySQL:
		return openMySQL(ctx, c, password)
	}
	return nil, &Error{Kind: KindConnect, Message: fmt.Sprintf("unknown kind of database: %q", c.Kind), SQLState: ""}
}

// prepare gives the statement Query sends for sql: sql itself, or sql
// wrapped when o asks for rows after the first or for a sorting. One row more than a page
// holds is asked for, so that Result.Truncated tells whether there is
// another page, and the database stops after it.
func prepare(kind, sql string, o QueryOptions) (string, error) {
	if o.Offset <= 0 && o.OrderBy <= 0 {
		return sql, nil
	}
	wrapped, ok := statement.Wrap(kind, sql, max(o.Offset, 0), o.maxRows()+1, o.OrderBy, o.Desc)
	if !ok {
		return "", &Error{Kind: KindQuery, Message: "only a SELECT can be paged", SQLState: ""}
	}
	return wrapped, nil
}

// finish fills in what Query adds to the result of sql (the statement as
// it was given, not wrapped).
func finish(kind, sql string, o QueryOptions, res *Result) *Result {
	names := make([]string, len(res.Columns))
	for i, c := range res.Columns {
		names[i] = c.Name
	}
	res.Wrappable = statement.Wrappable(kind, sql, names)
	res.Offset = max(o.Offset, 0)
	return res
}

// collector gathers the rows of one result up to the limits, and decides
// what happens to the statement when the result is full.
type collector struct {
	max   int
	bytes int
	res   *Result
	// stop stops the statement. It is called once, when the result is full,
	// and only for a read-only session: there, nothing is lost by stopping.
	// Otherwise the rest of the rows is read and thrown away, because
	// stopping an `UPDATE ... RETURNING` halfway would undo the update while
	// the window shows its first rows.
	stop    func()
	stopped bool
}

// newCollector makes the collector of one statement. stop is nil for a
// session that is not read-only.
func newCollector(o QueryOptions, cols []Column, stop func()) *collector {
	return &collector{
		max: o.maxRows(),
		res: &Result{
			Columns:        cols,
			Rows:           [][]*string{},
			RowCount:       0,
			Truncated:      false,
			Wrappable:      false,
			Offset:         0,
			TruncatedCells: false,
			RowsAffected:   nil,
			ElapsedMs:      0,
			LoginKept:      false,
		},
		stop:    stop,
		bytes:   0,
		stopped: false,
	}
}

// wants is true when the next row is to be given to add. When the result is
// full it is false: the result is marked truncated, and the statement is
// stopped if that is safe (see stop).
func (c *collector) wants() bool {
	if len(c.res.Rows) < c.max && c.bytes < maxResultBytes {
		return true
	}
	c.res.Truncated = true
	if c.stop != nil && !c.stopped {
		c.stopped = true
		c.stop()
	}
	return false
}

// add keeps one row; the caller has asked wants. The cells are already
// text.
func (c *collector) add(row []*string) {
	for _, cell := range row {
		if cell == nil {
			continue
		}
		if len(*cell) > maxCellBytes {
			cut := cutUTF8(*cell, maxCellBytes)
			*cell = cut
			c.res.TruncatedCells = true
		}
		c.bytes += len(*cell)
	}
	c.res.Rows = append(c.res.Rows, row)
	c.res.RowCount = len(c.res.Rows)
}

// stopFor is the stop of newCollector for a session: st.stop when the
// session is read-only, nil otherwise.
func stopFor(readOnly bool, st *stopper) func() {
	if readOnly {
		return st.stop
	}
	return nil
}

// errCancelled is the error of a statement that was stopped because its
// context ended.
func errCancelled() *Error {
	return &Error{Kind: KindCancelled, Message: "the statement was cancelled", SQLState: ""}
}

// Cancelled gives err as cancelled when ctx has ended: whatever a login or
// a statement failed with then, the reason is that it was called off.
func Cancelled(ctx context.Context, err *Error) *Error {
	if ctx.Err() != nil {
		return errCancelled()
	}
	return err
}

// cutUTF8 is the first max bytes of s, shortened so as not to end in the
// middle of a character.
func cutUTF8(s string, max int) string {
	for max > 0 && max < len(s) && s[max]&0xC0 == 0x80 {
		max--
	}
	return s[:max]
}

func elapsedMs(d time.Duration) float64 { return float64(d.Microseconds()) / 1000 }

// replacement stands for the bytes of a value that are not valid UTF-8 (the
// Unicode replacement character).
const replacement = "\uFFFD"
