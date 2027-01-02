package cli_test

import (
	"testing"

	"github.com/mm1995tk/kisui-terminal/app/cli/clitest"
	"github.com/mm1995tk/kisui-terminal/app/dict"
)

func TestPaneOpen(t *testing.T) {
	t.Parallel()
	sh := clitest.InPane(t, `{"ok":true,"id":"t2"}`)
	sh.CheckAsks(`{"cmd":"open-tab","workspace":"w","name":"r","cwd":"$PWD"}`, "pane", "open", "--name", "r", "--workspace", "w")
	sh.CheckAsks(`{"cmd":"open-tab","workspace":"w","name":"r","cwd":"$PWD"}`, "pane", "open", "--workspace", "w", "--name", "r", "--")
	sh.CheckAsks(`{"cmd":"open-tab","workspace":"w","name":"r","cwd":"$PWD"}`, "pane", "open", "--workspace", "w", "--name", "r", "--cwd", "sub/..")
	sh.CheckAsks(`{"cmd":"open-tab","workspace":"review","name":"reviewer","cwd":"$PWD","argv":["$DIR/bin/htop"],"env":["PATH=$DIR/bin"]}`, "pane", "open", "--workspace", "review", "--name", "reviewer", "--", "htop")
	sh.CheckAsks(`{"cmd":"open-tab","workspace":"a b","new":true,"name":"r","cwd":"/src","argv":["$DIR/bin/htop","-x"],"env":["PATH=$DIR/bin"]}`, "pane", "open", "--workspace=a b", "--new", "--name=r", "--cwd", "/src/", "htop", "-x")
	sh.CheckAsks(`{"cmd":"open-tab","workspace":"w","name":"r","cwd":"$PWD","argv":["$DIR/bin/htop","--name","x"],"env":["PATH=$DIR/bin"]}`, "pane", "open", "--workspace", "w", "--name", "r", "htop", "--name", "x")
	// the folder and the command of another machine are sent as they are
	sh.CheckAsks(`{"cmd":"open-tab","workspace":"w","name":"r","machine":"dev","argv":["/bin/nothere"]}`, "pane", "open", "--workspace", "w", "--name", "r", "--machine", "dev", "/bin/nothere")
	sh.CheckAsks(`{"cmd":"open-tab","workspace":"w","name":"r","machine":"dev","cwd":"/srv"}`, "pane", "open", "--workspace", "w", "--name", "r", "--machine", "dev", "--cwd", "/srv/")
	for _, c := range []struct {
		args []string
		why  string
	}{
		{[]string{"nothere"}, dict.Current().PaneOpenNotFound("nothere")},
		{[]string{"--machine", "dev", "htop"}, dict.Current().PaneOpenCmdAbs("htop")},
		{[]string{"--machine", "dev", "--cwd", "src"}, dict.Current().PaneOpenCwdAbs("src")},
	} {
		args := append([]string{"pane", "open", "--workspace", "w", "--name", "r"}, c.args...)
		if r := sh.Kisui(args...); r != (clitest.Result{Code: 1, Out: "", Err: c.why + "\n"}) || sh.Requests() != nil {
			t.Errorf("kisui %q: %+v", args, r)
		}
	}
	good := []string{"--workspace", "w", "--name", "r"}
	clitest.CheckUsage(
		t, "pane open", dict.Current().PaneOpenUsage(),
		[]string{"--workspace", "w"}, []string{"--name", "r"}, []string{"--workspace", "w", "--name"}, []string{"--workspace", " ", "--name", "r"},
		append(good, "--workspace", "v"), append(good, "--new", "--new"), append(good, "--new=yes"),
		append(good, "--machine="), append(good, "--machine", "a", "--machine", "b"), append(good, "--bogus"),
	)
}
