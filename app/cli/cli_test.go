package cli_test

import (
	"errors"
	"strings"
	"testing"

	"github.com/mm1995tk/kisui-terminal/app/cli/clitest"
	"github.com/mm1995tk/kisui-terminal/app/core/panecmd"
	"github.com/mm1995tk/kisui-terminal/app/dict"
)

// The first words choose the command, also one of an App and one in a group, and
// the rest are its arguments. Its exit code is that of kisui.
func TestCommandOfTheWords(t *testing.T) {
	t.Parallel()
	sh := clitest.Outside(t)
	for args, want := range map[string]clitest.Result{
		"both":        {Code: 7, Out: "both []\n", Err: ""},
		"both -v":     {Code: 7, Out: "both [\"-v\"]\n", Err: ""},
		"both stop t": {Code: 0, Out: "stop [\"t\"]\n", Err: ""},
		"both t stop": {Code: 7, Out: "both [\"t\" \"stop\"]\n", Err: ""},
		"group inner": {Code: 3, Out: "inner []\n", Err: ""},
	} {
		if got := sh.Kisui(strings.Fields(args)...); got != want {
			t.Errorf("kisui %s: %+v, want %+v", args, got, want)
		}
	}
}

// Words that are no command show the commands there are after the words before
// them, as a mistake.
func TestNoSuchCommand(t *testing.T) {
	t.Parallel()
	sh := clitest.Outside(t)
	for _, args := range []string{"", "nope", "group", "group nope"} {
		r := sh.Kisui(strings.Fields(args)...)
		if r.Code != 2 || r.Out != "" || !strings.Contains(r.Err, "kisui group inner") {
			t.Errorf("kisui %s: %+v", args, r)
		}
		if all := !strings.HasPrefix(args, "group"); strings.Contains(r.Err, "kisui open") != all {
			t.Errorf("kisui %s: the other commands are shown: %v, want %v\n%s", args, !all, all, r.Err)
		}
	}
}

// The help has a line for every command, also those in a group and those of the
// Apps, which come after the ones about panes, tabs and machines. What is not for
// people is not in it.
func TestHelp(t *testing.T) {
	t.Parallel()
	sh := clitest.Outside(t)
	r := sh.Kisui("--help")
	if r.Code != 0 || r.Err != "" {
		t.Errorf("--help: %+v", r)
	}
	if short := sh.Kisui("-h"); short != r {
		t.Errorf("-h: %+v, --help: %+v", short, r)
	}
	at := 0
	for _, want := range []string{
		"kisui serve", "kisui attach", "kisui open <file|url>", "kisui notify <text>", "kisui clipboard copy", "kisui clipboard paste",
		"kisui pane send [--machine <machine>] <name|id> <text>", "kisui pane keys [--machine <machine>] <name|id> <key>...",
		"kisui pane close [--machine <machine>] <name|id>", "kisui machine terminal ",
		"kisui both [-v]", "kisui both stop <tab>", "kisui group inner", "kisui sidebar toggle", "kisui --version", "kisui --help",
	} {
		i := strings.Index(r.Out, "\n  "+want)
		if i < at {
			t.Errorf("the help has no %q, or not after the one before:\n%s", want, r.Out)
		}
		at = max(at, i)
	}
	if strings.Contains(r.Out, "kisui app") || strings.Contains(r.Out+dict.Current().OpenUsage(), "--app") {
		t.Errorf("the help shows the apps:\n%s", r.Out)
	}
	if group := sh.Kisui("group", "--help"); group.Code != 0 || !strings.Contains(group.Out, "kisui group inner") || strings.Contains(group.Out, "kisui open") {
		t.Errorf("the help of a group: %+v", group)
	}
}

// A command for a pane says so where there is none, and when its kisui serve is
// gone.
func TestOutsideAPane(t *testing.T) {
	t.Parallel()
	here, gone := clitest.Outside(t), clitest.Outside(t)
	gone.Env = append(gone.Env, panecmd.EnvSocket+"="+gone.Home+"/serve.rpc", panecmd.EnvPane+"=t1", panecmd.EnvToken+"=secret")
	for _, args := range []string{
		"open a.png", "update", "pane split --right", "pane title a", "pane list", "pane read foo --lines 200", "pane open --workspace w --name r",
		"pane send foo a", "pane keys foo esc ctrl+c", "pane close foo", "pane focus foo", "tab list", "workspace context",
	} {
		words := strings.Fields(args)
		if got := here.Kisui(words...); got != (clitest.Result{Code: 1, Out: "", Err: dict.Current().PaneOutside() + "\n"}) {
			t.Errorf("kisui %s: %+v", args, got)
		}
		if got := gone.Kisui(words...); got.Code != 1 || got.Out != "" || !strings.HasPrefix(got.Err, dict.Current().PaneNoServe(errors.New(""))) {
			t.Errorf("kisui %s without its serve: %+v", args, got)
		}
	}
}
