package cli

import (
	"fmt"
	"math"
	"os"

	"github.com/mm1995tk/kisui-terminal/app/core/panecmd"
	"github.com/mm1995tk/kisui-terminal/app/dict"
	"github.com/mm1995tk/kisui-terminal/support/args"
)

// runPaneRead is "kisui pane read <name|id> [--lines <n>] [--machine <machine>]":
// print the text on the screen of the pane of the machine (with --machine, of
// that machine) that has the name or id (of any workspace or tab), with no
// colors. --lines also prints n lines of the scrollback above the screen. It
// returns the process exit code.
func runPaneRead(args []string) int {
	if len(args) == 1 && (args[0] == "-h" || args[0] == "--help") {
		fmt.Println(dict.Current().PaneReadUsage())
		return 0
	}
	rd, ok := parseRead(args)
	if !ok {
		fmt.Fprintln(os.Stderr, dict.Current().PaneReadUsage())
		return 2
	}
	pane, err := panecmd.FromEnv()
	if err != nil {
		fmt.Fprintln(os.Stderr, dict.Current().PaneOutside())
		return 1
	}
	r, err := pane.Do(panecmd.Request{
		Cmd:        "read",
		To:         rd.target,
		Lines:      rd.lines,
		Machine:    rd.machine,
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
		fmt.Fprintln(os.Stderr, paneError(err, dict.Dict.PaneReadFailed))
		return 1
	}
	if _, err := os.Stdout.WriteString(r.Text); err != nil {
		fmt.Fprintln(os.Stderr, paneError(err, dict.Dict.PaneReadFailed))
		return 1
	}
	return 0
}

// read is what parseRead reads: the pane, the lines of the scrollback and the
// machine ("" for this one).
type read struct {
	target, machine string
	lines           int
}

// readArgs are the arguments of "kisui pane read": one name or id, and before
// or after it --lines <n> and --machine <machine>. A name that starts with "-"
// comes after "--".
var readArgs = args.Of(
	args.Text("--machine", func(r *read) *string { return &r.machine }),
	args.Int("--lines", func(r *read) *int { return &r.lines }, 0, math.MaxInt),
	args.One(func(r *read) *string { return &r.target }),
)

// parseRead reads readArgs. It reports false when they are wrong.
func parseRead(argv []string) (read, bool) {
	rd, err := readArgs.Parse(argv)
	return rd, err == nil
}
