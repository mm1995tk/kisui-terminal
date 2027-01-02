package cli_test

import (
	"testing"

	"github.com/mm1995tk/kisui-terminal/app/cli/clitest"
	"github.com/mm1995tk/kisui-terminal/app/dict"
)

func TestWorkspaceList(t *testing.T) {
	t.Parallel()
	sh := clitest.Window(t, `{"workspaces":[
		{"id":"gabcdefghij","name":"作業用","tabs":3,"current":true,"self":true},
		{"id":"gklmnopqrst","name":"empty","tabs":0}
	]}`)
	r := sh.Kisui("workspace", "list")
	got := clitest.Lines(r.Out)
	if r.Code != 0 || len(got) != 3 {
		t.Fatalf("a header and a line for each workspace: %+v", r)
	}
	if got[1] != "* gabcdefghij 作業用 3 "+dict.Current().WorkspaceListCurrent() {
		t.Errorf("the line of the own workspace: %q", got[1])
	}
	if got[2] != "gklmnopqrst empty 0 -" {
		t.Errorf("a workspace with no tab is listed: %q", got[2])
	}
	sh.CheckAsked(nil, `{"cmd":"window","command":"workspace.list","args":{}}`)
	if r := clitest.Window(t, `{}`).Kisui("workspace", "list", "--json"); r.Out != "{\n  \"workspaces\": []\n}\n" {
		t.Errorf("no workspaces must be an empty list: %+v", r)
	}
	clitest.CheckUsage(t, "workspace list", dict.Current().WorkspaceListUsage(), []string{"extra"})
}

func TestWorkspaceNew(t *testing.T) {
	t.Parallel()
	sh := clitest.Window(t, `{"id":"gabcdefghij"}`)
	args := []string{"workspace", "new", ""}
	if r := sh.Kisui(args...); r != (clitest.Result{Code: 0, Out: "gabcdefghij\n", Err: ""}) {
		t.Errorf("%+v", r)
	}
	sh.CheckAsked(args, `{"cmd":"window","command":"workspace.new","args":{"name":""}}`)
	clitest.CheckUsage(t, "workspace new", dict.Current().WorkspaceNewUsage(), nil, []string{"a", "b"})
}

func TestWorkspace(t *testing.T) {
	t.Parallel()
	sh := clitest.Window(t, `{"moved":true}`)
	sh.CheckAsks(`{"cmd":"window","command":"workspace.rename","args":{"workspace":"a","name":""}}`, "workspace", "rename", "a", "")
	sh.CheckAsks(`{"cmd":"window","command":"workspace.close","args":{"workspace":"a"}}`, "workspace", "close", "a")
	sh.CheckAsks(`{"cmd":"window","command":"workspace.close","args":{"workspace":"a","force":true}}`, "workspace", "close", "a", "--force")
	sh.CheckAsks(`{"cmd":"window","command":"workspace.show","args":{"workspace":"a"}}`, "workspace", "show", "a")
	sh.CheckAsks(`{"cmd":"window","command":"workspace.move","args":{"workspace":"a","dir":"up"}}`, "workspace", "move", "a", "--up")
	sh.CheckAsks(`{"cmd":"window","command":"workspace.move","args":{"workspace":"a","dir":"down"}}`, "workspace", "move", "--down", "a")
	d := dict.Current()
	if r := clitest.Window(t, `{"moved":false}`).Kisui("workspace", "move", "a", "--up"); r != (clitest.Result{Code: 0, Out: "", Err: d.WorkspaceMoveEdge() + "\n"}) {
		t.Errorf("move at the edge: %+v", r)
	}
	clitest.CheckUsage(t, "workspace rename", d.WorkspaceRenameUsage(), []string{"a"}, []string{"", "b"})
	clitest.CheckUsage(t, "workspace close", d.WorkspaceCloseUsage(), nil, []string{"--bogus", "a"})
	clitest.CheckUsage(t, "workspace show", d.WorkspaceShowUsage(), []string{""})
	clitest.CheckUsage(t, "workspace move", d.WorkspaceMoveUsage(), []string{"a"}, []string{"a", "--up", "--down"}, []string{"a", "--workspace", "w"}, []string{"--up"})
}
