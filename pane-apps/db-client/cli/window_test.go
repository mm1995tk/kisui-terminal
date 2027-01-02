package cli_test

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/mm1995tk/kisui-terminal/app/cli/clitest"
	"github.com/mm1995tk/kisui-terminal/app/dict"
)

// checkWrong checks that each of commands prints only usage, as a wrong
// argument, and asks the window for nothing.
func checkWrong(t *testing.T, usage string, commands ...[]string) {
	t.Helper()
	sh := clitest.Window(t, `{}`)
	for _, args := range commands {
		if r := sh.Kisui(args...); r != (clitest.Result{Code: 2, Out: "", Err: usage + "\n"}) {
			t.Errorf("kisui %q: %+v, want the usage", args, r)
		}
	}
	if got := sh.Requests(); len(got) != 0 {
		t.Errorf("wrong arguments asked for %q", got)
	}
}

func TestDBTab(t *testing.T) {
	t.Parallel()
	sh := clitest.Window(t, `{"moved":true}`)
	sh.CheckAsks(`{"cmd":"window","command":"db.refresh","args":{"tab":"t"}}`, "db", "refresh", "t")
	sh.CheckAsks(`{"cmd":"window","command":"db.page","args":{"tab":"t","dir":"next"}}`, "db", "page", "t", "--next")
	sh.CheckAsks(`{"cmd":"window","command":"db.page","args":{"tab":"t","dir":"prev"}}`, "db", "page", "t", "--prev")
	sh.CheckAsks(`{"cmd":"window","command":"db.view","args":{"tab":"t","view":"data"}}`, "db", "view", "t", "data")
	sh.CheckAsks(`{"cmd":"window","command":"db.view","args":{"tab":"t","view":"structure"}}`, "db", "view", "t", "structure")
	sh.CheckAsks(`{"cmd":"window","command":"db.result","args":{"tab":"t","to":"next"}}`, "db", "result", "t", "--next")
	sh.CheckAsks(`{"cmd":"window","command":"db.result","args":{"tab":"t","to":"close"}}`, "db", "result", "t", "--close")
	d := dict.Current()
	if r := clitest.Window(t, `{"moved":false}`).Kisui("db", "result", "t", "--prev"); r != printed("", d.DBResultEdge()+"\n") {
		t.Errorf("result at the edge: %+v", r)
	}
	clitest.CheckUsage(t, "db refresh", d.DBRefreshUsage(), []string{""})
	clitest.CheckUsage(t, "db page", d.DBPageUsage(), []string{"tab"}, []string{"tab", "--next", "--prev"})
	clitest.CheckUsage(t, "db view", d.DBViewUsage(), []string{"tab", "both"})
	checkWrong(t, d.DBResultUsage(), []string{"db", "result", "tab"}, []string{"db", "result", "tab", "--next", "--close"})
}

// The commands that print what the window answers.
func TestDBOpenAndElevateEnd(t *testing.T) {
	t.Parallel()
	d := dict.Current()
	for _, c := range []struct {
		args                 []string
		request, result, out string
	}{
		{[]string{"db", "open", "shop"}, `{"cmd":"window","command":"db.open","args":{"connection":"shop"}}`, `{"id":"tabc"}`, "tabc"},
		{
			[]string{"db", "open", "--variant", "prod", "--workspace=w", "shop"},
			`{"cmd":"window","command":"db.open","args":{"connection":"shop","variant":"prod","workspace":"w"}}`, `{"id":"tabc"}`, "tabc",
		},
		{[]string{"db", "elevate-end", "t"}, `{"cmd":"window","command":"db.elevateEnd","args":{"tab":"t"}}`, `{"ended":"human"}`, d.DBElevateEndDone("human")},
	} {
		sh := clitest.Window(t, c.result)
		if r := sh.Kisui(c.args...); r != printed(c.out+"\n", "") {
			t.Errorf("kisui %q: %+v", c.args, r)
		}
		sh.CheckAsked(c.args, c.request)
	}
	clitest.CheckUsage(t, "db open", d.DBOpenUsage(), nil, []string{"a", "b"})
	checkWrong(t, d.DBElevateEndUsage(), []string{"db", "elevate-end"})
}

// The result goes to stdout, or to a new file: one that exists is not replaced.
func TestDBExport(t *testing.T) {
	t.Parallel()
	d := dict.Current()
	sh := clitest.Window(t, `{"text":"a\n1\n","rows":1,"truncated":true,"truncatedCells":true}`)
	args := []string{"db", "export", "t", "--format", "csv"}
	cut := d.DBExportTruncated() + "\n" + d.DBExportTruncatedCells() + "\n"
	if r := sh.Kisui(args...); r != printed("a\n1\n", cut) {
		t.Errorf("to stdout: %+v", r)
	}
	sh.CheckAsked(args, `{"cmd":"window","command":"db.export","args":{"tab":"t","format":"csv"}}`)
	if r := sh.Kisui(append(args, "--out", "out.csv")...); r != printed("", d.DBExportSaved(1, "out.csv")+"\n"+cut) {
		t.Errorf("to a file: %+v", r)
	}
	path := filepath.Join(sh.Cwd, "out.csv")
	if b, err := os.ReadFile(path); err != nil || string(b) != "a\n1\n" {
		t.Errorf("the file: %q %v", b, err)
	}
	if err := os.WriteFile(path, []byte("mine"), 0o600); err != nil {
		t.Fatal(err)
	}
	if r := sh.Kisui(append(args, "--out", "out.csv")...); r.Code != 1 || r.Out != "" || !strings.Contains(r.Err, d.DBExportExists("out.csv")) {
		t.Errorf("to a file that exists: %+v", r)
	}
	if b, _ := os.ReadFile(path); string(b) != "mine" {
		t.Errorf("the file changed: %q", b)
	}
	clitest.CheckUsage(t, "db export", d.DBExportUsage(), []string{"tab"}, []string{"tab", "--format", "xml"})
}

func TestDBHistory(t *testing.T) {
	t.Parallel()
	sh := clitest.Window(t, `{"entries":[{"sql":"SELECT 1\nFROM t","at":"2026-01-02T03:04:05.678Z","ok":true,"actor":"agent"},{"sql":"SELEC","at":"x","ok":false}]}`)
	args := []string{"db", "history", "t"}
	r := sh.Kisui(args...)
	rows := strings.Split(r.Out, "\n")
	if got := clitest.Lines(r.Out); r.Code != 0 || len(got) != 3 || got[1] != `2026-01-02 03:04:05 yes agent SELECT 1\nFROM t` || got[2] != "x no - SELEC" {
		t.Fatalf("one line per statement, with who ran it: %+v", r)
	}
	// the heading is aligned with the columns under it
	if strings.Index(rows[0], "BY") != strings.Index(rows[1], "agent") {
		t.Errorf("the heading and the rows do not line up:\n%s", r.Out)
	}
	sh.CheckAsked(args, `{"cmd":"window","command":"db.history","args":{"tab":"t"}}`)
	none := clitest.Window(t, `{}`)
	if r := none.Kisui(args...); r != printed("", dict.Current().DBHistoryNone()+"\n") {
		t.Errorf("none: %+v", r)
	}
	if r := none.Kisui(append(args, "--json")...); r != printed("{\n  \"entries\": []\n}\n", "") {
		t.Errorf("none, --json: %+v", r)
	}
	clitest.CheckUsage(t, "db history", dict.Current().DBHistoryUsage(), nil)
}
