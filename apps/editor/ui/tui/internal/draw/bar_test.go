package draw

import (
	"strings"
	"testing"

	"github.com/charmbracelet/x/ansi"

	"github.com/mm1995tk/kisui-terminal/apps/editor/core"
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
	} {
		if got := ansi.Strip(Bar(c.bar, c.w)); got != c.want {
			t.Errorf("%s: %q, want %q", c.name, got, c.want)
		}
	}
	for w := range 40 {
		for _, b := range []core.Bar{bar, short, cut, hide} {
			if got := ansi.StringWidth(Bar(b, w)); got != w && !(b.Give == core.GiveNone && w < 4) {
				t.Errorf("a bar of %d cells is %d wide: %q", w, got, ansi.Strip(Bar(b, w)))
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
		got[x] = BarAction(bar, 20, x)
	}
	want := append(append([]string{"copy", "copy", "copy"}, make([]string, 13)...), "toggle", "toggle", "toggle", "toggle")
	if strings.Join(got, ",") != strings.Join(want, ",") {
		t.Errorf("actions = %q, want %q", got, want)
	}
}
