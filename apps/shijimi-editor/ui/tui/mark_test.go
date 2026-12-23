package tui

import (
	"fmt"
	"strings"
	"testing"

	"github.com/charmbracelet/x/ansi"

	"github.com/mm1995tk/shijimi-editor/core"
	"github.com/mm1995tk/shijimi-editor/core/ctl"
	"github.com/mm1995tk/shijimi-editor/core/msg"
	"github.com/mm1995tk/shijimi-editor/core/screen"
	"github.com/mm1995tk/shijimi-editor/ui/tui/internal/draw"
)

// mark sends "shj mark add" to a as the control socket does and fails the
// test when it is refused.
func mark(t *testing.T, a *App, path, line, text string) {
	t.Helper()
	ch := make(chan core.CtlResponse, 1)
	a.Update(core.CtlRequest{Req: ctl.Request{
		Cmd:   "mark",
		Op:    "add",
		Path:  path,
		Line:  line,
		Text:  text,
		Stops: nil,
	}, Reply: ch})
	if r := <-ch; !r.OK {
		t.Fatalf("mark %s %s: %+v", path, line, r)
	}
}

func TestMarkDrawsTheDiamondAndTheNoteRow(t *testing.T) {
	var src strings.Builder
	for i := 1; i <= 40; i++ {
		fmt.Fprintf(&src, "line %d\n", i)
	}
	a := newTestApp(t, src.String())
	mark(t, a, a.core.CurText().Buf.Path, "3", "List が遅いときの挙動を確認したい")
	rows := frameRows(a)
	at := -1
	for i, r := range rows {
		if strings.Contains(r, "line 3") && strings.Contains(r, "◆") { // the note row has ◆ but no "line"
			at = i
		}
	}
	if at < 0 || at+2 >= len(rows) {
		t.Fatalf("no ◆ on line 3:\n%s", strings.Join(rows, "\n"))
	}
	if !strings.Contains(rows[at+1], "◆ List が遅いときの挙動を確認したい") || strings.Contains(rows[at+1], "line") {
		t.Errorf("note row = %q", rows[at+1])
	}
	// the ◆ of the note row stands where the text of the lines begins
	col := func(row, s string) int { return ansi.StringWidth(row[:strings.Index(row, s)]) }
	if col(rows[at+1], "◆ List") != col(rows[at], "line 3") {
		t.Errorf("note row is not under the text:\n%s\n%s", rows[at], rows[at+1])
	}
	if !strings.Contains(rows[at+2], "line 4") {
		t.Errorf("row under the note = %q", rows[at+2])
	}

	// the cursor on the line shows the keys of the marks at the foot
	a.core.CurText().Buf.SetCursor(2, 0, false)
	if s := strings.Join(frameRows(a), "\n"); !strings.Contains(s, "]m:next mark") {
		t.Errorf("no hint:\n%s", s)
	}
	// Space k d removes it
	keys(a, "space", "k", "d")
	if s := strings.Join(frameRows(a), "\n"); strings.Contains(s, "◆") {
		t.Errorf("the mark is still drawn:\n%s", s)
	}
}

// A pointing at a line with a mark hangs its bubble under the note row, not
// over it.
func TestPointBubbleUnderTheNoteRow(t *testing.T) {
	var src strings.Builder
	for i := 1; i <= 40; i++ {
		fmt.Fprintf(&src, "line %d\n", i)
	}
	a := newTestApp(t, src.String())
	path := a.core.CurText().Buf.Path
	mark(t, a, path, "10", "the note")
	point(t, a, path, "10", "the bubble")
	rows := frameRows(a)
	for i, r := range rows {
		if strings.Contains(r, "line 10") {
			if i+2 >= len(rows) || !strings.Contains(rows[i+1], "◆ the note") || !strings.Contains(rows[i+2], "╭─ AI ─") {
				t.Errorf("rows:\n%s", strings.Join(rows[i:min(i+4, len(rows))], "\n"))
			}
			return
		}
	}
	t.Fatalf("line 10 not in view:\n%s", strings.Join(rows, "\n"))
}

// The ● of a thread of a pull request comes before the ◆ of a mark in the
// cell left of the line number: clicking that cell opens the thread.
func TestThreadMarkBeforeTheDiamond(t *testing.T) {
	p := screen.Pane{
		Kind: screen.KindText,
		Viewport: screen.Viewport{
			Total: 10,
			Top:   0,
			Rows:  0,
			Cols:  0,
			Left:  0,
		},
		CurLine: -1,
		ID:      "",
		Title: screen.Title{
			Text:     "",
			Dirty:    false,
			ReadOnly: false,
			Peer:     "",
			Copy:     false,
			Copied:   false,
			Added:    0,
			Deleted:  0,
			Note:     msg.Msg{Key: "", Args: nil},
			NoteWarn: false,
		},
		Lines:      nil,
		Cursors:    nil,
		Selections: nil,
		Image:      nil,
		Caption:    msg.Msg{Key: "", Args: nil},
		Diff:       nil,
		Preview:    nil,
		Dim:        false,
	}
	ln := screen.Line{
		No: 2,
		Spans: []screen.Span{{
			Text:      "x",
			Style:     "",
			Bg:        "",
			Bold:      false,
			Italic:    false,
			Underline: false,
			Strike:    false,
			Link:      "",
		}},
		Marks:  []screen.Mark{{Kind: screen.MarkNote, Style: screen.StyleMark}},
		Diag:   nil,
		Guides: nil,
		Bright: nil,
		Blank:  false,
		Words:  nil,
		Indent: 0,
		Band:   "",
		Dim:    false,
		Rule:   false,
		Point:  false,
		Note:   "",
		Head:   nil,
	}
	o := core.EditorOpts{
		IndentGuides: false,
		Focused:      false,
		Query:        "",
		CursorColor:  "",
		Relative:     false,
		GutterMark:   nil,
	}
	if s := ansi.Strip(draw.NewLineDrawer(p, 20, o).Draw(ln)); !strings.HasPrefix(s, "◆") {
		t.Errorf("without a thread: %q", s)
	}
	o = core.EditorOpts{
		IndentGuides: false,
		Focused:      false,
		Query:        "",
		CursorColor:  "",
		Relative:     false,
		GutterMark:   func(int) string { return "#ff0000" },
	}
	if s := ansi.Strip(draw.NewLineDrawer(p, 20, o).Draw(ln)); !strings.HasPrefix(s, "●") {
		t.Errorf("with a thread: %q", s)
	}
}
