package cli_test

import (
	"testing"

	"github.com/mm1995tk/kisui-terminal/dict"
)

func TestPaneWindow(t *testing.T) {
	t.Parallel()
	sh := window(t, `{"moved":true}`)
	sh.checkAsks(
		"pane",
		asks{[]string{"focus", "a"}, `{"cmd":"window","command":"pane.focus","args":{"pane":"a"}}`},
		asks{[]string{"focus", "--machine", "dev", "a"}, `{"cmd":"window","command":"pane.focus","args":{"pane":"a","machine":"dev"}}`},
		asks{[]string{"zoom", "a"}, `{"cmd":"window","command":"pane.zoom","args":{"pane":"a"}}`},
		asks{[]string{"swap", "--machine", "dev", "worker", "--left"}, `{"cmd":"window","command":"pane.swap","args":{"pane":"worker","machine":"dev","dir":"left"}}`},
		asks{[]string{"resize", "a", "--right", "50"}, `{"cmd":"window","command":"pane.resize","args":{"pane":"a","dir":"right","steps":50}}`},
	)
	still := window(t, `{"moved":false}`)
	if r := still.kisui("pane", "swap", "a", "--up"); r != (result{code: 0, out: "", err: dict.Current().PaneSwapEdge() + "\n"}) {
		t.Errorf("swap at the edge: %+v", r)
	}
	if r := still.kisui("pane", "resize", "a", "--down", "1"); r != (result{code: 0, out: "", err: dict.Current().PaneResizeEdge() + "\n"}) {
		t.Errorf("resize at the edge: %+v", r)
	}
	checkUsage(
		t, "pane focus", dict.Current().PaneFocusUsage(),
		nil, []string{"a", "b"}, []string{""}, []string{"--last"}, []string{"--bogus", "a"},
	)
	checkUsage(t, "pane swap", dict.Current().PaneSwapUsage(), []string{"a"}, []string{"a", "--left", "--up"}, []string{"--left"})
	checkUsage(t, "pane zoom", dict.Current().PaneZoomUsage(), nil, []string{"a", "--left"})
	checkUsage(
		t, "pane resize", dict.Current().PaneResizeUsage(),
		[]string{"a", "--right"}, []string{"a", "--right", "0"}, []string{"a", "--right", "51"}, []string{"a", "--right", "x"}, []string{"a", "--right", "05"}, []string{"a", "3"},
	)
}
