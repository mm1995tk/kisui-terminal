package cli_test

import (
	"testing"

	"github.com/mm1995tk/kisui-terminal/dict"
)

func TestPaneOpen(t *testing.T) {
	t.Parallel()
	sh := inPane(t, `{"ok":true,"id":"t2"}`)
	sh.checkAsks(
		"pane open",
		asks{[]string{"--name", "r", "--workspace", "w"}, `{"cmd":"open-tab","workspace":"w","name":"r","cwd":"$PWD"}`},
		asks{[]string{"--workspace", "w", "--name", "r", "--"}, `{"cmd":"open-tab","workspace":"w","name":"r","cwd":"$PWD"}`},
		asks{[]string{"--workspace", "w", "--name", "r", "--cwd", "sub/.."}, `{"cmd":"open-tab","workspace":"w","name":"r","cwd":"$PWD"}`},
		asks{[]string{"--workspace", "review", "--name", "reviewer", "--", "htop"}, `{
			"cmd":"open-tab","workspace":"review","name":"reviewer","cwd":"$PWD","argv":["$DIR/bin/htop"],"env":["PATH=$DIR/bin"]}`},
		asks{[]string{"--workspace=a b", "--new", "--name=r", "--cwd", "/src/", "htop", "-x"}, `{
			"cmd":"open-tab","workspace":"a b","new":true,"name":"r","cwd":"/src","argv":["$DIR/bin/htop","-x"],"env":["PATH=$DIR/bin"]}`},
		asks{[]string{"--workspace", "w", "--name", "r", "htop", "--name", "x"}, `{
			"cmd":"open-tab","workspace":"w","name":"r","cwd":"$PWD","argv":["$DIR/bin/htop","--name","x"],"env":["PATH=$DIR/bin"]}`},
		// the folder and the command of another machine are sent as they are
		asks{[]string{"--workspace", "w", "--name", "r", "--machine", "dev", "/bin/nothere"}, `{
			"cmd":"open-tab","workspace":"w","name":"r","machine":"dev","argv":["/bin/nothere"]}`},
		asks{[]string{"--workspace", "w", "--name", "r", "--machine", "dev", "--cwd", "/srv/"}, `{
			"cmd":"open-tab","workspace":"w","name":"r","machine":"dev","cwd":"/srv"}`},
	)
	for _, c := range []struct {
		args []string
		why  string
	}{
		{[]string{"nothere"}, dict.Current().PaneOpenNotFound("nothere")},
		{[]string{"--machine", "dev", "htop"}, dict.Current().PaneOpenCmdAbs("htop")},
		{[]string{"--machine", "dev", "--cwd", "src"}, dict.Current().PaneOpenCwdAbs("src")},
	} {
		args := append([]string{"pane", "open", "--workspace", "w", "--name", "r"}, c.args...)
		if r := sh.kisui(args...); r != (result{code: 1, out: "", err: c.why + "\n"}) || sh.requests() != nil {
			t.Errorf("kisui %q: %+v", args, r)
		}
	}
	good := []string{"--workspace", "w", "--name", "r"}
	checkUsage(
		t, "pane open", dict.Current().PaneOpenUsage(),
		[]string{"--workspace", "w"}, []string{"--name", "r"}, []string{"--workspace", "w", "--name"}, []string{"--workspace", " ", "--name", "r"},
		append(good, "--workspace", "v"), append(good, "--new", "--new"), append(good, "--new=yes"),
		append(good, "--machine="), append(good, "--machine", "a", "--machine", "b"), append(good, "--bogus"),
	)
}
