package cli

import (
	"cmp"
	"encoding/json"
	"fmt"
	"io"
	"os"
	"slices"
	"strings"
	"unicode"

	"github.com/mm1995tk/kisui-terminal/app/cli/subcommand"
	"github.com/mm1995tk/kisui-terminal/app/core/panecmd"
	"github.com/mm1995tk/kisui-terminal/app/dict"
	"github.com/mm1995tk/kisui-terminal/support/args"
)

// runPaneSplit is "kisui pane split --right|--down|--left|--up [--name <name>] [command ...]":
// the "kisui serve" of the pane it runs in splits that pane to the right, down, left or up, and
// runs the command in the new pane (a shell when there is none). With --name, the
// new pane gets that name (refused, with no new pane, when another pane of the
// machine has it). It returns the process exit code.
func runPaneSplit(args []string) int {
	if len(args) == 1 && (args[0] == "-h" || args[0] == "--help") {
		fmt.Println(dict.Current().PaneSplitUsage())
		return 0
	}
	sp, ok := parseSplit(args)
	if !ok {
		fmt.Fprintln(os.Stderr, dict.Current().PaneSplitUsage())
		return 2
	}
	pane, err := panecmd.FromEnv()
	if err != nil {
		fmt.Fprintln(os.Stderr, dict.Current().PaneOutside())
		return 1
	}
	rq := panecmd.Request{
		Cmd:        "split",
		Dir:        sp.dir,
		Name:       sp.name,
		Pane:       "",
		Token:      "",
		Target:     "",
		Argv:       nil,
		Cwd:        "",
		Env:        nil,
		Title:      "",
		To:         "",
		Text:       "",
		Keys:       nil,
		Lines:      0,
		Workspace:  "",
		New:        false,
		Connection: "",
		Variant:    "",
		SQL:        "",
		MaxRows:    0,
		Machine:    "",
		Command:    "",
		Args:       nil,
		Long:       false,
		Probe:      false,
		Program:    "",
	}
	if rq.Cwd, err = os.Getwd(); err != nil {
		rq.Cwd = ""
	}
	if len(sp.argv) > 0 {
		if rq.Argv, rq.Env, err = resolveCommand(sp.argv); err != nil {
			fmt.Fprintln(os.Stderr, dict.Current().PaneSplitNotFound(sp.argv[0]))
			return 1
		}
	}
	if _, err := pane.Do(rq); err != nil {
		fmt.Fprintln(os.Stderr, paneError(err, dict.Dict.PaneSplitFailed))
		return 1
	}
	return 0
}

// split is what parseSplit reads: the direction, the name of the new pane ("" for
// none) and the command.
type split struct {
	dir, name string
	argv      []string
}

// splitArgs are the arguments of "kisui pane split": a direction and --name
// <name>, then the command (everything from the first word that is not a flag,
// or after "--").
var splitArgs = args.Of(
	args.Choice(func(s *split) *string { return &s.dir }, "--right", "--down", "--left", "--up"),
	args.Text("--name", func(s *split) *string { return &s.name }),
	args.Tail(func(s *split) *[]string { return &s.argv }),
)

// parseSplit reads splitArgs. It reports false when they are wrong, or when
// there is no direction.
func parseSplit(argv []string) (split, bool) {
	sp, err := splitArgs.Parse(argv)
	return sp, err == nil && sp.dir != ""
}

// runPaneTitle is "kisui pane title <name>": the "kisui serve" of the pane it
// runs in shows the name on that pane. An empty name takes the name away. A
// name that another pane of the machine has is refused.
func runPaneTitle(args []string) int {
	if len(args) == 1 && (args[0] == "-h" || args[0] == "--help") {
		fmt.Println(dict.Current().PaneTitleUsage())
		return 0
	}
	if len(args) != 1 {
		fmt.Fprintln(os.Stderr, dict.Current().PaneTitleUsage())
		return 2
	}
	pane, err := panecmd.FromEnv()
	if err != nil {
		fmt.Fprintln(os.Stderr, dict.Current().PaneOutside())
		return 1
	}
	if _, err := pane.Do(panecmd.Request{
		Cmd:        "title",
		Title:      args[0],
		Pane:       "",
		Token:      "",
		Target:     "",
		Dir:        "",
		Argv:       nil,
		Cwd:        "",
		Env:        nil,
		Name:       "",
		To:         "",
		Text:       "",
		Keys:       nil,
		Lines:      0,
		Workspace:  "",
		New:        false,
		Connection: "",
		Variant:    "",
		SQL:        "",
		MaxRows:    0,
		Machine:    "",
		Command:    "",
		Args:       nil,
		Long:       false,
		Probe:      false,
		Program:    "",
	}); err != nil {
		fmt.Fprintln(os.Stderr, paneError(err, dict.Dict.PaneTitleFailed))
		return 1
	}
	return 0
}

// runPaneList is "kisui pane list [--json] [--machine <machine>]": the panes
// (terminals, files and apps) of the machine of the pane it runs in (with --machine, of that
// machine), of every workspace and tab, each with the workspace of the window
// (its id and name) and the tab it is in. --json prints them as JSON ({"panes":
// [panecmd.PaneInfo...]}) for a program to read.
func runPaneList(argv []string) int {
	if subcommand.IsHelp(argv) {
		fmt.Println(dict.Current().PaneListUsage())
		return 0
	}
	list, err := listArgs.Parse(argv)
	if err != nil {
		fmt.Fprintln(os.Stderr, dict.Current().PaneListUsage())
		return 2
	}
	pane, err := panecmd.FromEnv()
	if err != nil {
		fmt.Fprintln(os.Stderr, dict.Current().PaneOutside())
		return 1
	}
	r, err := pane.Do(panecmd.Request{
		Cmd:        "list",
		Machine:    list.machine,
		Pane:       "",
		Token:      "",
		Target:     "",
		Dir:        "",
		Argv:       nil,
		Cwd:        "",
		Env:        nil,
		Title:      "",
		Name:       "",
		To:         "",
		Text:       "",
		Keys:       nil,
		Lines:      0,
		Workspace:  "",
		New:        false,
		Connection: "",
		Variant:    "",
		SQL:        "",
		MaxRows:    0,
		Command:    "",
		Args:       nil,
		Long:       false,
		Probe:      false,
		Program:    "",
	})
	if err != nil {
		fmt.Fprintln(os.Stderr, paneError(err, dict.Dict.PaneListFailed))
		return 1
	}
	if list.asJSON {
		err = writePaneListJSON(os.Stdout, r.Panes)
	} else {
		err = writePaneList(os.Stdout, r.Panes)
	}
	if err != nil {
		fmt.Fprintln(os.Stderr, paneError(err, dict.Dict.PaneListFailed))
		return 1
	}
	return 0
}

// paneList is what the arguments of "kisui pane list" say.
type paneList struct {
	asJSON  bool
	machine string
}

// listArgs are the arguments of "kisui pane list", in any order.
var listArgs = args.Of(
	args.Switch(func(l *paneList) *bool { return &l.asJSON }, "--json"),
	args.Text("--machine", func(l *paneList) *string { return &l.machine }),
)

// writePaneListJSON writes the panes as {"panes": [...]}, an empty list as [].
func writePaneListJSON(w io.Writer, panes []panecmd.PaneInfo) error {
	if panes == nil {
		panes = []panecmd.PaneInfo{}
	}
	e := json.NewEncoder(w)
	e.SetIndent("", "  ")
	return e.Encode(struct {
		Panes []panecmd.PaneInfo `json:"panes"`
	}{panes})
}

// writePaneList writes the panes as a table for a person: one line each, with
// a "*" in front of the pane it runs in. Empty columns are "-".
func writePaneList(w io.Writer, panes []panecmd.PaneInfo) error {
	cell := tableCell
	rows := [][]string{append([]string{" "}, dict.Current().PaneListHeader()...)}
	for _, p := range panes {
		mark := " "
		if p.Self {
			mark = "*"
		}
		var notes []string
		if !p.Alive {
			notes = append(notes, dict.Current().PaneListEnded())
		}
		rows = append(rows, []string{mark, cell(p.ID), cell(p.Name), cell(cmp.Or(p.Kind, panecmd.KindTerminal)), cell(p.Workspace + " " + p.WorkspaceName), cell(p.Tab + " " + p.TabName), cell(p.Cwd), cell(p.Title), cell(strings.Join(notes, ","))})
	}
	// the mark and the id are one space apart, the other columns two
	_, err := io.WriteString(w, subcommand.AlignColumns(rows, 1))
	return err
}

// tableCell is the text of one column of a table: control characters become
// spaces, and empty is "-".
func tableCell(s string) string {
	s = strings.TrimSpace(strings.Map(func(r rune) rune {
		if unicode.IsControl(r) {
			return ' '
		}
		return r
	}, s))
	if s == "" {
		return "-"
	}
	return s
}

// runPaneSend is "kisui pane send <name|id> <text>": type the text in the pane
// of the machine that has the name or id, and press Enter. The focus does not
// move.
func runPaneSend(args []string) int {
	return runPaneTo(args, dict.Dict.PaneSendUsage, dict.Dict.PaneSendFailed, "send", 2, 2, func(rq *panecmd.Request, rest []string) { rq.Text = rest[0] })
}

// runPaneKeys is "kisui pane keys <name|id> <key>...": press the keys (such as
// esc or ctrl+c) in the pane of the machine that has the name or id. The server
// knows the keys: an unknown one is refused before any key is sent.
func runPaneKeys(args []string) int {
	return runPaneTo(args, dict.Dict.PaneKeysUsage, dict.Dict.PaneKeysFailed, "keys", 2, -1, func(rq *panecmd.Request, rest []string) { rq.Keys = rest })
}

// runPaneClose is "kisui pane close <name|id>": close the pane of the machine
// that has the name or id. Any pane is closed; closing the last pane of a tab
// closes the tab.
func runPaneClose(args []string) int {
	return runPaneTo(args, dict.Dict.PaneCloseUsage, dict.Dict.PaneCloseFailed, "close", 1, 1, func(*panecmd.Request, []string) {})
}

// paneTo is what the arguments of a command that acts on another pane say.
type paneTo struct {
	machine string
	// words are the pane and what follows it.
	words []string
}

// paneToArgs are the arguments of runPaneTo. What follows --machine is taken as
// it is written, so that a text to type may begin with "-"; only the "--" before
// it is left out (afterMark).
var paneToArgs = args.Of(
	args.Text("--machine", func(p *paneTo) *string { return &p.machine }),
	args.Verbatim(func(p *paneTo) *[]string { return &p.words }),
)

// afterMark is words without the "--" that says "no flag from here on", which
// may stand before the pane or right after it. A command that needs least words
// keeps a "--" that it needs as one of them, so that "kisui pane send <pane> --"
// types "--".
func afterMark(words []string, least int) []string {
	if len(words) <= least {
		return words
	}
	if at := slices.Index(words[:2], "--"); at >= 0 {
		return slices.Concat(words[:at], words[at+1:])
	}
	return words
}

// runPaneTo runs a "kisui pane <cmd> [--machine <machine>] <name|id> ..." that
// acts on another pane: after the --machine (the pane is on that machine), args
// has least to most words (most < 0: no limit), the first is the pane, and fill
// puts the rest in the request. It returns the process exit code.
func runPaneTo(argv []string, usageText dict.Sentence, failed func(dict.Dict, error) string, cmd string, least, most int, fill func(rq *panecmd.Request, rest []string)) int {
	usage := usageText(dict.Current())
	if subcommand.IsHelp(argv) {
		fmt.Println(usage)
		return 0
	}
	to, err := paneToArgs.Parse(argv)
	words := afterMark(to.words, least)
	if err != nil || len(words) < least || (most >= 0 && len(words) > most) || words[0] == "" {
		fmt.Fprintln(os.Stderr, usage)
		return 2
	}
	pane, err := panecmd.FromEnv()
	if err != nil {
		fmt.Fprintln(os.Stderr, dict.Current().PaneOutside())
		return 1
	}
	rq := panecmd.Request{
		Cmd:        cmd,
		To:         words[0],
		Machine:    to.machine,
		Pane:       "",
		Token:      "",
		Target:     "",
		Dir:        "",
		Argv:       nil,
		Cwd:        "",
		Env:        nil,
		Title:      "",
		Name:       "",
		Text:       "",
		Keys:       nil,
		Lines:      0,
		Workspace:  "",
		New:        false,
		Connection: "",
		Variant:    "",
		SQL:        "",
		MaxRows:    0,
		Command:    "",
		Args:       nil,
		Long:       false,
		Probe:      false,
		Program:    "",
	}
	fill(&rq, words[1:])
	if _, err := pane.Do(rq); err != nil {
		fmt.Fprintln(os.Stderr, paneError(err, failed))
		return 1
	}
	return 0
}
