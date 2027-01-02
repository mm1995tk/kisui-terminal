package cli_test

import (
	"errors"
	"strings"
	"testing"

	"github.com/mm1995tk/kisui-terminal/core/panecmd"
	"github.com/mm1995tk/kisui-terminal/dict"
)

// The first words choose the command, also one of an App and one in a group, and
// the rest are its arguments. Its exit code is that of kisui.
func TestCommandOfTheWords(t *testing.T) {
	t.Parallel()
	sh := outside(t)
	for args, want := range map[string]result{
		"both":        {code: 7, out: "both []\n", err: ""},
		"both -v":     {code: 7, out: "both [\"-v\"]\n", err: ""},
		"both stop t": {code: 0, out: "stop [\"t\"]\n", err: ""},
		"both t stop": {code: 7, out: "both [\"t\" \"stop\"]\n", err: ""},
		"group inner": {code: 3, out: "inner []\n", err: ""},
	} {
		if got := sh.kisui(strings.Fields(args)...); got != want {
			t.Errorf("kisui %s: %+v, want %+v", args, got, want)
		}
	}
}

// Words that are no command show the commands there are after the words before
// them, as a mistake.
func TestNoSuchCommand(t *testing.T) {
	t.Parallel()
	sh := outside(t)
	for _, args := range []string{"", "nope", "group", "group nope"} {
		r := sh.kisui(strings.Fields(args)...)
		if r.code != 2 || r.out != "" || !strings.Contains(r.err, "kisui group inner") {
			t.Errorf("kisui %s: %+v", args, r)
		}
		if all := !strings.HasPrefix(args, "group"); strings.Contains(r.err, "kisui open") != all {
			t.Errorf("kisui %s: the other commands are shown: %v, want %v\n%s", args, !all, all, r.err)
		}
	}
}

// The help has a line for every command, also those in a group and those of the
// Apps, which come after the ones about panes, tabs and machines. What is not for
// people is not in it.
func TestHelp(t *testing.T) {
	t.Parallel()
	sh := outside(t)
	r := sh.kisui("--help")
	if r.code != 0 || r.err != "" {
		t.Errorf("--help: %+v", r)
	}
	if short := sh.kisui("-h"); short != r {
		t.Errorf("-h: %+v, --help: %+v", short, r)
	}
	at := 0
	for _, want := range []string{
		"kisui serve", "kisui attach", "kisui open <file|url>", "kisui notify <text>", "kisui clipboard copy", "kisui clipboard paste",
		"kisui pane send [--machine <machine>] <name|id> <text>", "kisui pane keys [--machine <machine>] <name|id> <key>...",
		"kisui pane close [--machine <machine>] <name|id>", "kisui machine terminal ",
		"kisui both [-v]", "kisui both stop <tab>", "kisui group inner", "kisui sidebar toggle", "kisui --version", "kisui --help",
	} {
		i := strings.Index(r.out, "\n  "+want)
		if i < at {
			t.Errorf("the help has no %q, or not after the one before:\n%s", want, r.out)
		}
		at = max(at, i)
	}
	if strings.Contains(r.out, "kisui app") || strings.Contains(r.out+dict.Current().OpenUsage(), "--app") {
		t.Errorf("the help shows the apps:\n%s", r.out)
	}
	if group := sh.kisui("group", "--help"); group.code != 0 || !strings.Contains(group.out, "kisui group inner") || strings.Contains(group.out, "kisui open") {
		t.Errorf("the help of a group: %+v", group)
	}
}

// A command for a pane says so where there is none, and when its kisui serve is
// gone.
func TestOutsideAPane(t *testing.T) {
	t.Parallel()
	here, gone := outside(t), outside(t)
	gone.env = append(gone.env, panecmd.EnvSocket+"="+gone.home+"/serve.rpc", panecmd.EnvPane+"=t1", panecmd.EnvToken+"=secret")
	for _, args := range []string{
		"open a.png", "update", "pane split --right", "pane title a", "pane list", "pane read foo --lines 200", "pane open --workspace w --name r",
		"pane send foo a", "pane keys foo esc ctrl+c", "pane close foo", "pane focus foo", "tab list", "workspace context",
	} {
		words := strings.Fields(args)
		if got := here.kisui(words...); got != (result{code: 1, out: "", err: dict.Current().PaneOutside() + "\n"}) {
			t.Errorf("kisui %s: %+v", args, got)
		}
		if got := gone.kisui(words...); got.code != 1 || got.out != "" || !strings.HasPrefix(got.err, dict.Current().PaneNoServe(errors.New(""))) {
			t.Errorf("kisui %s without its serve: %+v", args, got)
		}
	}
}
