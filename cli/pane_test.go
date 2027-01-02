package cli_test

import (
	"encoding/json"
	"strings"
	"testing"

	"github.com/charmbracelet/x/ansi"

	"github.com/mm1995tk/kisui-terminal/core/panecmd"
	"github.com/mm1995tk/kisui-terminal/dict"
)

// The command of the new pane is everything from the first word that is not a
// flag, or after "--". It is sent as a full path, with the PATH that found it.
func TestPaneSplit(t *testing.T) {
	t.Parallel()
	inPane(t, `{"ok":true,"id":"t2"}`).checkAsks(
		"pane split",
		asks{[]string{"--right"}, `{"cmd":"split","cwd":"$PWD","dir":"right"}`},
		asks{[]string{"--left"}, `{"cmd":"split","cwd":"$PWD","dir":"left"}`},
		asks{[]string{"--up", "htop"}, `{"cmd":"split","cwd":"$PWD","dir":"up","argv":["$DIR/bin/htop"],"env":["PATH=$DIR/bin"]}`},
		asks{[]string{"--right", "--", "htop", "--down"}, `{"cmd":"split","cwd":"$PWD","dir":"right","argv":["$DIR/bin/htop","--down"],"env":["PATH=$DIR/bin"]}`},
		asks{[]string{"--down", "htop", "test", "--right"}, `{"cmd":"split","cwd":"$PWD","dir":"down","argv":["$DIR/bin/htop","test","--right"],"env":["PATH=$DIR/bin"]}`},
		asks{[]string{"--right", "--name", "foo"}, `{"cmd":"split","cwd":"$PWD","dir":"right","name":"foo"}`},
		asks{[]string{"--name", "foo", "--down", "htop", "-x"}, `{"cmd":"split","cwd":"$PWD","dir":"down","name":"foo","argv":["$DIR/bin/htop","-x"],"env":["PATH=$DIR/bin"]}`},
		asks{[]string{"--name=a b", "--left", "--", "htop"}, `{"cmd":"split","cwd":"$PWD","dir":"left","name":"a b","argv":["$DIR/bin/htop"],"env":["PATH=$DIR/bin"]}`},
		asks{[]string{"--right", "htop", "--name", "foo"}, `{"cmd":"split","cwd":"$PWD","dir":"right","argv":["$DIR/bin/htop","--name","foo"],"env":["PATH=$DIR/bin"]}`},
	)
	checkUsage(
		t, "pane split", dict.Current().PaneSplitUsage(),
		[]string{"--", "--right"}, nil, []string{"htop"}, []string{"--right", "--down"}, []string{"--left", "--up"}, []string{"--diagonal"}, []string{"--right", "-x"},
		[]string{"--right", "--name"}, []string{"--right", "--name", ""}, []string{"--right", "--name=  "}, []string{"--right", "--name", "a", "--name", "b"}, []string{"--name", "foo"},
	)
	sh := inPane(t, `{"ok":true,"id":"t2"}`)
	if r := sh.kisui("pane", "split", "--right", "nothere"); r != (result{code: 1, out: "", err: dict.Current().PaneSplitNotFound("nothere") + "\n"}) || sh.requests() != nil {
		t.Errorf("a command that is not there: %+v", r)
	}
}

func TestPaneTitle(t *testing.T) {
	t.Parallel()
	inPane(t, `{"ok":true}`).checkAsks(
		"pane title",
		asks{[]string{"a b"}, `{"cmd":"title","title":"a b"}`},
		asks{[]string{""}, `{"cmd":"title"}`},
	)
	checkUsage(t, "pane title", dict.Current().PaneTitleUsage(), nil, []string{"a", "b"})
}

// A command that kisui serve refuses says why.
func TestPaneRefused(t *testing.T) {
	t.Parallel()
	sh := inPane(t, `{"ok":false,"error":"the reason"}`)
	for _, args := range []string{"open a.png", "pane split --right", "pane title a", "pane list", "pane read foo", "pane open --workspace w --name r", "pane send foo a", "tab list", "update"} {
		if r := sh.kisui(strings.Fields(args)...); r.code != 1 || r.out != "" || !strings.HasSuffix(r.err, "the reason\n") {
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
	sh := inPane(t, strings.ReplaceAll(twoPanes, "\n", ""))
	r := sh.kisui("pane", "list")
	got := strings.Split(strings.TrimRight(r.out, "\n"), "\n")
	if r.code != 0 || r.err != "" || len(got) != 3 {
		t.Fatalf("a header and a line for each pane: %+v", r)
	}
	// ワークスペース（Window が知らせた id と名前）はタブの前の列。知らされていなければ "-"
	if !strings.Contains(got[1], "gabcdefghij 作業用  w1 repo") || !strings.Contains(got[2], "reviewer  terminal  -") {
		t.Errorf("the workspace column:\n%s", r.out)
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
	r = sh.kisui("pane", "list", "--json")
	if err := json.Unmarshal([]byte(r.out), &all); err != nil || len(all.Panes) != 2 || !all.Panes[0].Self || all.Panes[1].Title != "a\tb" {
		t.Errorf("--json: %+v %v", r, err)
	}
	if r := inPane(t, `{"ok":true}`).kisui("pane", "list", "--json"); r.out != "{\n  \"panes\": []\n}\n" {
		t.Errorf("no panes must be an empty list: %+v", r)
	}
}

// The columns line up by the width on the screen, also with wide characters.
func TestPaneListWide(t *testing.T) {
	t.Parallel()
	r := inPane(t, `{"ok":true,"panes":[{"id":"t1","name":"日本語","tab":"w1","cwd":"/a","alive":true},{"id":"t2","name":"ab","tab":"w1","cwd":"/b","alive":true}]}`).kisui("pane", "list")
	got := strings.Split(strings.TrimRight(r.out, "\n"), "\n")
	if len(got) != 3 {
		t.Fatalf("%+v", r)
	}
	col := func(line, s string) int { return ansi.StringWidth(line[:strings.Index(line, s)]) }
	if col(got[1], "w1") != col(got[2], "w1") {
		t.Errorf("the tab column is not lined up:\n%s", r.out)
	}
}

// --json and --machine are read in any order, each at most once.
func TestPaneListArgs(t *testing.T) {
	t.Parallel()
	sh := inPane(t, `{"ok":true}`)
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
		if r := sh.kisui(args...); r.code != 0 || strings.HasPrefix(r.out, "{") != c.asJSON {
			t.Errorf("kisui %q: %+v, JSON: %v", args, r, c.asJSON)
		}
		sh.checkAsked(args, c.request)
	}
	checkUsage(
		t, "pane list", dict.Current().PaneListUsage(),
		[]string{"--json", "--json"}, []string{"--machine"}, []string{"--machine", " "}, []string{"--machine", "a", "--machine", "b"}, []string{"x"},
	)
}

// send, keys and close need the pane and the right number of words. One "--"
// before or after the pane says that the rest are not flags. It is not typed,
// unless it is all there is to type.
func TestPaneSendKeysClose(t *testing.T) {
	t.Parallel()
	sh := inPane(t, `{"ok":true,"id":"t2"}`)
	sh.checkAsks(
		"pane send",
		asks{[]string{"foo", "echo hi"}, `{"cmd":"send","to":"foo","text":"echo hi"}`},
		asks{[]string{"--machine", "dev", "foo", "a"}, `{"cmd":"send","machine":"dev","to":"foo","text":"a"}`},
		asks{[]string{"foo", "-n dash"}, `{"cmd":"send","to":"foo","text":"-n dash"}`},
		asks{[]string{"foo", "--", "-n dash"}, `{"cmd":"send","to":"foo","text":"-n dash"}`},
		asks{[]string{"--", "foo", "-n dash"}, `{"cmd":"send","to":"foo","text":"-n dash"}`},
		asks{[]string{"foo", "--"}, `{"cmd":"send","to":"foo","text":"--"}`},
		asks{[]string{"foo", "--", "--"}, `{"cmd":"send","to":"foo","text":"--"}`},
	)
	sh.checkAsks("pane keys", asks{[]string{"foo", "esc", "ctrl+c"}, `{"cmd":"keys","to":"foo","keys":["esc","ctrl+c"]}`})
	sh.checkAsks(
		"pane close",
		asks{[]string{"foo"}, `{"cmd":"close","to":"foo"}`},
		asks{[]string{"--", "foo"}, `{"cmd":"close","to":"foo"}`},
	)
	checkUsage(
		t, "pane send", dict.Current().PaneSendUsage(),
		nil, []string{"foo"}, []string{"foo", "a", "b"}, []string{"", "a"}, []string{"foo", "--", "a", "b"},
	)
	checkUsage(t, "pane keys", dict.Current().PaneKeysUsage(), []string{"foo"})
	checkUsage(t, "pane close", dict.Current().PaneCloseUsage(), nil, []string{"foo", "bar"})
}
