package driver_test

import (
	"context"
	"encoding/json"
	"reflect"
	"strings"
	"testing"

	"github.com/mm1995tk/kisui-terminal/pane-apps/db-client/backend/connection"
	"github.com/mm1995tk/kisui-terminal/pane-apps/db-client/backend/driver"
	"github.com/mm1995tk/kisui-terminal/pane-apps/db-client/backend/driver/dbtest"
)

// findSchema is the schema named name in cat, or nil.
func findSchema(cat *driver.Catalog, name string) *driver.CatalogSchema {
	for i := range cat.Schemas {
		if cat.Schemas[i].Name == name {
			return &cat.Schemas[i]
		}
	}
	return nil
}

// findTable is the table named name in sc, or nil.
func findTable(sc *driver.CatalogSchema, name string) *driver.CatalogTable {
	for i := range sc.Tables {
		if sc.Tables[i].Name == name {
			return &sc.Tables[i]
		}
	}
	return nil
}

func TestCatalog(t *testing.T) {
	both(t, func(t *testing.T, c connection.DBLogin) {
		// MySQL's user of the tests may only use the database "kisui", which is
		// its schema; PostgreSQL makes schemas of its own.
		schema, empty := "kisui", ""
		s := open(t, c)
		if c.Kind == connection.DBPostgres {
			schema, empty = "cat_full", "cat_empty"
			query(t, s, "DROP SCHEMA IF EXISTS cat_full CASCADE")
			query(t, s, "DROP SCHEMA IF EXISTS cat_empty CASCADE")
			query(t, s, "CREATE SCHEMA cat_full")
			query(t, s, "CREATE SCHEMA cat_empty")
		}
		for _, sql := range []string{
			"DROP VIEW IF EXISTS " + schema + ".cat_v",
			"DROP TABLE IF EXISTS " + schema + ".cat_t",
			"DROP TABLE IF EXISTS " + schema + ".cat_T2",
			"CREATE TABLE " + schema + ".cat_t (id INT, name VARCHAR(20), note TEXT)",
			"CREATE TABLE " + schema + ".cat_T2 (x INT)",
			"CREATE VIEW " + schema + ".cat_v AS SELECT name, id FROM " + schema + ".cat_t",
		} {
			query(t, s, sql)
		}
		cat, err := driver.ReadCatalog(context.Background(), s, c.Kind)
		if err != nil {
			t.Fatal(err)
		}
		if cat.Truncated {
			t.Errorf("truncated")
		}
		for _, sys := range []string{"information_schema", "pg_catalog", "pg_toast", "mysql", "performance_schema", "sys"} {
			if findSchema(cat, sys) != nil {
				t.Errorf("the system schema %s is listed", sys)
			}
		}
		// The default schema is the one of the login: "public" for PostgreSQL,
		// the database of the connection for MySQL.
		wantDefault := "public"
		if c.Kind == connection.DBMySQL {
			wantDefault = "kisui"
		}
		if cat.DefaultSchema == nil || *cat.DefaultSchema != wantDefault {
			t.Errorf("default schema: %v, want %q", cat.DefaultSchema, wantDefault)
		}
		sc := findSchema(cat, schema)
		if sc == nil {
			t.Fatalf("no schema %s: %+v", schema, cat)
		}
		tb := findTable(sc, "cat_t")
		if tb == nil {
			t.Fatalf("no table: %+v", sc)
		}
		want := []driver.CatalogColumn{{"id", "integer"}, {"name", "character varying(20)"}, {"note", "text"}}
		if c.Kind == connection.DBMySQL {
			want = []driver.CatalogColumn{{"id", "int"}, {"name", "varchar(20)"}, {"note", "text"}}
		}
		if tb.Kind != driver.TableKindTable || !reflect.DeepEqual(tb.Columns, want) {
			t.Errorf("table: %+v", tb)
		}
		// A name in another case is a table of its own (PostgreSQL folds the
		// unquoted name to lower case; MySQL on Linux keeps it).
		other := "cat_t2"
		if c.Kind == connection.DBMySQL {
			other = "cat_T2"
		}
		if tb := findTable(sc, other); tb == nil || len(tb.Columns) != 1 {
			t.Errorf("the second table: %+v", sc.Tables)
		}
		v := findTable(sc, "cat_v")
		if v == nil || v.Kind != driver.TableKindView || len(v.Columns) != 2 || v.Columns[0].Name != "name" {
			t.Errorf("view: %+v", v)
		}
		// The type is as the database writes it: the values of an enum and a
		// quoted type name keep their case.
		enumType, enumTable := "enum('Active','INACTIVE')", schema+".cat_e"
		if c.Kind == connection.DBPostgres {
			query(t, s, `CREATE TYPE cat_full."Mood" AS ENUM ('Happy')`)
			query(t, s, `CREATE TABLE cat_full.cat_e (m cat_full."Mood")`)
			enumType = `cat_full."Mood"`
		} else {
			query(t, s, "DROP TABLE IF EXISTS "+enumTable)
			query(t, s, "CREATE TABLE "+enumTable+" (m ENUM('Active','INACTIVE'))")
		}
		cat, err = driver.ReadCatalog(context.Background(), s, c.Kind)
		if err != nil {
			t.Fatal(err)
		}
		if tb := findTable(findSchema(cat, schema), "cat_e"); tb == nil || !reflect.DeepEqual(tb.Columns, []driver.CatalogColumn{{"m", enumType}}) {
			t.Errorf("enum: %+v", tb)
		}
		if empty != "" {
			if e := findSchema(cat, empty); e == nil || len(e.Tables) != 0 {
				t.Errorf("the empty schema: %+v", e)
			}
		}
	})
}

// With no default schema, DefaultSchema is nil and the JSON has null: a
// PostgreSQL login whose search_path names no schema that exists. (MySQL is
// not tested: its user of the tests may only use "kisui", and a login that
// names no database needs another user.)
func TestCatalogNoDefaultSchema(t *testing.T) {
	c := dbtest.Login(dbtest.Postgres(t))
	s := open(t, c)
	query(t, s, "SET search_path = kisui_no_such_schema")
	cat, err := driver.ReadCatalog(context.Background(), s, c.Kind)
	if err != nil {
		t.Fatal(err)
	}
	if cat.DefaultSchema != nil {
		t.Errorf("default schema: %q", *cat.DefaultSchema)
	}
	b, err := json.Marshal(cat)
	if err != nil || !strings.Contains(string(b), `"defaultSchema":null`) {
		t.Errorf("%s, %v", b, err)
	}
}

// The catalog is read on a read-only connection too.
func TestCatalogReadOnly(t *testing.T) {
	both(t, func(t *testing.T, c connection.DBLogin) {
		c.ReadOnly = true
		cat, err := driver.ReadCatalog(context.Background(), open(t, c), c.Kind)
		if err != nil || len(cat.Schemas) == 0 {
			t.Errorf("%+v, %v", cat, err)
		}
	})
}

// rowsSession is a login whose first statement gives res, and the others no rows.
type rowsSession struct {
	driver.Session
	res *driver.Result
}

func (s *rowsSession) Query(context.Context, string, driver.QueryOptions) (*driver.Result, error) {
	res := s.res
	s.res = new(driver.Result)
	return res, nil
}

// The groups of the list stay apart even when the database does not give their
// rows together.
func TestCatalogGroups(t *testing.T) {
	p := func(s string) *string { return &s }
	res := new(driver.Result)
	res.Truncated = true
	res.Rows = [][]*string{
		{p("a"), p("t"), p("r"), p("x"), p("integer")},
		{p("b"), nil, nil, nil, nil},
		{p("a"), p("v"), p("v"), nil, nil},
		{p("a"), p("t"), p("r"), p("y"), p("text")},
	}
	cat, err := driver.ReadCatalog(context.Background(), &rowsSession{Session: nil, res: res}, connection.DBPostgres)
	if err != nil {
		t.Fatal(err)
	}
	want := &driver.Catalog{Truncated: true, Schemas: []driver.CatalogSchema{
		{Name: "a", Tables: []driver.CatalogTable{
			{Name: "t", Kind: driver.TableKindTable, Columns: []driver.CatalogColumn{{Name: "x", Type: "integer"}, {Name: "y", Type: "text"}}},
			{Name: "v", Kind: driver.TableKindView, Columns: []driver.CatalogColumn{}},
		}},
		{Name: "b", Tables: []driver.CatalogTable{}},
	}, DefaultSchema: nil}
	if !reflect.DeepEqual(cat, want) {
		t.Errorf("got  %+v\nwant %+v", cat, want)
	}
}
