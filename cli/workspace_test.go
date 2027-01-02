package cli_test

import (
	"testing"

	"github.com/mm1995tk/kisui-terminal/dict"
)

func TestWorkspaceList(t *testing.T) {
	t.Parallel()
	sh := window(t, `{"workspaces":[
		{"id":"gabcdefghij","name":"作業用","tabs":3,"current":true,"self":true},
		{"id":"gklmnopqrst","name":"empty","tabs":0}
	]}`)
	r := sh.kisui("workspace", "list")
	got := lines(r.out)
	if r.code != 0 || len(got) != 3 {
		t.Fatalf("a header and a line for each workspace: %+v", r)
	}
	if got[1] != "* gabcdefghij 作業用 3 "+dict.Current().WorkspaceListCurrent() {
		t.Errorf("the line of the own workspace: %q", got[1])
	}
	if got[2] != "gklmnopqrst empty 0 -" {
		t.Errorf("a workspace with no tab is listed: %q", got[2])
	}
	sh.checkAsked(nil, `{"cmd":"window","command":"workspace.list","args":{}}`)
	if r := window(t, `{}`).kisui("workspace", "list", "--json"); r.out != "{\n  \"workspaces\": []\n}\n" {
		t.Errorf("no workspaces must be an empty list: %+v", r)
	}
	checkUsage(t, "workspace list", dict.Current().WorkspaceListUsage(), []string{"extra"})
}

func TestWorkspaceNew(t *testing.T) {
	t.Parallel()
	sh := window(t, `{"id":"gabcdefghij"}`)
	args := []string{"workspace", "new", ""}
	if r := sh.kisui(args...); r != (result{code: 0, out: "gabcdefghij\n", err: ""}) {
		t.Errorf("%+v", r)
	}
	sh.checkAsked(args, `{"cmd":"window","command":"workspace.new","args":{"name":""}}`)
	checkUsage(t, "workspace new", dict.Current().WorkspaceNewUsage(), nil, []string{"a", "b"})
}

func TestWorkspace(t *testing.T) {
	t.Parallel()
	sh := window(t, `{"moved":true}`)
	sh.checkAsks(
		"workspace",
		asks{[]string{"rename", "a", ""}, `{"cmd":"window","command":"workspace.rename","args":{"workspace":"a","name":""}}`},
		asks{[]string{"close", "a"}, `{"cmd":"window","command":"workspace.close","args":{"workspace":"a"}}`},
		asks{[]string{"close", "a", "--force"}, `{"cmd":"window","command":"workspace.close","args":{"workspace":"a","force":true}}`},
		asks{[]string{"show", "a"}, `{"cmd":"window","command":"workspace.show","args":{"workspace":"a"}}`},
		asks{[]string{"move", "a", "--up"}, `{"cmd":"window","command":"workspace.move","args":{"workspace":"a","dir":"up"}}`},
		asks{[]string{"move", "--down", "a"}, `{"cmd":"window","command":"workspace.move","args":{"workspace":"a","dir":"down"}}`},
	)
	d := dict.Current()
	if r := window(t, `{"moved":false}`).kisui("workspace", "move", "a", "--up"); r != (result{code: 0, out: "", err: d.WorkspaceMoveEdge() + "\n"}) {
		t.Errorf("move at the edge: %+v", r)
	}
	checkUsage(t, "workspace rename", d.WorkspaceRenameUsage(), []string{"a"}, []string{"", "b"})
	checkUsage(t, "workspace close", d.WorkspaceCloseUsage(), nil, []string{"--bogus", "a"})
	checkUsage(t, "workspace show", d.WorkspaceShowUsage(), []string{""})
	checkUsage(t, "workspace move", d.WorkspaceMoveUsage(), []string{"a"}, []string{"a", "--up", "--down"}, []string{"a", "--workspace", "w"}, []string{"--up"})
}
