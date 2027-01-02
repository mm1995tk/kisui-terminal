package backend

import (
	"bytes"
	"fmt"
	"strings"
	"testing"

	"github.com/mattn/go-runewidth"

	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/core"
)

// cellsOf is how many cells s is drawn in.
func cellsOf(s string) int {
	n := 0
	for _, w := range core.Graphemes(s) {
		n += w
	}
	return n
}

// A line is as wide as its spans are drawn: a character that is not is a span
// with its width.
func TestSpansAreAsWideAsTheLine(t *testing.T) {
	for _, c := range []struct {
		text   string
		edited string // the spans, and those with a width of their own
		read   string
	}{
		{text: "a → b", edited: "a → b", read: "a → b"},
		{text: "xか\u3099y", edited: "x|か\u3099:3|y", read: "xか\u3099y"},
		{text: "e\u0301\u200b.", edited: "e\u0301:2|\u200b:1|.", read: "e\u0301\u200b."},
		{text: "🇯🇵⚠\ufe0f", edited: "🇯🇵⚠\ufe0f", read: "🇯🇵⚠\ufe0f"},
		{text: "👍🏽\tz", edited: "👍🏽:4|    z", read: "👍🏽  z"},
	} {
		edited := maker(core.SideNone)
		edited.text.Edit = new(core.TextEdit)
		edited.text.Edit.TabWidth = core.UsualTabWidth
		for want, lm := range map[string]lineMaker{c.edited: edited, c.read: maker(core.SideNone)} {
			l := lm.line(row(0, c.text))
			var got []string
			drawn := 0
			for _, s := range l.Spans {
				if s.W > 0 {
					got = append(got, fmt.Sprintf("%s:%d", s.Text, s.W))
					drawn += s.W
				} else {
					got = append(got, s.Text)
					drawn += cellsOf(s.Text)
				}
			}
			if strings.Join(got, "|") != want || drawn != l.W {
				t.Errorf("%q: spans %q of %d cells in a line of %d, want %q", c.text, got, drawn, l.W, want)
			}
		}
	}
}

// The window draws → … ● in one cell, also where the locale is Japanese, in which
// a terminal may draw them in two.
func TestServeCountsAmbiguousCharactersAsOne(t *testing.T) {
	was := runewidth.DefaultCondition.EastAsianWidth
	runewidth.DefaultCondition.EastAsianWidth = true
	defer func() { runewidth.DefaultCondition.EastAsianWidth = was }()
	dir := folder(t, map[string]string{"a.txt": "→…●─①※\n"})
	var out bytes.Buffer
	open := func(p core.Port) (*core.State, error) { return core.New(p, dir, dir+"/a.txt", build()) }
	if err := Serve(open, strings.NewReader(`{"t":"attach"}`), &out, noHost()); err != nil {
		t.Fatal(err)
	}
	if got := core.VisualCol([]rune("→…●─①※"), 6, core.UsualTabWidth); got != 6 {
		t.Errorf("%d cells, want 6", got)
	}
}
