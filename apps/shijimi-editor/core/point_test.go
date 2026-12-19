package core

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/mm1995tk/shijimi-editor/core/ctl"
	"github.com/mm1995tk/shijimi-editor/core/input"
	"github.com/mm1995tk/shijimi-editor/core/internal/buffer"
	"github.com/mm1995tk/shijimi-editor/core/internal/lsp"
	"github.com/mm1995tk/shijimi-editor/core/screen"
)

func TestParseLineRange(t *testing.T) {
	for in, want := range map[string][3]int{
		"35": {34, 34, 1}, "35-37": {34, 36, 1}, " 1-1 ": {0, 0, 1},
		"0": {0, 0, 0}, "3-2": {0, 0, 0}, "a": {0, 0, 0}, "3-": {0, 0, 0}, "": {0, 0, 0},
	} {
		s, e, ok := ParseLineRange(in)
		if ok != (want[2] == 1) || ok && (s != want[0] || e != want[1]) {
			t.Errorf("%q = %d %d %v, want %v", in, s, e, ok, want)
		}
	}
}

// pointCall sends "point" and returns the reply with the Effects of the request.
func pointCall(a *Core, path, lines, text string) (ctl.Response, []Effect) {
	ch := make(chan CtlResponse, 1)
	effs := a.Update(CtlRequest{Req: ctl.Request{Cmd: "point", Path: path, Line: lines, Text: text}, Reply: ch})
	for _, e := range effs {
		if rc, ok := e.(ReplyCtl); ok {
			rc.To <- rc.Resp
		}
	}
	return (<-ch).Wire(tt), effs
}

func fadeTimer(effs []Effect) (PointFade, bool) {
	for _, e := range effs {
		if st, ok := e.(StartTimer); ok {
			if f, ok := st.Fire.(PointFade); ok {
				return f, st.After == pointFade
			}
		}
	}
	return PointFade{}, false
}

func numbered(n int) string {
	var sb strings.Builder
	for i := 1; i <= n; i++ {
		fmt.Fprintf(&sb, "line %d\n", i)
	}
	return sb.String()
}

func TestPointOpensTheFileAndLightsTheLines(t *testing.T) {
	dir := t.TempDir()
	f := filepath.Join(dir, "a.txt")
	os.WriteFile(f, []byte(numbered(100)), 0o644)
	g := filepath.Join(dir, "b.txt")
	os.WriteFile(g, []byte("b\n"), 0o644)
	a, _ := newTestCore(t, dir, g, 100, 30)
	resized(a, 100, 30)
	a.Focus = FocusTerminal
	if a.EditRows() < 10 {
		t.Fatalf("edit rows = %d", a.EditRows())
	}

	r, effs := pointCall(a, f, "50-52", "the words")
	if !r.OK {
		t.Fatalf("point: %+v", r)
	}
	tb := a.CurText()
	if tb == nil || tb.Buf.Path != f || tb.Buf.Cur.Row != 49 || tb.Buf.Cur.Col != 0 {
		t.Fatalf("cur = %v", tb)
	}
	if a.Focus != FocusTerminal {
		t.Errorf("the keys moved to %v", a.Focus)
	}
	if s := tb.Buf.ScrollRow; s > 49 || 51+4 >= s+a.EditRows() {
		t.Errorf("scroll %d does not show lines 50-52 and the bubble in %d rows", s, a.EditRows())
	}
	p := BuildTextPane(tb, 80, a.EditRows(), a.EditorOpts(tb, true).PaneOpts)
	var lit []int
	for _, l := range p.Lines {
		if l.Point {
			lit = append(lit, l.No)
		}
	}
	if fmt.Sprint(lit) != "[49 50 51]" {
		t.Errorf("lit lines = %v", lit)
	}
	if s, e, ok := a.PointBubble(tb); !ok || s != 49 || e != 51 {
		t.Errorf("bubble = %d %d %v", s, e, ok)
	}
	ov := a.PointOverlay(40, 5)
	if ov.Kind != screen.OverlayPoint || ov.Title.Key != "point.title" || ov.Hint.Key != "point.hint" || len(ov.Lines) != 1 || ov.Lines[0].Spans[0].Text != "the words" {
		t.Errorf("overlay = %+v", ov)
	}

	// The light fades after pointFade; the bubble stays.
	fade, ok := fadeTimer(effs)
	if !ok {
		t.Fatalf("no fade timer in %v", effs)
	}
	a.Update(fade)
	if _, _, ok := a.pointLit(tb); ok {
		t.Error("still lit after the fade")
	}
	if _, _, ok := a.PointBubble(tb); !ok {
		t.Error("the bubble went with the light")
	}

	// A key for the terminal leaves the bubble; Esc in the editor only closes it.
	a.HandleKey(input.Key{Code: 'x', Text: "x"})
	if a.point.cur == nil {
		t.Fatal("a key for the terminal closed the bubble")
	}
	a.Focus = FocusEditor
	a.Helix.Mode = ModeInsert
	a.HandleKey(input.Key{Code: input.KeyEscape})
	if a.point.cur != nil || a.Helix.Mode != ModeInsert {
		t.Errorf("Esc: point=%v mode=%v", a.point.cur, a.Helix.Mode)
	}
}

func TestPointKeyClosesTheBubbleAndGoesOn(t *testing.T) {
	dir := t.TempDir()
	f := filepath.Join(dir, "a.txt")
	os.WriteFile(f, []byte(numbered(10)), 0o644)
	a, _ := newTestCore(t, dir, f, 100, 30)
	resized(a, 100, 30)
	a.Focus = FocusEditor
	if r, _ := pointCall(a, f, "3", "x"); !r.OK {
		t.Fatalf("point: %+v", r)
	}
	a.HandleKey(input.Key{Code: 'j', Text: "j"})
	if a.point.cur == nil || a.point.cur.Bubble || a.CurText().Buf.Cur.Row != 3 {
		t.Errorf("j: point=%+v row=%d", a.point.cur, a.CurText().Buf.Cur.Row)
	}
	// Without text there is no bubble, and the light alone goes with the fade.
	_, effs := pointCall(a, f, "5", "")
	if _, _, ok := a.PointBubble(a.CurText()); ok {
		t.Error("a bubble without text")
	}
	fade, _ := fadeTimer(effs)
	// The fade of an older pointing does not end a newer one.
	pointCall(a, f, "6", "")
	a.Update(fade)
	if _, _, ok := a.pointLit(a.CurText()); !ok {
		t.Error("an old fade put out the new light")
	}
}

func TestPointRefusesWhatIsNotThere(t *testing.T) {
	dir := t.TempDir()
	f := filepath.Join(dir, "a.txt")
	os.WriteFile(f, []byte("1\n2\n3"), 0o644)
	a, _ := newTestCore(t, dir, "", 100, 30)
	for _, c := range []struct{ path, lines, want string }{
		{filepath.Join(dir, "nosuch.txt"), "1", "ctl.point.nofile(nosuch.txt)"},
		{dir, "1", "ctl.point.nofile(.)"},
		{f, "4", "ctl.point.outside(4, a.txt, 3)"},
		{f, "2-9", "ctl.point.outside(9, a.txt, 3)"},
		{f, "x", "ctl.point.badline(x)"},
		{"a.txt", "1", "ctl.cantopen()a.txt"},
	} {
		r, _ := pointCall(a, c.path, c.lines, "t")
		if r.OK || r.Error != c.want {
			t.Errorf("%s %s: %+v, want %q", c.path, c.lines, r, c.want)
		}
	}
	if len(a.Tabs) != 0 || a.point.cur != nil {
		t.Errorf("a refused pointing changed things: tabs=%d point=%v", len(a.Tabs), a.point.cur)
	}
}

func TestPointAtTheChangedSideOfADiff(t *testing.T) {
	a, file := gitDiffApp(t)
	other := filepath.Join(a.Root, "new.txt")
	a.OpenFile(other)
	a.Gd.Left = true
	// a.txt is "a c d x e" against "a b c d e": line 4 (x) is added.
	if r, _ := pointCall(a, file, "4", "added"); !r.OK {
		t.Fatalf("point: %+v", r)
	}
	tb := a.CurText()
	if tb.Buf.Path != file || a.Gd.Left || a.DiffFor(tb) == nil {
		t.Fatalf("not the diff of a.txt: path=%s left=%v", tb.Buf.Path, a.Gd.Left)
	}
	o := a.EditorOpts(tb, true)
	g := DiffGeom{Top: 1, H: 20, RightW: 40}
	panes := a.BuildDiffPanes(tb, a.DiffFor(tb), g, o.PaneOpts)
	var lit []string
	for _, p := range panes {
		for _, l := range p.Lines {
			if l.Point {
				lit = append(lit, fmt.Sprintf("%s:%d", p.Diff.Side, l.No))
			}
		}
	}
	if strings.Join(lit, ",") != "new:3" {
		t.Errorf("lit = %v", lit)
	}
}

func TestPointLinesWrap(t *testing.T) {
	join := func(ls [][]rune) string {
		var out []string
		for _, l := range ls {
			out = append(out, string(l))
		}
		return strings.Join(out, "|")
	}
	for _, c := range []struct {
		text string
		w    int
		want string
	}{
		{"one two three", 9, "one two|three"},
		{"one two\nthree", 20, "one two|three"},
		{"aaaa bbbb", 4, "aaaa|bbbb"},
		// Japanese breaks where the line is full, not at an early space.
		{"を付けて Store に渡します。一覧の取得", 24, "を付けて Store に渡しま|す。一覧の取得"},
		// A line does not start with "、".
		{"あいうえ、お", 8, "あいう|え、お"},
	} {
		if got := join(pointLines(c.text, c.w)); got != c.want {
			t.Errorf("%q in %d = %q, want %q", c.text, c.w, got, c.want)
		}
	}
	a := &Core{point: pointing{cur: &Pointer{Text: "a b c d e f g h", End: 2}, seq: 0}}
	ov := a.PointOverlay(7, 2) // 3 cells of text, 2 rows
	if len(ov.Lines) != 2 || ov.Lines[1].Spans[0].Text != "c …" || ov.At.Line != 3 {
		t.Errorf("cut overlay = %+v", ov.Lines)
	}
}

func TestPointShowsTheLinesOfAFullPreview(t *testing.T) {
	dir := t.TempDir()
	f := filepath.Join(dir, "a.md")
	os.WriteFile(f, []byte("# a\n\nb\n"), 0o644)
	a, _ := newTestCore(t, dir, f, 100, 30)
	resized(a, 100, 30)
	a.CurText().Md.Mode = PreviewFull
	if r, _ := pointCall(a, f, "3", "x"); !r.OK {
		t.Fatalf("point: %+v", r)
	}
	if a.CurText().Md.Mode != PreviewSplit {
		t.Errorf("preview = %v, want the source beside it", a.CurText().Md.Mode)
	}
}

func TestPointDropsTheCompletionOfTheOldCursor(t *testing.T) {
	dir := t.TempDir()
	f := filepath.Join(dir, "a.txt")
	os.WriteFile(f, []byte(numbered(20)), 0o644)
	a, _ := newTestCore(t, dir, f, 100, 30)
	resized(a, 100, 30)
	tb := a.CurText()
	a.Helix.Mode = ModeInsert
	a.Comp = &CompletionPopup{Tab: tb}
	if r, _ := pointCall(a, f, "15", "x"); !r.OK {
		t.Fatalf("point: %+v", r)
	}
	if a.Comp != nil {
		t.Error("the completion of the old cursor is still open")
	}
}

func TestPointRefusesALargeFileBeforeReadingIt(t *testing.T) {
	dir := t.TempDir()
	f := filepath.Join(dir, "big.log")
	if err := os.WriteFile(f, make([]byte, 0), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.Truncate(f, 11<<20); err != nil {
		t.Fatal(err)
	}
	a, _ := newTestCore(t, dir, "", 100, 30)
	if r, _ := pointCall(a, f, "1", "x"); r.OK || r.Error != "app.toolarge(big.log)" {
		t.Errorf("large file: %+v", r)
	}
}

func TestPointCountsTheLinesOfTheHeadSide(t *testing.T) {
	a, file := sidesApp(t)
	keys(a, "space", "g", "x") // the right side is HEAD
	loadSides(a)
	if !a.headShown() {
		t.Fatal("HEAD is not shown on the right")
	}
	a.CloseTab(true)
	// The working tree is shorter than HEAD (20 lines): the lines of HEAD count.
	os.WriteFile(file, []byte("a\nb\n"), 0o644)
	if r, _ := pointCall(a, file, "15", "x"); !r.OK {
		t.Fatalf("point at a line of HEAD: %+v", r)
	}
	if a.Cur().Buf.Cur.Row != 14 || !a.Cur().Buf.ReadOnly {
		t.Errorf("cursor row = %d, HEAD view = %v", a.Cur().Buf.Cur.Row, a.Cur().Buf.ReadOnly)
	}
	// HEAD ends with a newline: 20 lines and the empty 21st.
	if r, _ := pointCall(a, file, "22", "x"); r.OK {
		t.Error("a line past HEAD's end was taken")
	}
	if a.Cur().Buf.Cur.Row != 14 {
		t.Errorf("cursor row = %d", a.Cur().Buf.Cur.Row)
	}
}

func TestPointDropsACompletionReplyForTheOldCursor(t *testing.T) {
	dir := t.TempDir()
	f := filepath.Join(dir, "a.txt")
	os.WriteFile(f, []byte(numbered(20)), 0o644)
	a, _ := newTestCore(t, dir, f, 100, 30)
	resized(a, 100, 30)
	tb := a.CurText()
	tb.Buf.SetCursor(1, 4, false)
	a.Helix.Mode = ModeInsert
	old := buffer.Pos{Row: 1, Col: 0} // a request sent before the pointing
	if r, _ := pointCall(a, f, "15", "x"); !r.OK {
		t.Fatalf("point: %+v", r)
	}
	a.Update(CompletionMsg{Tab: tb, Start: old, Items: []lsp.CompletionItem{{Label: "line"}}})
	if a.Comp != nil {
		t.Error("a reply for the old cursor opened the completion")
	}
}

func TestPointPutsTheCursorAsSetCursorDoes(t *testing.T) {
	dir := t.TempDir()
	f := filepath.Join(dir, "a.txt")
	os.WriteFile(f, []byte(numbered(20)), 0o644)
	a, _ := newTestCore(t, dir, f, 100, 30)
	resized(a, 100, 30)
	a.Focus = FocusEditor
	b := a.CurText().Buf
	b.SetCursor(0, 5, false) // j/k keep column 5
	if r, _ := pointCall(a, f, "10", ""); !r.OK {
		t.Fatalf("point: %+v", r)
	}
	a.HandleKey(input.Key{Code: 'j', Text: "j"})
	if b.Cur.Row != 10 || b.Cur.Col != 0 {
		t.Errorf("after j: %+v, want row 10 col 0", b.Cur)
	}
}

func TestPointThroughASymbolicLink(t *testing.T) {
	dir := t.TempDir()
	real := filepath.Join(dir, "real.txt")
	os.WriteFile(real, []byte(numbered(20)), 0o644)
	link := filepath.Join(dir, "link.txt")
	if err := os.Symlink(real, link); err != nil {
		t.Skip("no symbolic links here")
	}
	a, _ := newTestCore(t, dir, link, 100, 30)
	resized(a, 100, 30)
	if r, _ := pointCall(a, real, "5", "x"); !r.OK {
		t.Fatalf("point at the real path of a file open through a link: %+v", r)
	}
	tb := a.CurText()
	if len(a.Tabs) != 1 || tb.Buf.Cur.Row != 4 {
		t.Errorf("tabs=%d row=%d", len(a.Tabs), tb.Buf.Cur.Row)
	}
	if _, _, ok := a.PointBubble(tb); !ok {
		t.Error("no bubble on the tab of the link")
	}
}

func TestPointLinesShowControlCharacters(t *testing.T) {
	text := "hello \x1bP$qm\x1b\\ world\nnext\x07"
	for _, l := range pointLines(text, 80) {
		if strings.ContainsFunc(string(l), func(r rune) bool { return r < 0x20 || r == 0x7f || (r >= 0x80 && r <= 0x9f) }) {
			t.Errorf("a control character is left in %q", string(l))
		}
	}
	if got := pointLines(text, 80); len(got) != 2 || string(got[0]) != "hello ␛P$qm␛\\ world" {
		t.Errorf("lines = %q", got)
	}
}

func TestPointDropsAPendingMouseHover(t *testing.T) {
	dir := t.TempDir()
	f := filepath.Join(dir, "a.txt")
	os.WriteFile(f, []byte(numbered(20)), 0o644)
	a, _ := newTestCore(t, dir, f, 100, 30)
	resized(a, 100, 30)
	a.Focus = FocusEditor
	pending := &MouseHover{Tab: a.Cur(), Seq: a.Hover.Seq} // asked before the pointing
	if r, _ := pointCall(a, f, "15", "x"); !r.OK {
		t.Fatalf("point: %+v", r)
	}
	a.Update(HoverMsg{Text: "old docs", Mouse: pending})
	if a.Hovering() {
		t.Error("the hover asked for before the pointing came over it")
	}
}
