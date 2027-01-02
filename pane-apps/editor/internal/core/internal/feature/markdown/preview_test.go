package markdown_test

import (
	"fmt"
	"strings"
	"testing"

	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/core/internal/color/style"
	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/core/internal/feature/markdown"
	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/core/internal/text/buffer"
)

// shownOver is the preview of a buffer with text, w columns wide.
func shownOver(text string, w int) markdown.Shown {
	b := buffer.New()
	b.Insert(text)
	b.Path = "/doc/x.md"
	b.Cur = buffer.Pos{Row: 0, Col: 0}
	preview := markdown.NewPreview()
	preview.Restore(markdown.PreviewSplit)
	return markdown.Shown{Preview: &preview, Buf: b, Width: w, Kit: testKit("")}
}

// rowsText is what the rows in view of v say, h rows high.
func rowsText(s *markdown.State, v markdown.Shown, h int) string {
	info, _ := s.Window(v, h)
	var rows []string
	for _, l := range info.Lines {
		rows = append(rows, strings.TrimSpace(lineText(l)))
	}
	return strings.Join(rows, "\n")
}

func TestPreviewModes(t *testing.T) {
	v := shownOver("text", 20)
	v.ShowText()
	if v.Mode() != markdown.PreviewSplit {
		t.Fatalf("a preview beside the text: mode %v", v.Mode())
	}
	v.Next()
	v.ShowText()
	if v.Mode() != markdown.PreviewSplit {
		t.Fatalf("a full preview gives the text its place: mode %v", v.Mode())
	}
	for _, want := range []markdown.PreviewMode{markdown.PreviewFull, markdown.PreviewOff, markdown.PreviewSplit} {
		if v.Next(); v.Mode() != want {
			t.Fatalf("mode %v, want %v", v.Mode(), want)
		}
	}
}

func TestWindowFollowsTheCursorUntilScrolled(t *testing.T) {
	s, v := newState(), shownOver(strings.Repeat("paragraph\n\n", 20), 20)
	top := func() int {
		info, _ := s.Window(v, 6)
		return info.Top
	}
	v.Scroll(3)
	if got := top(); got != 3 {
		t.Fatalf("scrolled to %d, want 3", got)
	}
	v.Buf.Cur.Row = len(v.Buf.Lines) - 1
	end := top()
	info, rows := s.Window(v, 6)
	if rows != 4 || end != info.Rows-rows {
		t.Fatalf("the cursor on the last line: top %d of %d, %d rows", end, info.Rows, rows)
	}
	v.Scroll(1000)
	if got := top(); got != end {
		t.Fatalf("scrolled past the end to %d, want %d", got, end)
	}
	v.Scroll(-1000)
	if got := top(); got != 0 {
		t.Fatalf("scrolled past the start to %d", got)
	}
}

// readImage has the image of v, whose file is not there, read: what is shown of it
// changes.
func readImage(t *testing.T, s *markdown.State, v markdown.Shown) {
	t.Helper()
	s.Loaded(only[markdown.Load](t, s.SyncImages(v.Buf.Path, []string{"none.png"})).Run())
}

func TestFitRendersAgainOnlyWhenSomethingChanged(t *testing.T) {
	s, v := newState(), shownOver("one", 20)
	// fitted is the first span of the document that Fit keeps, which is another one in
	// each document that is rendered.
	fitted := func() *style.Span {
		s.Fit(v)
		return &s.Part(v, 0, 1).Lines[0].Spans[0]
	}
	doc := fitted()
	if fitted() != doc {
		t.Fatal("nothing changed, and it was rendered again")
	}
	v.Buf.Insert("two ")
	if fitted() == doc || !strings.Contains(rowsText(s, v, 5), "two one") {
		t.Fatalf("the buffer changed: %q", rowsText(s, v, 5))
	}
	doc = fitted()
	readImage(t, s, v)
	if fitted() == doc {
		t.Fatal("an image changed, and it was not rendered again")
	}
}

func TestDragCopiesAndClickTogglesDetails(t *testing.T) {
	s, v := newState(), shownOver("<details>\n<summary>Title text</summary>\n\nsecret\n</details>\n", 40)
	title := strings.Index(lineText(s.Part(v, 0, 1).Lines[0]), "Title")
	at := func(col int) markdown.TextPos {
		return markdown.TextPos{Row: 0, Col: len([]rune(lineText(s.Part(v, 0, 1).Lines[0])[:title])) + col}
	}

	s.SelStart(v, at(0))
	if got := s.SelMove(v, at(4), false); got != "" {
		t.Fatalf("a drag not released: copied %q", got)
	}
	if c0, c1 := s.SelCols(v, 0, s.Part(v, 0, 1).Lines[0]); c1-c0 != 5 {
		t.Fatalf("a drag not released: selected [%d, %d)", c0, c1)
	}
	if got := s.SelMove(v, at(4), true); got != "Title" {
		t.Fatalf("copied %q", got)
	}
	if strings.Contains(rowsText(s, v, 10), "secret") {
		t.Fatal("a drag must not open the details")
	}

	for _, open := range []bool{true, false} {
		s.SelStart(v, at(1))
		if got := s.SelMove(v, at(1), true); got != "" {
			t.Fatalf("a click copies nothing, got %q", got)
		}
		if got := strings.Contains(rowsText(s, v, 10), "secret"); got != open {
			t.Fatalf("open = %v, want %v", got, open)
		}
	}
}

func TestSelectionEndsWithItsDocument(t *testing.T) {
	s, v := newState(), shownOver("hello world", 40)
	start := func() {
		s.SelStart(v, markdown.TextPos{Row: 0, Col: 0})
		s.SelMove(v, markdown.TextPos{Row: 0, Col: 4}, false)
		if c0, c1 := s.SelCols(v, 0, s.Part(v, 0, 1).Lines[0]); c0 != 0 || c1 != 5 {
			t.Fatalf("selected [%d, %d)", c0, c1)
		}
	}
	narrow := v
	narrow.Width = 30
	for name, change := range map[string]func() markdown.Shown{
		"another preview": func() markdown.Shown { return shownOver("hello world", 40) },
		"another width":   func() markdown.Shown { return narrow },
		"an image":        func() markdown.Shown { readImage(t, s, v); return v },
		"an edit":         func() markdown.Shown { v.Buf.Insert("x"); return v },
	} {
		start()
		now := change()
		if c0, c1 := s.SelCols(now, 0, s.Part(now, 0, 1).Lines[0]); c0 != c1 {
			t.Errorf("%s: still drawn on [%d, %d)", name, c0, c1)
		}
		if got := s.SelMove(now, markdown.TextPos{Row: 0, Col: 4}, true); got != "" || s.Dragging() {
			t.Errorf("%s: copied %q, dragging %v", name, got, s.Dragging())
		}
	}
}

// A pane higher than 3 rows has a margin of one above and below the text, and
// the scroll stops with the last row of the document on the last of the text.
func TestWindowMarginAndScrollLimits(t *testing.T) {
	for _, src := range []string{"", "short", strings.Repeat("paragraph\n\n", 12)} {
		t.Run(fmt.Sprintf("source_rows_%d", strings.Count(src, "\n")+1), func(t *testing.T) {
			s, v := newState(), shownOver(src, 30)
			// The same preview in shrinking and growing panes.
			for _, size := range [][2]int{{30, 8}, {12, 4}, {30, 3}, {12, 2}, {30, 1}, {12, 0}, {30, -1}, {12, 40}, {30, 8}} {
				h := size[1]
				v.Width = size[0]
				s.Fit(v)
				want := 0
				if h > 0 {
					want = 1
					if h > 3 {
						want = h - 2
					}
				}
				info, rows := s.Window(v, h)
				if rows != want || info.Top != 0 {
					t.Fatalf("%v: %d rows from %d, want %d from the top", size, rows, info.Top, want)
				}
				v.Scroll(1000)
				info, _ = s.Window(v, h)
				end := max(0, info.Rows-rows)
				if info.Top != end || len(info.Lines) != min(rows, info.Rows) {
					t.Fatalf("%v: at the end: %d lines from %d, want from %d", size, len(info.Lines), info.Top, end)
				}
				if rows > 0 && len(info.Lines) > 0 && info.Lines[len(info.Lines)-1].No != info.Rows-1 {
					t.Fatalf("%v: last document row missing", size)
				}
				v.Scroll(1000)
				if again, _ := s.Window(v, h); again.Top != end {
					t.Fatalf("%v: scrolled past the end to %d", size, again.Top)
				}
				v.Scroll(-1000)
				s.Window(v, h)
				v.Buf.Cur.Row = len(v.Buf.Lines) - 1
				if info, _ = s.Window(v, h); len(v.Buf.Lines) > 1 && info.Top != end {
					t.Fatalf("%v: cursor follow stopped at %d, want %d", size, info.Top, end)
				}
				v.Buf.Cur.Row = 0
				v.ScrollTo(0)
				s.Window(v, h)
			}
		})
	}
}

func TestWindowOfOneRowReachesEveryRow(t *testing.T) {
	s, v := newState(), shownOver("```\none\ntwo\nthree\n```\n", 20)
	v.Restore(markdown.PreviewFull)
	for _, h := range []int{1, 2, 3} {
		v.ScrollTo(0)
		info, _ := s.Window(v, h)
		for row := range info.Rows {
			info, _ = s.Window(v, h)
			if len(info.Lines) != 1 || info.Lines[0].No != row {
				t.Fatalf("height %d: document row %d missing: %+v", h, row, info.Lines)
			}
			v.Scroll(1)
		}
	}
}
