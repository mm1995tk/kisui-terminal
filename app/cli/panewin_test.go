package cli_test

import (
	"testing"

	"github.com/mm1995tk/kisui-terminal/app/cli/clitest"
	"github.com/mm1995tk/kisui-terminal/app/dict"
)

func TestPaneWindow(t *testing.T) {
	t.Parallel()
	sh := clitest.Window(t, `{"moved":true}`)
	sh.CheckAsks(`{"cmd":"window","command":"pane.focus","args":{"pane":"a"}}`, "pane", "focus", "a")
	sh.CheckAsks(`{"cmd":"window","command":"pane.focus","args":{"pane":"a","machine":"dev"}}`, "pane", "focus", "--machine", "dev", "a")
	sh.CheckAsks(`{"cmd":"window","command":"pane.zoom","args":{"pane":"a"}}`, "pane", "zoom", "a")
	sh.CheckAsks(`{"cmd":"window","command":"pane.swap","args":{"pane":"worker","machine":"dev","dir":"left"}}`, "pane", "swap", "--machine", "dev", "worker", "--left")
	sh.CheckAsks(`{"cmd":"window","command":"pane.resize","args":{"pane":"a","dir":"right","steps":50}}`, "pane", "resize", "a", "--right", "50")
	still := clitest.Window(t, `{"moved":false}`)
	if r := still.Kisui("pane", "swap", "a", "--up"); r != (clitest.Result{Code: 0, Out: "", Err: dict.Current().PaneSwapEdge() + "\n"}) {
		t.Errorf("swap at the edge: %+v", r)
	}
	if r := still.Kisui("pane", "resize", "a", "--down", "1"); r != (clitest.Result{Code: 0, Out: "", Err: dict.Current().PaneResizeEdge() + "\n"}) {
		t.Errorf("resize at the edge: %+v", r)
	}
	clitest.CheckUsage(
		t, "pane focus", dict.Current().PaneFocusUsage(),
		nil, []string{"a", "b"}, []string{""}, []string{"--last"}, []string{"--bogus", "a"},
	)
	clitest.CheckUsage(t, "pane swap", dict.Current().PaneSwapUsage(), []string{"a"}, []string{"a", "--left", "--up"}, []string{"--left"})
	clitest.CheckUsage(t, "pane zoom", dict.Current().PaneZoomUsage(), nil, []string{"a", "--left"})
	clitest.CheckUsage(
		t, "pane resize", dict.Current().PaneResizeUsage(),
		[]string{"a", "--right"}, []string{"a", "--right", "0"}, []string{"a", "--right", "51"}, []string{"a", "--right", "x"}, []string{"a", "--right", "05"}, []string{"a", "3"},
	)
}
