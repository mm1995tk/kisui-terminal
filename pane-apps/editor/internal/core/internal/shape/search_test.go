package shape_test

import (
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/core/internal/color/style"
	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/core/internal/feature/search"
	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/core/internal/screen/view"
	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/core/internal/settings"
	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/core/internal/shape"
)

// foundLine is the search window of one line found, which is matched at hits: the line
// in the list, and in the file beside it.
func foundLine(t *testing.T, line string, hits [][2]int) (inList, inFile []style.Span) {
	t.Helper()
	p := search.NewPanel(settings.Search{Exclude: nil, Include: nil})
	p.Show(search.FQuery)
	p.Res().Hits = []*search.Hit{{Path: "/x/a.txt", Row: 0, Line: line, New: "", Spans: hits, Repls: nil, Skip: false}}
	p.View().Lines = [][]rune{[]rune(line)}
	w, ok := shape.Search(shape.SearchIn{Panel: p, Root: "/x", Rows: 10, Toggles: nil, Keys: nil})
	if !ok {
		t.Fatal("the search window is not open")
	}
	found := w.Body[2].(view.Split)
	return found.First.(view.List).Items[0].Detail, found.Second.(view.Text).Lines[0].Spans
}

// A search can match where there is no character, as "^" does: a span with no
// text says where. The list leaves out the space the line begins with, unless it is
// matched.
func TestMatchesOfALineFound(t *testing.T) {
	said := func(spans []style.Span) string {
		out := ""
		for _, s := range spans {
			switch {
			case s.Bg == style.StyleMatch:
				out += "[" + s.Text + "]"
			case s.Text == "":
				out += "|" // between two hits that touch
			default:
				out += s.Text
			}
		}
		return out
	}
	for _, c := range []struct {
		hits           [][2]int
		inList, inFile string
	}{
		{hits: nil, inList: "a b", inFile: " a b"},
		{hits: [][2]int{{1, 2}, {3, 4}}, inList: "[a] [b]", inFile: " [a] [b]"},
		{hits: [][2]int{{0, 0}}, inList: "[] a b", inFile: "[] a b"},
		{hits: [][2]int{{4, 4}}, inList: "a b[]", inFile: " a b[]"},
		{hits: [][2]int{{1, 2}, {2, 4}}, inList: "[a]|[ b]", inFile: " [a]|[ b]"},
		{hits: [][2]int{{2, 9}, {9, 12}}, inList: "a[ b]", inFile: " a[ b]"},
		{hits: [][2]int{{8, 9}, {9, 9}}, inList: "a b", inFile: " a b"},
	} {
		inList, inFile := foundLine(t, "\ta b", c.hits)
		if got := said(inList); got != c.inList {
			t.Errorf("%v in the list: %q, want %q", c.hits, got, c.inList)
		}
		if got := said(inFile); got != c.inFile {
			t.Errorf("%v in the file: %q, want %q", c.hits, got, c.inFile)
		}
	}
}

// room is how many characters of a long line the list has on either side of its first
// match.
const room = 1000

// Of a long line the list has the part around its first match, which is what a row has
// room for, and making it does not take longer for each match.
func TestHitOfALongLine(t *testing.T) {
	const n, first = 200_000, 50_000
	line := strings.Repeat("b", first) + strings.Repeat("a", n-first)
	var hits [][2]int
	for i := first; i < n; i++ {
		hits = append(hits, [2]int{i, i + 1})
	}

	start := time.Now()
	inList, inFile := foundLine(t, line, hits)
	if took := time.Since(start); took > 10*time.Second {
		t.Errorf("it took %v", took)
	}
	if text := spansText(inList); text != strings.Repeat("b", room)+strings.Repeat("a", room) || inList[1].Bg != style.StyleMatch {
		t.Errorf("the list has %d characters of the line", len(text))
	}
	if got, want := len(inFile), 1+2*len(hits)-1; got != want { // a space between two matches
		t.Errorf("%d spans, want %d", got, want)
	}
}

// A match that goes on past the part of a long line in the list is cut there, and one
// that is all outside it is left out.
func TestMatchesAtTheEndOfTheRoom(t *testing.T) {
	const first = 5000
	line := strings.Repeat("b", 2*first)
	inList, _ := foundLine(t, line, [][2]int{{first, first + 1}, {first + room - 1, first + room + 5}, {first + room + 7, first + room + 9}})
	var got []int
	for _, s := range inList {
		n := len(s.Text)
		if s.Bg == style.StyleMatch {
			n = -n
		}
		got = append(got, n)
	}
	if want := []int{room, -1, room - 2, -1}; !slices.Equal(got, want) {
		t.Errorf("the lengths of the spans (negative: matched) = %v, want %v", got, want)
	}
}

func spansText(spans []style.Span) string {
	out := ""
	for _, s := range spans {
		out += s.Text
	}
	return out
}
