package cli

import (
	"encoding/json"
	"slices"
	"strings"
	"testing"

	"github.com/charmbracelet/x/ansi"
	"github.com/mm1995tk/kisui-terminal/core/panecmd"
	"github.com/mm1995tk/kisui-terminal/dict"
	"github.com/mm1995tk/kisui-terminal/ui/cli/subcommand"
)

// The help lists every command, also the ones in a group, and a group without
// a command shows its own list.
func TestDispatchAndUsage(t *testing.T) {
	ran := ""
	cmds := []subcommand.Command{
		{
			Name: "open",
			Args: "<file|url>",
			Help: dict.Dict.HelpOpen,
			Run:  func(args []string) int { ran = "open " + strings.Join(args, " "); return 0 },
			Sub:  nil,
		},
		{
			Name: "pane",
			Sub: []subcommand.Command{
				{
					Name: "split",
					Help: dict.Dict.HelpOpen,
					Run:  func(args []string) int { ran = "pane split"; return 3 },
					Args: "",
					Sub:  nil,
				},
			},
			Args: "",
			Help: nil,
			Run:  nil,
		},
	}
	var out, errOut strings.Builder
	if code := dispatch(cmds, "kisui", []string{"open", "a.png"}, &out, &errOut); code != 0 || ran != "open a.png" {
		t.Fatalf("open: %d %q", code, ran)
	}
	if code := dispatch(cmds, "kisui", []string{"pane", "split"}, &out, &errOut); code != 3 || ran != "pane split" {
		t.Fatalf("pane split: %d %q", code, ran)
	}
	if code := dispatch(cmds, "kisui", []string{"--help"}, &out, &errOut); code != 0 {
		t.Fatalf("--help: %d", code)
	}
	for _, want := range []string{"kisui open <file|url>", "kisui pane split", "kisui --version"} {
		if !strings.Contains(out.String(), want) {
			t.Errorf("the help has no %q:\n%s", want, out.String())
		}
	}
	errOut.Reset()
	if code := dispatch(cmds, "kisui", []string{"pane"}, &out, &errOut); code != 2 || !strings.Contains(errOut.String(), "kisui pane split") || strings.Contains(errOut.String(), "kisui open") {
		t.Fatalf("pane without a command: %d\n%s", code, errOut.String())
	}
	if code := dispatch(cmds, "kisui", []string{"nope"}, &out, &errOut); code != 2 {
		t.Fatalf("an unknown command: %d", code)
	}
}

// The real commands are all in the help.
func TestUsageListsCommands(t *testing.T) {
	var out strings.Builder
	usage(&out, commands, "kisui")
	for _, want := range []string{"kisui serve", "kisui attach", "kisui open <file|url>", "kisui notify <text>", "kisui clipboard copy", "kisui clipboard paste", "kisui pane send [--machine <machine>] <name|id> <text>", "kisui pane keys [--machine <machine>] <name|id> <key>...", "kisui pane close [--machine <machine>] <name|id>"} {
		if !strings.Contains(out.String(), want) {
			t.Errorf("the help has no %q:\n%s", want, out.String())
		}
	}
}

func TestParseSplit(t *testing.T) {
	for _, tc := range []struct {
		args []string
		dir  string
		argv []string
		ok   bool
	}{
		{[]string{"--right"}, "right", nil, true},
		{[]string{"--down", "htop"}, "down", []string{"htop"}, true},
		{[]string{"--right", "--", "ls", "--down"}, "right", []string{"ls", "--down"}, true},
		{[]string{"--down", "go", "test", "--right"}, "down", []string{"go", "test", "--right"}, true},
		{[]string{"--", "--right"}, "", nil, false},
		{nil, "", nil, false},
		{[]string{"htop"}, "", nil, false},
		{[]string{"--right", "--down"}, "", nil, false},
		{[]string{"--left"}, "left", nil, true},
		{[]string{"--up", "vim"}, "up", []string{"vim"}, true},
		{[]string{"--left", "--up"}, "", nil, false},
		{[]string{"--diagonal"}, "", nil, false},
		{[]string{"--right", "-x"}, "", nil, false},
	} {
		sp, ok := parseSplit(tc.args)
		if ok != tc.ok || (ok && (sp.dir != tc.dir || sp.name != "" || !slices.Equal(sp.argv, tc.argv))) {
			t.Errorf("parseSplit(%q) = %+v %v, want %q %q %v", tc.args, sp, ok, tc.dir, tc.argv, tc.ok)
		}
	}
}

func TestParseSplitName(t *testing.T) {
	for _, tc := range []struct {
		args []string
		want split
		ok   bool
	}{
		{[]string{"--right", "--name", "foo"}, split{dir: "right", name: "foo", argv: nil}, true},
		{[]string{"--name", "foo", "--down", "htop", "-x"}, split{dir: "down", name: "foo", argv: []string{"htop", "-x"}}, true},
		{[]string{"--name=a b", "--left", "--", "ls"}, split{dir: "left", name: "a b", argv: []string{"ls"}}, true},
		{[]string{"--right", "--name"}, split{dir: "", name: "", argv: nil}, false},
		{[]string{"--right", "--name", ""}, split{dir: "", name: "", argv: nil}, false},
		{[]string{"--right", "--name=  "}, split{dir: "", name: "", argv: nil}, false},
		{[]string{"--right", "--name", "a", "--name", "b"}, split{dir: "", name: "", argv: nil}, false},
		{[]string{"--name", "foo"}, split{dir: "", name: "", argv: nil}, false},
		{[]string{"--right", "htop", "--name", "foo"}, split{dir: "right", argv: []string{"htop", "--name", "foo"}, name: ""}, true},
	} {
		sp, ok := parseSplit(tc.args)
		if ok != tc.ok || (ok && (sp.dir != tc.want.dir || sp.name != tc.want.name || !slices.Equal(sp.argv, tc.want.argv))) {
			t.Errorf("parseSplit(%q) = %+v %v, want %+v %v", tc.args, sp, ok, tc.want, tc.ok)
		}
	}
}

func TestWritePaneList(t *testing.T) {
	panes := []panecmd.PaneInfo{
		{
			ID:            "t1",
			Workspace:     "gabcdefghij",
			WorkspaceName: "作業用",
			Tab:           "w1",
			TabName:       "repo",
			Cwd:           "/src/repo",
			Alive:         true,
			Self:          true,
			Name:          "",
			Title:         "",
			OpenedFrom:    nil,
			Kind:          panecmd.KindTerminal,
			Path:          "",
		},
		{
			ID:            "t2",
			Name:          "reviewer",
			Tab:           "w1",
			TabName:       "repo",
			Cwd:           "/src/repo",
			Title:         "a\tb",
			Alive:         false,
			Workspace:     "",
			WorkspaceName: "",
			Self:          false,
			OpenedFrom:    nil,
			Kind:          panecmd.KindTerminal,
			Path:          "",
		},
	}
	var b strings.Builder
	if err := writePaneList(&b, panes); err != nil {
		t.Fatal(err)
	}
	lines := strings.Split(strings.TrimRight(b.String(), "\n"), "\n")
	if len(lines) != 3 {
		t.Fatalf("a header and a line for each pane:\n%s", b.String())
	}
	// ワークスペース（Window が知らせた id と名前）はタブの前の列。知らされていなければ "-"
	if !strings.Contains(lines[1], "gabcdefghij 作業用  w1 repo") || !strings.Contains(lines[2], "reviewer  terminal  -") {
		t.Errorf("the workspace column:\n%s", b.String())
	}
	if !strings.HasPrefix(lines[1], "* t1") || !strings.Contains(lines[1], "w1 repo") {
		t.Errorf("the line of the own pane: %q", lines[1])
	}
	if !strings.HasPrefix(lines[2], "  t2") || !strings.Contains(lines[2], "reviewer") || !strings.Contains(lines[2], "a b") || !strings.Contains(lines[2], dict.Current().PaneListEnded()) {
		t.Errorf("the line of the named pane: %q", lines[2])
	}

	b.Reset()
	if err := writePaneListJSON(&b, nil); err != nil {
		t.Fatal(err)
	}
	var got struct {
		Panes []panecmd.PaneInfo `json:"panes"`
	}
	if err := json.Unmarshal([]byte(b.String()), &got); err != nil || got.Panes == nil {
		t.Fatalf("no panes must be an empty list: %q %v", b.String(), err)
	}
}

// The columns line up by the width on the screen, also with wide characters.
func TestWritePaneListWide(t *testing.T) {
	panes := []panecmd.PaneInfo{
		{
			ID:            "t1",
			Name:          "日本語",
			Tab:           "w1",
			Cwd:           "/a",
			Alive:         true,
			Workspace:     "",
			WorkspaceName: "",
			TabName:       "",
			Title:         "",
			Self:          false,
			OpenedFrom:    nil,
			Kind:          panecmd.KindTerminal,
			Path:          "",
		},
		{
			ID:            "t2",
			Name:          "ab",
			Tab:           "w1",
			Cwd:           "/b",
			Alive:         true,
			Workspace:     "",
			WorkspaceName: "",
			TabName:       "",
			Title:         "",
			Self:          false,
			OpenedFrom:    nil,
			Kind:          panecmd.KindTerminal,
			Path:          "",
		},
	}
	var b strings.Builder
	if err := writePaneList(&b, panes); err != nil {
		t.Fatal(err)
	}
	lines := strings.Split(strings.TrimRight(b.String(), "\n"), "\n")
	col := func(line, s string) int { return ansi.StringWidth(line[:strings.Index(line, s)]) }
	if col(lines[1], "w1") != col(lines[2], "w1") {
		t.Errorf("the tab column is not lined up:\n%s", b.String())
	}
}

// send, keys and close need the pane and the right number of words: a wrong
// number is a usage error (2) before asking anything, the right one outside a
// pane is an error (1).
func TestPaneToArgs(t *testing.T) {
	t.Setenv(panecmd.EnvSocket, "")
	for _, c := range []struct {
		run  func([]string) int
		args []string
		want int
	}{
		{runPaneSend, nil, 2},
		{runPaneSend, []string{"foo"}, 2},
		{runPaneSend, []string{"foo", "a", "b"}, 2},
		{runPaneSend, []string{"", "a"}, 2},
		{runPaneSend, []string{"foo", "echo hi"}, 1},
		{runPaneKeys, []string{"foo"}, 2},
		{runPaneKeys, []string{"foo", "esc", "ctrl+c"}, 1},
		{runPaneClose, nil, 2},
		{runPaneClose, []string{"foo", "bar"}, 2},
		{runPaneClose, []string{"foo"}, 1},
		{runPaneSend, []string{"foo", "--", "-n dash"}, 1},
		{runPaneSend, []string{"--", "foo", "-n dash"}, 1},
		{runPaneSend, []string{"foo", "--"}, 1},
		{runPaneSend, []string{"foo", "--", "--"}, 1},
		{runPaneSend, []string{"foo", "--", "a", "b"}, 2},
		{runPaneClose, []string{"--", "foo"}, 1},
	} {
		if got := c.run(c.args); got != c.want {
			t.Errorf("%q: %d, want %d", c.args, got, c.want)
		}
	}
}

// One -- before or after the pane says that the rest are not flags. It is not typed, unless
// it is all there is to type.
func TestAfterMark(t *testing.T) {
	for _, c := range []struct{ words, want []string }{
		{[]string{"foo", "a"}, []string{"foo", "a"}},
		{[]string{"foo", "--", "-n dash"}, []string{"foo", "-n dash"}},
		{[]string{"--", "foo", "-n dash"}, []string{"foo", "-n dash"}},
		{[]string{"foo", "--"}, []string{"foo", "--"}},
		{[]string{"foo", "--", "--"}, []string{"foo", "--"}},
	} {
		if got := afterMark(c.words, 2); !slices.Equal(got, c.want) {
			t.Errorf("%q: %q, want %q", c.words, got, c.want)
		}
	}
}

func TestListArgs(t *testing.T) {
	for _, tc := range []struct {
		args    []string
		asJSON  bool
		machine string
		ok      bool
	}{
		{nil, false, "", true},
		{[]string{"--json"}, true, "", true},
		{[]string{"--machine", "dev"}, false, "dev", true},
		{[]string{"--machine=local", "--json"}, true, "local", true},
		{[]string{"--json", "--json"}, false, "", false},
		{[]string{"--machine"}, false, "", false},
		{[]string{"--machine", " "}, false, "", false},
		{[]string{"--machine", "a", "--machine", "b"}, false, "", false},
		{[]string{"x"}, false, "", false},
	} {
		list, err := listArgs.Parse(tc.args)
		if ok := err == nil; ok != tc.ok || (ok && (list.asJSON != tc.asJSON || list.machine != tc.machine)) {
			t.Errorf("listArgs.Parse(%q) = %+v %v, want %v %q %v", tc.args, list, err, tc.asJSON, tc.machine, tc.ok)
		}
	}
}
