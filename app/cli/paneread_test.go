package cli_test

import (
	"testing"

	"github.com/mm1995tk/kisui-terminal/app/cli/clitest"
	"github.com/mm1995tk/kisui-terminal/app/dict"
)

func TestPaneRead(t *testing.T) {
	t.Parallel()
	sh := clitest.InPane(t, `{"ok":true,"id":"t3","text":"a\n  b\n"}`)
	for _, c := range []struct {
		args    []string
		request string
	}{
		{[]string{"foo"}, `{"cmd":"read","to":"foo"}`},
		{[]string{"foo", "--lines", "200"}, `{"cmd":"read","to":"foo","lines":200}`},
		{[]string{"--lines=5", "t3"}, `{"cmd":"read","to":"t3","lines":5}`},
		{[]string{"--lines", "0", "--", "-x"}, `{"cmd":"read","to":"-x"}`},
		{[]string{"--machine", "dev", "bar"}, `{"cmd":"read","to":"bar","machine":"dev"}`},
		{[]string{"bar", "--machine=local", "--lines", "3"}, `{"cmd":"read","to":"bar","machine":"local","lines":3}`},
	} {
		args := append([]string{"pane", "read"}, c.args...)
		if r := sh.Kisui(args...); r != (clitest.Result{Code: 0, Out: "a\n  b\n", Err: ""}) {
			t.Errorf("kisui %q: %+v", args, r)
		}
		sh.CheckAsked(args, c.request)
	}
	clitest.CheckUsage(
		t, "pane read", dict.Current().PaneReadUsage(),
		nil, []string{""}, []string{"foo", "bar"}, []string{"--", "a", "b"}, []string{"foo", "--json"},
		[]string{"foo", "--lines"}, []string{"foo", "--lines", "-1"}, []string{"foo", "--lines", "x"}, []string{"foo", "--lines=1", "--lines=2"},
		[]string{"foo", "--machine"}, []string{"foo", "--machine="}, []string{"foo", "--machine", "a", "--machine", "b"},
	)
}
