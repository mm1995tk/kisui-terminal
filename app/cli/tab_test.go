package cli_test

import (
	"strings"
	"testing"

	"github.com/mm1995tk/kisui-terminal/app/cli/clitest"
	"github.com/mm1995tk/kisui-terminal/app/dict"
)

func TestTabList(t *testing.T) {
	t.Parallel()
	sh := clitest.Window(t, `{"tabs":[
		{"id":"wabc","name":"repo","kind":"terminal","workspace":"gabcdefghij","workspaceName":"作業用","machine":"local","shown":true,"self":true},
		{"id":"tdef","name":"Docs\tpage","kind":"browser","workspace":"gabcdefghij","workspaceName":"作業用","machine":"local"}
	]}`)
	r := sh.Kisui("tab", "list")
	got := strings.Split(strings.TrimRight(r.Out, "\n"), "\n")
	if r.Code != 0 || len(got) != 3 {
		t.Fatalf("a header and a line for each tab: %+v", r)
	}
	if !strings.HasPrefix(got[1], "* wabc  repo") || !strings.Contains(got[1], "terminal  gabcdefghij 作業用  local") || !strings.HasSuffix(got[1], dict.Current().TabListShown()) {
		t.Errorf("the line of the own tab: %q", got[1])
	}
	if !strings.HasPrefix(got[2], "  tdef  Docs page") || !strings.HasSuffix(got[2], "-") {
		t.Errorf("the line of the browser tab: %q", got[2])
	}
	sh.CheckAsked(nil, `{"cmd":"window","command":"tab.list","args":{}}`)

	none := clitest.Window(t, `{}`)
	args := []string{"tab", "list", "--json", "--workspace", "w"}
	if r := none.Kisui(args...); r.Out != "{\n  \"tabs\": []\n}\n" {
		t.Errorf("no tabs must be an empty list: %+v", r)
	}
	none.CheckAsked(args, `{"cmd":"window","command":"tab.list","args":{"workspace":"w"}}`)
	clitest.CheckUsage(t, "tab list", dict.Current().TabListUsage(), []string{"extra"}, []string{"--workspace"})
}

func TestTab(t *testing.T) {
	t.Parallel()
	sh := clitest.Window(t, `{"moved":true}`)
	sh.CheckAsks(`{"cmd":"window","command":"tab.rename","args":{"tab":"a","name":"b c"}}`, "tab", "rename", "a", "b c")
	sh.CheckAsks(`{"cmd":"window","command":"tab.close","args":{"tab":"a"}}`, "tab", "close", "a")
	sh.CheckAsks(`{"cmd":"window","command":"tab.close","args":{"tab":"a","force":true}}`, "tab", "close", "--force", "a")
	sh.CheckAsks(`{"cmd":"window","command":"tab.show","args":{"tab":"a"}}`, "tab", "show", "a")
	sh.CheckAsks(`{"cmd":"window","command":"tab.move","args":{"tab":"a","dir":"up"}}`, "tab", "move", "a", "--up")
	sh.CheckAsks(`{"cmd":"window","command":"tab.move","args":{"tab":"a","dir":"down"}}`, "tab", "move", "a", "--down")
	sh.CheckAsks(`{"cmd":"window","command":"tab.moveTo","args":{"tab":"a","workspace":"w"}}`, "tab", "move", "a", "--workspace", "w")
	d := dict.Current()
	if r := clitest.Window(t, `{"moved":false}`).Kisui("tab", "move", "a", "--up"); r != (clitest.Result{Code: 0, Out: "", Err: d.TabMoveEdge() + "\n"}) {
		t.Errorf("move at the edge: %+v", r)
	}
	clitest.CheckUsage(t, "tab rename", d.TabRenameUsage(), []string{"a"}, []string{"a", "b", "c"})
	clitest.CheckUsage(t, "tab close", d.TabCloseUsage(), nil, []string{"--bogus", "a"})
	clitest.CheckUsage(t, "tab show", d.TabShowUsage(), []string{""})
	clitest.CheckUsage(t, "tab move", d.TabMoveUsage(), []string{"a"}, []string{"a", "--up", "--down"}, []string{"a", "--up", "--workspace", "w"}, []string{"--up"})
}
