package cli_test

import (
	"encoding/json"
	"strings"
	"testing"

	"github.com/charmbracelet/x/ansi"

	"github.com/mm1995tk/kisui-terminal/app/cli/clitest"
	"github.com/mm1995tk/kisui-terminal/app/core/panecmd"
	"github.com/mm1995tk/kisui-terminal/app/dict"
)

// The command of the new pane is everything from the first word that is not a
// flag, or after "--". It is sent as a full path, with the PATH that found it.
func TestPaneSplit(t *testing.T) {
	t.Parallel()
	sh := clitest.InPane(t, `{"ok":true,"id":"t2"}`)
	sh.CheckAsks(`{"cmd":"split","cwd":"$PWD","dir":"right"}`, "pane", "split", "--right")
	sh.CheckAsks(`{"cmd":"split","cwd":"$PWD","dir":"left"}`, "pane", "split", "--left")
	sh.CheckAsks(`{"cmd":"split","cwd":"$PWD","dir":"up","argv":["$DIR/bin/htop"],"env":["PATH=$DIR/bin"]}`, "pane", "split", "--up", "htop")
	sh.CheckAsks(`{"cmd":"split","cwd":"$PWD","dir":"right","argv":["$DIR/bin/htop","--down"],"env":["PATH=$DIR/bin"]}`, "pane", "split", "--right", "--", "htop", "--down")
	sh.CheckAsks(`{"cmd":"split","cwd":"$PWD","dir":"down","argv":["$DIR/bin/htop","test","--right"],"env":["PATH=$DIR/bin"]}`, "pane", "split", "--down", "htop", "test", "--right")
	sh.CheckAsks(`{"cmd":"split","cwd":"$PWD","dir":"right","name":"foo"}`, "pane", "split", "--right", "--name", "foo")
	sh.CheckAsks(`{"cmd":"split","cwd":"$PWD","dir":"down","name":"foo","argv":["$DIR/bin/htop","-x"],"env":["PATH=$DIR/bin"]}`, "pane", "split", "--name", "foo", "--down", "htop", "-x")
	sh.CheckAsks(`{"cmd":"split","cwd":"$PWD","dir":"left","name":"a b","argv":["$DIR/bin/htop"],"env":["PATH=$DIR/bin"]}`, "pane", "split", "--name=a b", "--left", "--", "htop")
	sh.CheckAsks(`{"cmd":"split","cwd":"$PWD","dir":"right","argv":["$DIR/bin/htop","--name","foo"],"env":["PATH=$DIR/bin"]}`, "pane", "split", "--right", "htop", "--name", "foo")
	clitest.CheckUsage(
		t, "pane split", dict.Current().PaneSplitUsage(),
		[]string{"--", "--right"}, nil, []string{"htop"}, []string{"--right", "--down"}, []string{"--left", "--up"}, []string{"--diagonal"}, []string{"--right", "-x"},
		[]string{"--right", "--name"}, []string{"--right", "--name", ""}, []string{"--right", "--name=  "}, []string{"--right", "--name", "a", "--name", "b"}, []string{"--name", "foo"},
	)
	if r := sh.Kisui("pane", "split", "--right", "nothere"); r != (clitest.Result{Code: 1, Out: "", Err: dict.Current().PaneSplitNotFound("nothere") + "\n"}) || sh.Requests() != nil {
		t.Errorf("a command that is not there: %+v", r)
	}
}

func TestPaneTitle(t *testing.T) {
	t.Parallel()
	sh := clitest.InPane(t, `{"ok":true}`)
	sh.CheckAsks(`{"cmd":"title","title":"a b"}`, "pane", "title", "a b")
	sh.CheckAsks(`{"cmd":"title"}`, "pane", "title", "")
	clitest.CheckUsage(t, "pane title", dict.Current().PaneTitleUsage(), nil, []string{"a", "b"})
}

// A command that kisui serve refuses says why.
func TestPaneRefused(t *testing.T) {
	t.Parallel()
	sh := clitest.InPane(t, `{"ok":false,"error":"the reason"}`)
	for _, args := range []string{"open a.png", "pane split --right", "pane title a", "pane list", "pane read foo", "pane open --workspace w --name r", "pane send foo a", "tab list", "update"} {
		if r := sh.Kisui(strings.Fields(args)...); r.Code != 1 || r.Out != "" || !strings.HasSuffix(r.Err, "the reason\n") {
			t.Errorf("kisui %s: %+v", args, r)
		}
	}
}

const twoPanes = `{"ok":true,"panes":[
	{"id":"t1","kind":"terminal","workspace":"gabcdefghij","workspaceName":"作業用","tab":"w1","tabName":"repo","cwd":"/src/repo","alive":true,"self":true},
	{"id":"t2","kind":"terminal","name":"reviewer","tab":"w1","tabName":"repo","cwd":"/src/repo","title":"a\tb","alive":false}
]}`

func TestPaneList(t *testing.T) {
	t.Parallel()
	sh := clitest.InPane(t, strings.ReplaceAll(twoPanes, "\n", ""))
	r := sh.Kisui("pane", "list")
	got := strings.Split(strings.TrimRight(r.Out, "\n"), "\n")
	if r.Code != 0 || r.Err != "" || len(got) != 3 {
		t.Fatalf("a header and a line for each pane: %+v", r)
	}
	// ワークスペース（Window が知らせた id と名前）はタブの前の列。知らされていなければ "-"
	if !strings.Contains(got[1], "gabcdefghij 作業用  w1 repo") || !strings.Contains(got[2], "reviewer  terminal  -") {
		t.Errorf("the workspace column:\n%s", r.Out)
	}
	if !strings.HasPrefix(got[1], "* t1") {
		t.Errorf("the line of the own pane: %q", got[1])
	}
	if !strings.HasPrefix(got[2], "  t2") || !strings.Contains(got[2], "a b") || !strings.Contains(got[2], dict.Current().PaneListEnded()) {
		t.Errorf("the line of the named pane: %q", got[2])
	}

	var all struct {
		Panes []panecmd.PaneInfo `json:"panes"`
	}
	r = sh.Kisui("pane", "list", "--json")
	if err := json.Unmarshal([]byte(r.Out), &all); err != nil || len(all.Panes) != 2 || !all.Panes[0].Self || all.Panes[1].Title != "a\tb" {
		t.Errorf("--json: %+v %v", r, err)
	}
	if r := clitest.InPane(t, `{"ok":true}`).Kisui("pane", "list", "--json"); r.Out != "{\n  \"panes\": []\n}\n" {
		t.Errorf("no panes must be an empty list: %+v", r)
	}
}

// The columns line up by the width on the screen, also with wide characters.
func TestPaneListWide(t *testing.T) {
	t.Parallel()
	r := clitest.InPane(t, `{"ok":true,"panes":[{"id":"t1","name":"日本語","tab":"w1","cwd":"/a","alive":true},{"id":"t2","name":"ab","tab":"w1","cwd":"/b","alive":true}]}`).Kisui("pane", "list")
	got := strings.Split(strings.TrimRight(r.Out, "\n"), "\n")
	if len(got) != 3 {
		t.Fatalf("%+v", r)
	}
	col := func(line, s string) int { return ansi.StringWidth(line[:strings.Index(line, s)]) }
	if col(got[1], "w1") != col(got[2], "w1") {
		t.Errorf("the tab column is not lined up:\n%s", r.Out)
	}
}

// --json and --machine are read in any order, each at most once.
func TestPaneListArgs(t *testing.T) {
	t.Parallel()
	sh := clitest.InPane(t, `{"ok":true}`)
	for _, c := range []struct {
		args    []string
		asJSON  bool
		request string
	}{
		{nil, false, `{"cmd":"list"}`},
		{[]string{"--json"}, true, `{"cmd":"list"}`},
		{[]string{"--machine", "dev"}, false, `{"cmd":"list","machine":"dev"}`},
		{[]string{"--machine=local", "--json"}, true, `{"cmd":"list","machine":"local"}`},
	} {
		args := append([]string{"pane", "list"}, c.args...)
		if r := sh.Kisui(args...); r.Code != 0 || strings.HasPrefix(r.Out, "{") != c.asJSON {
			t.Errorf("kisui %q: %+v, JSON: %v", args, r, c.asJSON)
		}
		sh.CheckAsked(args, c.request)
	}
	clitest.CheckUsage(
		t, "pane list", dict.Current().PaneListUsage(),
		[]string{"--json", "--json"}, []string{"--machine"}, []string{"--machine", " "}, []string{"--machine", "a", "--machine", "b"}, []string{"x"},
	)
}

// send, keys and close need the pane and the right number of words. One "--"
// before or after the pane says that the rest are not flags. It is not typed,
// unless it is all there is to type.
func TestPaneSendKeysClose(t *testing.T) {
	t.Parallel()
	sh := clitest.InPane(t, `{"ok":true,"id":"t2"}`)
	sh.CheckAsks(`{"cmd":"send","to":"foo","text":"echo hi"}`, "pane", "send", "foo", "echo hi")
	sh.CheckAsks(`{"cmd":"send","machine":"dev","to":"foo","text":"a"}`, "pane", "send", "--machine", "dev", "foo", "a")
	sh.CheckAsks(`{"cmd":"send","to":"foo","text":"-n dash"}`, "pane", "send", "foo", "-n dash")
	sh.CheckAsks(`{"cmd":"send","to":"foo","text":"-n dash"}`, "pane", "send", "foo", "--", "-n dash")
	sh.CheckAsks(`{"cmd":"send","to":"foo","text":"-n dash"}`, "pane", "send", "--", "foo", "-n dash")
	sh.CheckAsks(`{"cmd":"send","to":"foo","text":"--"}`, "pane", "send", "foo", "--")
	sh.CheckAsks(`{"cmd":"send","to":"foo","text":"--"}`, "pane", "send", "foo", "--", "--")
	sh.CheckAsks(`{"cmd":"keys","to":"foo","keys":["esc","ctrl+c"]}`, "pane", "keys", "foo", "esc", "ctrl+c")
	sh.CheckAsks(`{"cmd":"close","to":"foo"}`, "pane", "close", "foo")
	sh.CheckAsks(`{"cmd":"close","to":"foo"}`, "pane", "close", "--", "foo")
	clitest.CheckUsage(
		t, "pane send", dict.Current().PaneSendUsage(),
		nil, []string{"foo"}, []string{"foo", "a", "b"}, []string{"", "a"}, []string{"foo", "--", "a", "b"},
	)
	clitest.CheckUsage(t, "pane keys", dict.Current().PaneKeysUsage(), []string{"foo"})
	clitest.CheckUsage(t, "pane close", dict.Current().PaneCloseUsage(), nil, []string{"foo", "bar"})
}
