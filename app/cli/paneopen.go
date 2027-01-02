package cli

import (
	"fmt"
	"os"
	"os/exec"
	"path/filepath"

	"github.com/mm1995tk/kisui-terminal/app/core/panecmd"
	"github.com/mm1995tk/kisui-terminal/app/dict"
	"github.com/mm1995tk/kisui-terminal/support/args"
)

// runPaneOpen is "kisui pane open --workspace <name> [--new] --name <name>
// [--cwd <folder>] [--machine <machine>] [-- command ...]": the window adds a
// terminal tab at the end of its workspace of that name (a new workspace of that
// name with --new), and runs the command there (a shell when there is none), in
// the folder (the current one when there is no --cwd). The pane of the tab gets
// the name. The focus does not move. With --machine, the tab is a terminal of
// that machine: the folder and the command are the ones of that machine, so
// both are absolute paths there (no --cwd: the start folder of that machine).
// It returns the process exit code.
func runPaneOpen(args []string) int {
	if len(args) == 1 && (args[0] == "-h" || args[0] == "--help") {
		fmt.Println(dict.Current().PaneOpenUsage())
		return 0
	}
	op, ok := parseOpen(args)
	if !ok {
		fmt.Fprintln(os.Stderr, dict.Current().PaneOpenUsage())
		return 2
	}
	pane, err := panecmd.FromEnv()
	if err != nil {
		fmt.Fprintln(os.Stderr, dict.Current().PaneOutside())
		return 1
	}
	rq := panecmd.Request{
		Cmd:        "open-tab",
		Workspace:  op.workspace,
		New:        op.new,
		Name:       op.name,
		Machine:    op.machine,
		Pane:       "",
		Token:      "",
		Target:     "",
		Dir:        "",
		Argv:       nil,
		Cwd:        "",
		Env:        nil,
		Title:      "",
		To:         "",
		Text:       "",
		Keys:       nil,
		Lines:      0,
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
	if op.machine != "" {
		// the folder and the command of that machine cannot be looked up here
		if op.cwd != "" && !filepath.IsAbs(op.cwd) {
			fmt.Fprintln(os.Stderr, dict.Current().PaneOpenCwdAbs(op.cwd))
			return 1
		}
		if len(op.argv) > 0 && !filepath.IsAbs(op.argv[0]) {
			fmt.Fprintln(os.Stderr, dict.Current().PaneOpenCmdAbs(op.argv[0]))
			return 1
		}
		if op.cwd != "" {
			rq.Cwd = filepath.Clean(op.cwd)
		}
		rq.Argv = op.argv
	} else {
		wd, _ := os.Getwd()
		switch {
		case op.cwd == "":
			rq.Cwd = wd
		case filepath.IsAbs(op.cwd):
			rq.Cwd = filepath.Clean(op.cwd)
		default:
			rq.Cwd = filepath.Join(wd, op.cwd)
		}
		if len(op.argv) > 0 {
			argv, env, err := resolveCommand(op.argv)
			if err != nil {
				fmt.Fprintln(os.Stderr, dict.Current().PaneOpenNotFound(op.argv[0]))
				return 1
			}
			rq.Argv, rq.Env = argv, env
		}
	}
	if _, err := pane.Do(rq); err != nil {
		fmt.Fprintln(os.Stderr, paneError(err, dict.Dict.PaneOpenFailed))
		return 1
	}
	return 0
}

// open is what parseOpen reads.
type open struct {
	workspace, name, cwd, machine string
	new                           bool
	argv                          []string
}

// openArgs are the arguments of "kisui pane open": the flags, then the command
// (everything from the first word that is not a flag, or after "--").
var openArgs = args.Of(
	args.Text("--workspace", func(o *open) *string { return &o.workspace }),
	args.Text("--name", func(o *open) *string { return &o.name }),
	args.Text("--cwd", func(o *open) *string { return &o.cwd }),
	args.Text("--machine", func(o *open) *string { return &o.machine }),
	args.Switch(func(o *open) *bool { return &o.new }, "--new"),
	args.Tail(func(o *open) *[]string { return &o.argv }),
)

// parseOpen reads openArgs. It reports false when they are wrong, or when
// --workspace or --name is missing.
func parseOpen(argv []string) (open, bool) {
	op, err := openArgs.Parse(argv)
	return op, err == nil && op.workspace != "" && op.name != ""
}

// resolveCommand makes the first word of argv a full path, from the PATH of
// this pane, and gives that PATH as env: "kisui serve" starts the command from
// its own environment (kisui pane split and kisui pane open).
func resolveCommand(argv []string) (full, env []string, err error) {
	path, err := exec.LookPath(argv[0])
	if err == nil {
		path, err = filepath.Abs(path)
	}
	if err != nil {
		return nil, nil, err
	}
	if p, ok := os.LookupEnv("PATH"); ok {
		env = []string{"PATH=" + p}
	}
	return append([]string{path}, argv[1:]...), env, nil
}
