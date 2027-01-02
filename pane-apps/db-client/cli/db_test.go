package cli_test

import (
	"fmt"
	"slices"
	"strings"
	"testing"

	"github.com/mm1995tk/kisui-terminal/app/cli/clitest"
	"github.com/mm1995tk/kisui-terminal/app/core/panecmd"
	"github.com/mm1995tk/kisui-terminal/app/dict"
)

// answer is the reply of kisui serve with the result db.
func answer(db string) string { return `{"ok":true,"db":` + db + `}` }

// printed is a command that went well, with what it prints on stdout and stderr.
func printed(out, notes string) clitest.Result {
	return clitest.Result{Code: 0, Out: out, Err: notes}
}

func TestDBConnections(t *testing.T) {
	t.Parallel()
	sh := clitest.InPane(t, answer(`{"connections": [
		{"name": "shop", "variant": "prod", "kind": "postgres", "host": "db.example.com", "port": 5432, "user": "app", "database": "shop", "agent": {"run": "free", "propose": true, "elevated": {"from": "reader", "until": "2026-01-01T00:00:00Z", "remainingSeconds": 725}}},
		{"name": "local", "variant": "", "kind": "mysql", "host": "/run/mysqld/mysqld.sock", "port": 3306, "user": "me", "database": "", "agent": {"run": "none", "propose": false}}
	], "problems": ["config.toml: db.connections[2].kind: must be one of postgres, mysql"]}`))
	want := "" +
		"NAME   VARIANT  KIND      HOST                     DATABASE  RUN   PROPOSE  ELEVATED\n" +
		"shop   prod     postgres  db.example.com:5432      shop      free  yes      13m left\n" +
		"local  -        mysql     /run/mysqld/mysqld.sock  -         none  no       -\n"
	if r := sh.Kisui("db", "connections"); r != printed(want, "config.toml: db.connections[2].kind: must be one of postgres, mysql\n") {
		t.Errorf("got %+v, want\n%s", r, want)
	}
	sh.CheckAsked([]string{"db", "connections"}, `{"cmd":"db-connections"}`)

	none := clitest.InPane(t, answer(`{"connections":[],"problems":[]}`))
	if r := none.Kisui("db", "connections"); r != printed("", dict.Current().DBConnectionsNone()+"\n") {
		t.Errorf("no connections: %+v", r)
	}
	if r := none.Kisui("db", "connections", "--json"); r != printed("{\n  \"connections\": [],\n  \"problems\": []\n}\n", "") {
		t.Errorf("--json: %+v", r)
	}
	clitest.CheckUsage(t, "db connections", dict.Current().DBConnectionsUsage(), []string{"shop"}, []string{"--variant", "a"}, []string{"--json", "--json"}, []string{"--json=1"})
}

// The time that is left of a permission is in seconds under a minute, else in
// minutes, rounded up.
func TestDBConnectionsElevated(t *testing.T) {
	t.Parallel()
	var conns, want []string
	for _, c := range []struct {
		seconds int
		left    string
	}{{-3, "0s"}, {0, "0s"}, {45, "45s"}, {60, "1m"}, {61, "2m"}, {725, "13m"}, {3600, "1h"}, {3601, "1h1m"}, {5400, "1h30m"}} {
		conns = append(conns, fmt.Sprintf(`{"name":"a","agent":{"elevated":{"remainingSeconds":%d}}}`, c.seconds))
		want = append(want, dict.Current().DBConnectionsElevated(c.left))
	}
	r := clitest.InPane(t, answer(`{"connections":[`+strings.Join(conns, ",")+`]}`)).Kisui("db", "connections")
	rows := strings.Split(strings.TrimSuffix(r.Out, "\n"), "\n")
	if len(rows) != len(want)+1 {
		t.Fatalf("%+v", r)
	}
	at := strings.Index(rows[0], "ELEVATED")
	var got []string
	for _, row := range rows[1:] {
		got = append(got, row[at:])
	}
	if !slices.Equal(got, want) {
		t.Errorf("got %q, want %q", got, want)
	}
}

const catalog = `{"schemas": [
	{"name": "audit", "tables": [{"name": "users", "kind": "view", "columns": [{"name": "id", "type": "integer"}]}]},
	{"name": "empty", "tables": []},
	{"name": "public", "tables": [
		{"name": "orders", "kind": "table", "columns": [{"name": "id", "type": "bigint"}]},
		{"name": "users", "kind": "table", "columns": [{"name": "id", "type": "integer"}, {"name": "name", "type": "character varying(20)"}]}
	]}
], "defaultSchema": "public", "truncated": false}`

func TestDBSchema(t *testing.T) {
	t.Parallel()
	sh := clitest.InPane(t, answer(catalog))
	want := "" +
		"SCHEMA  TABLE   KIND   COLUMNS\n" +
		"audit   users   view   1\n" +
		"public  orders  table  1\n" +
		"public  users   table  2\n"
	args := []string{"db", "schema", "shop"}
	if r := sh.Kisui(args...); r != printed(want, "") {
		t.Errorf("tables: %+v, want\n%s", r, want)
	}
	sh.CheckAsked(args, `{"cmd":"db-schema","connection":"shop"}`)

	// a bare name is the table of every schema that has it; schema.name is one table
	audit := "audit.users (view)\n id  integer\n"
	public := "public.users (table)\n id    integer\n name  character varying(20)\n"
	if r := sh.Kisui("db", "schema", "shop", "users"); r != printed(audit+"\n"+public, "") {
		t.Errorf("users: %+v", r)
	}
	sh.Requests()
	args = []string{"db", "schema", "--variant", "prod", "shop", "public.users"}
	if r := sh.Kisui(args...); r != printed(public, "") {
		t.Errorf("public.users: %+v", r)
	}
	sh.CheckAsked(args, `{"cmd":"db-schema","connection":"shop","variant":"prod"}`)
	if r := sh.Kisui("db", "schema", "shop", "nope"); r.Code != 1 || r.Out != "" || !strings.Contains(r.Err, dict.Current().DBSchemaNoTable("nope")) {
		t.Errorf("nope: %+v", r)
	}
	if r := sh.Kisui("db", "schema", "--json", "shop", "orders"); r.Code != 0 || !strings.Contains(r.Out, `"name": "orders"`) || strings.Contains(r.Out, `"users"`) {
		t.Errorf("--json: %+v", r)
	}
	clitest.CheckUsage(t, "db schema", dict.Current().DBSchemaUsage(), nil, []string{"shop", "a", "b"}, []string{"shop", ""}, []string{"--max-rows", "3", "shop"}, []string{"--machine", "dev", "shop"})
}

func TestDBQueryArgs(t *testing.T) {
	t.Parallel()
	sh := clitest.InPane(t, answer(`{"columns":[],"rows":[]}`))
	for _, c := range []struct {
		args    []string
		request string
	}{
		{[]string{"shop", "SELECT 1"}, `{"cmd":"db-query","connection":"shop","sql":"SELECT 1","maxRows":100}`},
		{[]string{"--variant", "prod", "shop", "SELECT 1"}, `{"cmd":"db-query","connection":"shop","variant":"prod","sql":"SELECT 1","maxRows":100}`},
		{[]string{"shop", "--max-rows", "10000", "x"}, `{"cmd":"db-query","connection":"shop","sql":"x","maxRows":10000}`},
		// "-" is the SQL from stdin
		{[]string{"shop", "--variant=prod", "--max-rows=5", "-"}, `{"cmd":"db-query","connection":"shop","variant":"prod","sql":"SELECT 2\n","maxRows":5}`},
		// after "--", a word that starts with "-" is not a flag (an SQL comment)
		{[]string{"shop", "--", "-- a comment\nSELECT 1"}, `{"cmd":"db-query","connection":"shop","sql":"-- a comment\nSELECT 1","maxRows":100}`},
		{[]string{"shop", "--", "--json"}, `{"cmd":"db-query","connection":"shop","sql":"--json","maxRows":100}`},
	} {
		args := append([]string{"db", "query"}, c.args...)
		cmd := sh.Command(args...)
		cmd.Stdin = strings.NewReader("SELECT 2\n")
		if r := sh.Run(cmd); r != printed(dict.Current().DBQueryDone()+"\n", "") {
			t.Errorf("kisui %q: %+v", args, r)
		}
		sh.CheckAsked(args, c.request)
	}
	good := []string{"shop", "SELECT 1"}
	clitest.CheckUsage(
		t, "db query", dict.Current().DBQueryUsage(),
		nil, []string{"shop"}, []string{"shop", ""}, []string{"", "SELECT 1"}, append(good, "SELECT 2"), append(good, "--json", "--json"), append(good, "--json=1"),
		append(good, "--variant"), append(good, "--variant", " "), append(good, "--max-rows", "0"), append(good, "--max-rows", "10001"), append(good, "--max-rows", "x"),
		append(good, "--machine", "dev"), append(good, "-x"),
	)
}

func TestDBQueryResult(t *testing.T) {
	t.Parallel()
	d := dict.Current()
	for what, c := range map[string]struct {
		result string
		want   clitest.Result
	}{
		"rows, and more of them": {
			`{"columns":[{"name":"id"},{"name":"名前"},{"name":"note"}],"rows":[["1","あい",null],["20","","a\tb\nc\\d\u0001"]],"truncated":true,"truncatedCells":true}`,
			printed("id  名前  note\n1   あい  NULL\n20        a\\tb\\nc\\\\d\\u0001\n", d.DBQueryMore(2)+"\n"+d.DBQueryCells()+"\n"),
		},
		"a statement that changes rows": {`{"columns":[],"rows":[],"rowsAffected":3}`, printed("3 rows changed\n", "")},
		"no rows and no count":          {`{"columns":[],"rows":[]}`, printed("done\n", "")},
		"an empty table":                {`{"columns":[{"name":"a"}],"rows":[]}`, printed("a\n", "(0 rows)\n")},
	} {
		if r := clitest.InPane(t, answer(c.result)).Kisui("db", "query", "shop", "SELECT 1"); r != c.want {
			t.Errorf("%s: %+v, want %+v", what, r, c.want)
		}
	}
	// --json has the values as they are
	r := clitest.InPane(t, answer(`{"columns":[{"name":"a"}],"rows":[["a\tb"]]}`)).Kisui("db", "query", "--json", "shop", "SELECT 1")
	if r.Code != 0 || !strings.Contains(r.Out, `"a\tb"`) || r.Err != "" {
		t.Errorf("--json: %+v", r)
	}
}

func TestDBPropose(t *testing.T) {
	t.Parallel()
	sh := clitest.InPane(t, `{"ok":true}`)
	args := []string{"db", "propose", "--variant", "prod", "shop", "SELECT 1"}
	if r := sh.Kisui(args...); r != printed(dict.Current().DBProposeDone()+"\n", "") {
		t.Errorf("%+v", r)
	}
	sh.CheckAsked(args, `{"cmd":"db-propose","connection":"shop","variant":"prod","sql":"SELECT 1"}`)
	clitest.CheckUsage(t, "db propose", dict.Current().DBProposeUsage(), []string{"shop"}, []string{"--json", "shop", "SELECT 1"}, []string{"--max-rows", "5", "shop", "SELECT 1"})
}

// A failure the agent cannot get around says what to do instead.
func TestDBRefused(t *testing.T) {
	t.Parallel()
	d := dict.Current()
	for _, c := range []struct{ name, code, hint string }{
		{"query", panecmd.CodeDenied, d.DBHintDenied()},
		{"propose", panecmd.CodeDenied, d.DBHintDeniedPropose()},
		{"schema", panecmd.CodePasswordRequired, d.DBHintPassword()},
		{"query", panecmd.CodeNotFound, d.DBHintNotFound()},
		{"propose", panecmd.CodeDeclined, ""},
		{"query", "", ""},
	} {
		want := "kisui db " + c.name + ": nope\n"
		if c.hint != "" {
			want += c.hint + "\n"
		}
		sh := clitest.InPane(t, `{"ok":false,"error":"nope","code":"`+c.code+`"}`)
		if r := sh.Kisui("db", c.name, "shop", "users"); r != (clitest.Result{Code: 1, Out: "", Err: want}) {
			t.Errorf("%s %q: %+v, want %q", c.name, c.code, r, want)
		}
	}
	for _, sh := range []*clitest.Shell{clitest.Outside(t), clitest.InPane(t, `{"ok":false,"code":"`+panecmd.CodeNotInPane+`"}`)} {
		for _, args := range [][]string{{"connections"}, {"schema", "shop"}, {"query", "shop", "SELECT 1"}, {"propose", "shop", "SELECT 1"}} {
			if r := sh.Kisui(append([]string{"db"}, args...)...); r != (clitest.Result{Code: 1, Out: "", Err: d.PaneOutside() + "\n"}) {
				t.Errorf("kisui db %q outside a pane: %+v", args, r)
			}
		}
	}
}
