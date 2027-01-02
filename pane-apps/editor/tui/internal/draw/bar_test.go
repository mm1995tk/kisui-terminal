package draw_test

import (
	"strings"
	"testing"

	"github.com/charmbracelet/x/ansi"

	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/core"
	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/tui/internal/draw"
)

func say(text string) core.Span {
	return core.Span{Text: text, Style: "", Bg: "", Bold: false, Italic: false, Underline: false, Strike: false, Link: ""}
}

// A bar that does not fit gives way in the order that core.Bar says, and is
// always as wide as it is asked to be.
func TestBarGivesWay(t *testing.T) {
	button := say(" c ")
	button.Link = core.ActionPrefix + "copy"
	bar := core.NoBar()
	bar.Left, bar.Tail, bar.Right, bar.Shrink = []core.Span{button, say("a long name"), say(" +1")}, []core.Span{say(" note")}, []core.Span{say(" [x]")}, 1
	short, cut, hide := core.NoBar(), bar, bar
	short.Left, short.Short, short.Right = []core.Span{say("changes viewed 1/2")}, []core.Span{say("changes 1/2")}, []core.Span{say(" PR")}
	cut.Give, hide.Give = core.GiveCut, core.GiveHide
	wide := core.NoBar()
	wide.Left = []core.Span{say(" 比較 →比較"), say("main")}
	for _, c := range []struct {
		name string
		bar  core.Bar
		w    int
		want string
	}{
		{name: "fits", bar: bar, w: 28, want: " c a long name +1 note   [x]"},
		{name: "the tail is cut", bar: bar, w: 23, want: " c a long name +1 n [x]"},
		{name: "the name shrinks", bar: bar, w: 18, want: " c a long … +1 [x]"},
		{name: "the button goes", bar: bar, w: 14, want: "a long… +1 [x]"},
		{name: "the short words", bar: short, w: 18, want: "changes 1/2     PR"},
		{name: "the right end is cut", bar: cut, w: 8, want: "a … +1 ["},
		{name: "the right end goes", bar: hide, w: 20, want: " c a long name +1 no"},
		{name: "a wide character is cut", bar: wide, w: 8, want: " 比較 → "},
	} {
		if got := ansi.Strip(draw.Bar(c.bar, c.w)); got != c.want {
			t.Errorf("%s: %q, want %q", c.name, got, c.want)
		}
	}
	for w := range 40 {
		for _, b := range []core.Bar{bar, short, cut, hide, wide} {
			if got := ansi.StringWidth(draw.Bar(b, w)); got != w && !(b.Give == core.GiveNone && w < 4) {
				t.Errorf("a bar of %d cells is %d wide: %q", w, got, ansi.Strip(draw.Bar(b, w)))
			}
		}
	}
}

// BarAction finds the button where Bar draws it.
func TestBarAction(t *testing.T) {
	copyIt, toggle := say(" c "), say(" [x]")
	copyIt.Link, toggle.Link = core.ActionPrefix+"copy", core.ActionPrefix+"toggle"
	bar := core.NoBar()
	bar.Left, bar.Right = []core.Span{copyIt, say("name")}, []core.Span{toggle}
	got := make([]string, 20)
	for x := range got {
		got[x] = draw.BarAction(bar, 20, x)
	}
	want := append(append([]string{"copy", "copy", "copy"}, make([]string, 13)...), "toggle", "toggle", "toggle", "toggle")
	if strings.Join(got, ",") != strings.Join(want, ",") {
		t.Errorf("actions = %q, want %q", got, want)
	}
}

// A row of a tree is as wide as the tree however little room there is, and Give
// says what stays in a row that is too long.
func TestTreeGivesWay(t *testing.T) {
	node := core.TreeNode{
		Depth: 0, Fold: core.FoldNone, Mark: say("✓"), Icon: say("M "), Label: say("画面.go"),
		Right: []core.Span{say(" ●3"), say(" +12"), say(" -5 ")}, Selected: false, Current: false, ID: "",
	}
	tree := func(give core.Give) core.Tree {
		return core.Tree{ID: "", Head: core.NoBar(), Nodes: []core.TreeNode{node}, Top: 0, Total: 1, Focused: false, Guides: false, Glyphs: false, Give: give, Empty: ""}
	}
	for _, c := range []struct {
		give core.Give
		w    int
		want string
	}{
		{give: core.GiveCut, w: 20, want: "✓M 画面.… ●3 +12 -5 "},
		{give: core.GiveCut, w: 10, want: "✓M  ●3 +12"},
		{give: core.GiveNone, w: 13, want: "✓M ●3 +12 -5 "},
	} {
		if got := ansi.Strip(draw.Tree(tree(c.give), c.w, 2, false)[1]); got != c.want {
			t.Errorf("Give %q in %d cells: %q, want %q", c.give, c.w, got, c.want)
		}
	}
	for w := range 40 {
		for _, give := range []core.Give{core.GiveNone, core.GiveCut} {
			if row := draw.Tree(tree(give), w, 2, false)[1]; ansi.StringWidth(row) != w {
				t.Errorf("a row of %d cells is %d wide: %q", w, ansi.StringWidth(row), ansi.Strip(row))
			}
		}
	}
}
