package main

import (
	"fmt"
	"math"
	"os"
	"path/filepath"
	"strings"

	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/cli"
	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/cli/ctlclient"
	"github.com/mm1995tk/kisui-terminal/support/args"
)

// subcommand is a command that does not start an editor.
type subcommand struct {
	// usage is how it is written, for arguments it does not take.
	usage func() string
	// parse makes what it does out of its arguments. ok is false when they are not
	// ones it takes. do gives what it says when it is done, "" for nothing.
	parse func(argv []string) (do func() (string, error), ok bool)
}

// run does the command and returns the exit code.
func (c subcommand) run(argv []string) int {
	cli.Text() // for the language of what it says
	do, ok := c.parse(argv)
	if !ok {
		fmt.Fprintln(os.Stderr, c.usage())
		return 2
	}
	said, err := do()
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		return 1
	}
	if said != "" {
		fmt.Println(said)
	}
	return 0
}

var subcommands = map[string]subcommand{
	"diff":  {usage: func() string { return "usage: shj diff [path]" }, parse: parseDiff},
	"exec":  {usage: func() string { return cli.Text().ControlUsageExec() }, parse: parseExec},
	"point": {usage: func() string { return cli.Text().ControlUsagePoint() }, parse: parsePoint},
	"tour":  {usage: func() string { return cli.Text().ControlUsageTour() }, parse: parseTour},
	"mark":  {usage: func() string { return cli.Text().ControlUsageMark() }, parse: parseMark},
	"skill": {usage: func() string { return cli.Text().SkillUsage() }, parse: parseSkill},
}

var (
	// words are the arguments of a command that takes only plain words.
	words = args.Of(args.All(func(w *[]string) *[]string { return w }))
	// text is the arguments of a command that ends in words of the user, which may
	// begin with "-".
	text = args.Of(args.Verbatim(func(w *[]string) *[]string { return w }))
)

// between reads argv with spec: least to most words.
func between(spec args.Spec[[]string], argv []string, least, most int) ([]string, bool) {
	w, err := spec.Parse(argv)
	return w, err == nil && len(w) >= least && len(w) <= most
}

// noLimit is the most words of a command that takes any number of them.
const noLimit = math.MaxInt

// onPath is do with the absolute path of path, which is from the current folder.
func onPath(path string, do func(ctlclient.Target, string) (string, error)) func() (string, error) {
	return func() (string, error) {
		abs, err := filepath.Abs(path)
		if err != nil {
			return "", err
		}
		return do(targetFrom(os.Getenv), abs)
	}
}

// onPathOrAll is onPath with the only word of w, or do with "" when there is none.
func onPathOrAll(w []string, do func(ctlclient.Target, string) (string, error)) func() (string, error) {
	if len(w) == 0 {
		return func() (string, error) { return do(targetFrom(os.Getenv), "") }
	}
	return onPath(w[0], do)
}

func parseDiff(argv []string) (func() (string, error), bool) {
	w, ok := between(words, argv, 0, 1)
	return onPathOrAll(w, ctlclient.Diff), ok
}

func parseExec(argv []string) (func() (string, error), bool) {
	w, ok := between(text, argv, 1, noLimit)
	return func() (string, error) { return ctlclient.Exec(targetFrom(os.Getenv), strings.Join(w, " ")) }, ok
}

func parsePoint(argv []string) (func() (string, error), bool) {
	w, ok := between(text, argv, 2, noLimit)
	if !ok {
		return nil, false
	}
	return onPath(w[0], func(t ctlclient.Target, path string) (string, error) {
		return ctlclient.Point(t, path, w[1], strings.Join(w[2:], " "))
	}), true
}

func parseTour(argv []string) (func() (string, error), bool) {
	w, ok := between(words, argv, 1, 1)
	if !ok {
		return nil, false
	}
	return func() (string, error) {
		if w[0] == "-" {
			return ctlclient.Tour(targetFrom(os.Getenv), os.Stdin)
		}
		// not support/regular: the user names the file, and it may be a pipe ("shj tour <(...)")
		f, err := os.Open(w[0]) //nolint:forbidigo // see above
		if err != nil {
			return "", err
		}
		defer f.Close()
		return ctlclient.Tour(targetFrom(os.Getenv), f)
	}, true
}

// parseMark reads add <path> <line> <text>, list, or clear [path].
func parseMark(argv []string) (func() (string, error), bool) {
	if len(argv) == 0 {
		return nil, false
	}
	switch argv[0] {
	case "add":
		w, ok := between(text, argv[1:], 3, noLimit)
		if !ok {
			return nil, false
		}
		return onPath(w[0], func(t ctlclient.Target, path string) (string, error) {
			return ctlclient.MarkAdd(t, path, w[1], strings.Join(w[2:], " "))
		}), true
	case "list":
		_, ok := between(words, argv[1:], 0, 0)
		return func() (string, error) { return ctlclient.MarkList(targetFrom(os.Getenv)) }, ok
	case "clear":
		w, ok := between(words, argv[1:], 0, 1)
		return onPathOrAll(w, ctlclient.MarkClear), ok
	}
	return nil, false
}

// parseSkill reads install [dir].
func parseSkill(argv []string) (func() (string, error), bool) {
	w, ok := between(words, argv, 1, 2)
	if !ok || w[0] != "install" {
		return nil, false
	}
	return func() (string, error) {
		var dir string
		if len(w) == 2 {
			dir = w[1]
		} else {
			home, err := os.UserHomeDir()
			if err != nil {
				return "", err
			}
			dir = ctlclient.SkillDir(home)
		}
		path, err := ctlclient.InstallSkill(dir)
		if err != nil {
			return "", err
		}
		return cli.Text().SkillWritten(path), nil
	}, true
}
