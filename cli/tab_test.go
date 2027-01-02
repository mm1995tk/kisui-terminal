package cli_test

import (
	"strings"
	"testing"

	"github.com/mm1995tk/kisui-terminal/dict"
)

func TestTabList(t *testing.T) {
	t.Parallel()
	sh := window(t, `{"tabs":[
		{"id":"wabc","name":"repo","kind":"terminal","workspace":"gabcdefghij","workspaceName":"作業用","machine":"local","shown":true,"self":true},
		{"id":"tdef","name":"Docs\tpage","kind":"browser","workspace":"gabcdefghij","workspaceName":"作業用","machine":"local"}
	]}`)
	r := sh.kisui("tab", "list")
	got := strings.Split(strings.TrimRight(r.out, "\n"), "\n")
	if r.code != 0 || len(got) != 3 {
		t.Fatalf("a header and a line for each tab: %+v", r)
	}
	if !strings.HasPrefix(got[1], "* wabc  repo") || !strings.Contains(got[1], "terminal  gabcdefghij 作業用  local") || !strings.HasSuffix(got[1], dict.Current().TabListShown()) {
		t.Errorf("the line of the own tab: %q", got[1])
	}
	if !strings.HasPrefix(got[2], "  tdef  Docs page") || !strings.HasSuffix(got[2], "-") {
		t.Errorf("the line of the browser tab: %q", got[2])
	}
	sh.checkAsked(nil, `{"cmd":"window","command":"tab.list","args":{}}`)

	none := window(t, `{}`)
	args := []string{"tab", "list", "--json", "--workspace", "w"}
	if r := none.kisui(args...); r.out != "{\n  \"tabs\": []\n}\n" {
		t.Errorf("no tabs must be an empty list: %+v", r)
	}
	none.checkAsked(args, `{"cmd":"window","command":"tab.list","args":{"workspace":"w"}}`)
	checkUsage(t, "tab list", dict.Current().TabListUsage(), []string{"extra"}, []string{"--workspace"})
}

func TestTab(t *testing.T) {
	t.Parallel()
	sh := window(t, `{"moved":true}`)
	sh.checkAsks(
		"tab",
		asks{[]string{"rename", "a", "b c"}, `{"cmd":"window","command":"tab.rename","args":{"tab":"a","name":"b c"}}`},
		asks{[]string{"close", "a"}, `{"cmd":"window","command":"tab.close","args":{"tab":"a"}}`},
		asks{[]string{"close", "--force", "a"}, `{"cmd":"window","command":"tab.close","args":{"tab":"a","force":true}}`},
		asks{[]string{"show", "a"}, `{"cmd":"window","command":"tab.show","args":{"tab":"a"}}`},
		asks{[]string{"move", "a", "--up"}, `{"cmd":"window","command":"tab.move","args":{"tab":"a","dir":"up"}}`},
		asks{[]string{"move", "a", "--down"}, `{"cmd":"window","command":"tab.move","args":{"tab":"a","dir":"down"}}`},
		asks{[]string{"move", "a", "--workspace", "w"}, `{"cmd":"window","command":"tab.moveTo","args":{"tab":"a","workspace":"w"}}`},
	)
	d := dict.Current()
	if r := window(t, `{"moved":false}`).kisui("tab", "move", "a", "--up"); r != (result{code: 0, out: "", err: d.TabMoveEdge() + "\n"}) {
		t.Errorf("move at the edge: %+v", r)
	}
	checkUsage(t, "tab rename", d.TabRenameUsage(), []string{"a"}, []string{"a", "b", "c"})
	checkUsage(t, "tab close", d.TabCloseUsage(), nil, []string{"--bogus", "a"})
	checkUsage(t, "tab show", d.TabShowUsage(), []string{""})
	checkUsage(t, "tab move", d.TabMoveUsage(), []string{"a"}, []string{"a", "--up", "--down"}, []string{"a", "--up", "--workspace", "w"}, []string{"--up"})
}
