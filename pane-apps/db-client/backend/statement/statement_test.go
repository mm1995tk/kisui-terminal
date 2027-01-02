package statement_test

import (
	"strings"
	"testing"

	"github.com/mm1995tk/kisui-terminal/pane-apps/db-client/backend/connection"
	"github.com/mm1995tk/kisui-terminal/pane-apps/db-client/backend/statement"
)

const pg, my = connection.DBPostgres, connection.DBMySQL

// What is wrapped is one SELECT without the `;`, the white space and the comments
// after it. Any other statement is not.
func TestWrapBody(t *testing.T) {
	for _, c := range []struct {
		kind, sql string
		body      string // "" when it is not wrapped
	}{
		{pg, "SELECT 1", "SELECT 1"},
		{pg, "  select 1 ;  ", "  select 1"},
		{pg, "SELECT 1;;\n-- the end", "SELECT 1"},
		{pg, "-- a note\n/* and /* a nested */ one */ Select 1", "-- a note\n/* and /* a nested */ one */ Select 1"},
		{pg, "((SELECT 1) UNION (SELECT 2))", "((SELECT 1) UNION (SELECT 2))"},
		{pg, "SELECT 1; SELECT 2", ""},
		// A ; inside a string, a quoted name, a comment or a dollar quote ends nothing.
		{pg, `SELECT ';', ";" /* ; */ -- ;`, `SELECT ';', ";"`},
		{pg, "SELECT $$;$$, $x$ ; $$ $x$, 'it''s;'", "SELECT $$;$$, $x$ ; $$ $x$, 'it''s;'"},
		{pg, `SELECT E'\';', 1`, `SELECT E'\';', 1`},
		{pg, "SELECT $1", "SELECT $1"},
		{my, `SELECT '\';', "\";", ` + "`;`" + ` # ;`, `SELECT '\';', "\";", ` + "`;`"},
		// In MySQL `--` needs white space after it, and /* */ does not nest.
		{my, "SELECT 1--1", "SELECT 1--1"},
		{my, "SELECT 1 /* a /* b */ ;", "SELECT 1"},
		// MySQL runs what is inside /*! */: it stays in the statement.
		{my, "SELECT a FROM t /*!50700 WHERE a > 0 */ ;", "SELECT a FROM t /*!50700 WHERE a > 0 */"},
		{pg, "SELECT a FROM t /*! WHERE a > 0 */", "SELECT a FROM t"},
		// In PostgreSQL # is an operator.
		{pg, "SELECT 5 # 3", "SELECT 5 # 3"},
		{pg, "WITH d AS (DELETE FROM t RETURNING *) SELECT * FROM d", ""},
		{pg, "WITH d AS MATERIALIZED (SELECT * FROM t FOR UPDATE) SELECT * FROM d", "WITH d AS MATERIALIZED (SELECT * FROM t FOR UPDATE) SELECT * FROM d"},
		{pg, `"select"`, ""},
		{pg, "SHOW search_path", ""},
		{pg, "", ""},
	} {
		want := ""
		if c.body != "" {
			want = "SELECT * FROM (\n" + c.body + "\n) AS q LIMIT 11 OFFSET 10"
		}
		if got, ok := statement.Wrap(c.kind, c.sql, 10, 11, 0, false); got != want || ok != (c.body != "") {
			t.Errorf("%s %q:\n got %q %v\nwant %q", c.kind, c.sql, got, ok, want)
		}
	}
}

func TestWrappable(t *testing.T) {
	for _, c := range []struct {
		kind, sql string
		columns   []string
		want      bool
	}{
		{pg, "SELECT * FROM t", []string{"a"}, true},
		{my, "/* x */ (SELECT * FROM t);", []string{"a"}, true},
		{pg, "WITH x AS (SELECT 1 AS a) SELECT * FROM x", []string{"a"}, true},
		{pg, "WITH d AS (DELETE FROM t RETURNING *) SELECT * FROM d", []string{"a"}, false},
		{pg, "SHOW search_path", []string{"search_path"}, false},
		{my, "EXPLAIN SELECT 1", []string{"id"}, false},
		{pg, "DELETE FROM t RETURNING *", []string{"a"}, false},
		{pg, "INSERT INTO t SELECT 1", nil, false},
		// A SELECT that gives no columns (SELECT ... INTO).
		{pg, "SELECT * INTO u FROM t", nil, false},
		{pg, "SELECT 1; SELECT 2", []string{"a"}, false},
		// MySQL refuses two columns of one name in a derived table; PostgreSQL does not.
		{my, "SELECT * FROM a JOIN b USING (x)", []string{"id", "ID"}, false},
		{pg, "SELECT * FROM a, b", []string{"id", "id"}, true},
	} {
		if got := statement.Wrappable(c.kind, c.sql, c.columns); got != c.want {
			t.Errorf("%s %q %v: got %v", c.kind, c.sql, c.columns, got)
		}
	}
}

func TestWrap(t *testing.T) {
	got, ok := statement.Wrap(pg, "SELECT 1 -- one;\n;", 1000, 1001, 0, false)
	want := "SELECT * FROM (\nSELECT 1\n) AS q LIMIT 1001 OFFSET 1000"
	if !ok || got != want {
		t.Errorf("got %q, %v", got, ok)
	}
	// A comment at the end of the last line does not swallow the parenthesis.
	got, _ = statement.Wrap(my, "SELECT 1 -- one", 5, 6, 0, false)
	if !strings.HasPrefix(got, "SELECT * FROM (\nSELECT 1\n)") {
		t.Errorf("got %q", got)
	}
	if _, ok := statement.Wrap(my, "SHOW TABLES", 5, 6, 0, false); ok {
		t.Error("SHOW was wrapped")
	}
	// A sorting is an ORDER BY of the position of the column, for either database.
	for _, c := range []struct {
		kind    string
		orderBy int
		desc    bool
		want    string
	}{
		{pg, 2, false, "SELECT * FROM (\nSELECT 1, 2\n) AS q ORDER BY 2 LIMIT 11 OFFSET 0"},
		{my, 1, true, "SELECT * FROM (\nSELECT 1, 2\n) AS q ORDER BY 1 DESC LIMIT 11 OFFSET 20"},
	} {
		offset := 0
		if c.desc {
			offset = 20
		}
		got, ok := statement.Wrap(c.kind, "SELECT 1, 2;", offset, 11, c.orderBy, c.desc)
		if !ok || got != c.want {
			t.Errorf("%s: got %q, %v; want %q", c.kind, got, ok, c.want)
		}
	}
}

func TestKeepsState(t *testing.T) {
	for _, x := range []struct {
		kind, sql string
		want      bool
	}{
		{my, "SET @x = 1", true},
		{my, "-- the shop\nset @x := 'a', @y = 2;", true},
		{my, "SELECT max(id) INTO @x FROM t", true},
		{my, "SELECT * FROM t WHERE id = @x", false},
		{my, "SELECT 'into @x'", false},
		{my, "UPDATE t SET a = 1", false},
		{my, "INSERT INTO t SELECT @x", false},
		{pg, "SET search_path TO shop", true},
		{pg, "SELECT 1", false},
		{pg, "UPDATE t SET a = 1", false},
		{pg, "", false},
	} {
		if got := statement.KeepsState(x.kind, x.sql); got != x.want {
			t.Errorf("%s %q: %v", x.kind, x.sql, got)
		}
	}
}

// COPY is told apart by its first word, after white space and comments.
func TestIsCopy(t *testing.T) {
	for sql, want := range map[string]bool{
		"COPY t FROM STDIN":                true,
		"  copy t TO STDOUT":               true,
		"copy":                             true,
		"-- load\nCopy t":                  true,
		"/* a /* b */ c */copy":            true,
		"":                                 false,
		"  select 1":                       false,
		"--copy":                           false,
		"/* open copy":                     false,
		"copy_table":                       false,
		"SELECT 'copy' AS copy /* COPY */": false,
	} {
		if got := statement.IsCopy(sql); got != want {
			t.Errorf("%q: %v", sql, got)
		}
	}
}
