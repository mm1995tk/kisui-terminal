package core

import (
	"os"
	"path/filepath"
	"time"

	"github.com/mm1995tk/shijimi-editor/core/ctl"
	"github.com/mm1995tk/shijimi-editor/core/internal/agent"
	"github.com/mm1995tk/shijimi-editor/core/internal/buffer"
	"github.com/mm1995tk/shijimi-editor/core/msg"
)

// point.go is the pointing of an agent (shj point, #697): lines of a file lit
// in yellow for a moment, with a bubble of text under them that stays until
// the next key of the editor or the next pointing. A tour (#698) shows each of
// its stops the same way, with its own heading and hint on the bubble and
// lines that stay lit: it fills a Pointer and calls pointAt. The pointing and
// its bubble are agent's (core/internal/agent); here is what opens the file
// and moves the cursor.

// pointFade is how long the lines that shj point points at stay lit.
const pointFade = 3 * time.Second

// Pointing is the place an agent points at (agent.Pointing), with what
// needs the tabs.
type Pointing struct{ agent.Pointing }

// Pointer is a place shown to the person: lines of a file, lit, and a bubble
// of text under them.
type Pointer = agent.Pointer

// PointFade ends the light of the pointing seq when it is still the one shown.
type PointFade struct{ seq int }

func (PointFade) isEvent() {}

// ctlPoint handles "point" of the control socket: shj point <path> <lines> [text].
func (a *Core) ctlPoint(r ctl.Request) (CtlResponse, []Effect) {
	p, m := agent.PointerOf(r.Path, r.Line, r.Text)
	if !m.IsZero() {
		return CtlResponse{Error: m, OK: false, Message: msg.Msg{Key: "", Args: nil}}, nil
	}
	p.Title, p.Hint = msg.T("point.title"), msg.T("point.hint")
	m, effs := a.pointAt(p, pointFade)
	if !m.IsZero() {
		return CtlResponse{Error: m, OK: false, Message: msg.Msg{Key: "", Args: nil}}, nil
	}
	return CtlResponse{OK: true, Error: msg.Msg{Key: "", Args: nil}, Message: msg.Msg{Key: "", Args: nil}}, effs
}

// pointAt shows p: it opens its file (the diff of it when it is one of the
// changes of the diff mode, pointing at the changed side), puts the cursor on
// its first line, scrolls so that the lines and the bubble are in view, and
// lights the lines; the light ends after fade (0 = it stays). The keys stay
// where they are, so a person talking to the agent in the terminal goes on
// doing so. The answer is the reason when p cannot be shown; a file or a
// line that is not there is found before anything changes (pointTarget).
func (a *Core) pointAt(p Pointer, fade time.Duration) (msg.Msg, []Effect) {
	p, m := a.pointTarget(p)
	if !m.IsZero() {
		return m, nil
	}
	t, m := a.openPointed(p)
	if !m.IsZero() {
		return m, nil
	}
	p.Path = t.Path() // a file open through a symbolic link keeps the name it was opened by
	seq := a.Point.Show(p)
	a.placeAtPoint(t, p) // once it is shown: the scroll counts the room of its bubble
	if fade <= 0 {
		return msg.Msg{Key: "", Args: nil}, nil
	}
	return msg.Msg{Key: "", Args: nil}, []Effect{StartTimer{After: fade, Fire: PointFade{seq: seq}}}
}

// pointTarget checks, changing nothing, that p can be shown: the file is
// there, is text (not an image, a video or a PDF), not too large, and has the
// lines. The answer is p with the path it
// is opened by (the name of a tab open through a symbolic link), or the
// reason it cannot be shown.
func (a *Core) pointTarget(p Pointer) (Pointer, msg.Msg) {
	p.Path = filepath.Clean(p.Path)
	rel := a.Rel(p.Path)
	st, err := os.Stat(p.Path)
	if err != nil || st.IsDir() {
		return p, msg.T("ctl.point.nofile", rel)
	}
	if isImage(p.Path) || MediaKind(p.Path) != "" {
		return p, msg.T("ctl.cantopen").Add(rel) // OpenFile would show it as a picture, not lines
	}
	open := a.openTab(p.Path)
	if st.Size() > maxOpenSize && open == nil {
		return p, msg.T("app.toolarge", rel) // as OpenFile, before reading it to count the lines
	}
	n, err := a.lineCount(p.Path)
	if err != nil {
		return p, msg.Cat(msg.T("ctl.cantopen"), rel, ": ", msg.Of(err))
	}
	if p.End >= n {
		return p, msg.T("ctl.point.outside", p.End+1, rel, n)
	}
	if open != nil {
		p.Path = open.Path() // the tab open through a symbolic link, not a second one
	}
	return p, msg.Msg{Key: "", Args: nil}
}

// openPointed shows the file of p, which pointTarget checked: in the diff of
// diff mode at its changed side when it is one of the changes, with its
// source in view when it is a Markdown file shown as a full preview. The
// answer is the tab that shows it (the HEAD view of diff mode when there is
// one), or the reason it cannot be shown (the file went away or cannot be
// read since pointTarget checked it).
func (a *Core) openPointed(p Pointer) (*Tab, msg.Msg) {
	rel := a.Rel(p.Path)
	a.pushJump()
	if f := a.Gd.ByAbs[p.Path]; a.Gd.On && f != nil {
		a.Gd.Left = false // the changed side, where the lines are
	}
	if !a.OpenFile(p.Path) {
		return nil, msg.T("ctl.cantopen").Add(rel)
	}
	a.syncHeads() // a tab just opened gets its HEAD view now, which is what is shown
	t := a.CurText()
	if t == nil || !sameFile(t.Path(), p.Path) {
		return nil, msg.T("ctl.cantopen").Add(rel)
	}
	if t.Md.Mode == PreviewFull {
		t.Md.Mode, t.Md.scanned = PreviewSplit, false // the lines are not shown in the full preview
	}
	return t, msg.Msg{Key: "", Args: nil}
}

// placeAtPoint closes what hangs from the cursor, puts the cursor on the
// first line of p in t and scrolls t so that the lines and the bubble are in
// view.
func (a *Core) placeAtPoint(t *Tab, p Pointer) {
	// The popups that hang from the cursor, and a completion that would replace
	// up to it, belong to where it was.
	a.Comp, a.Hover.Text, a.Hover.At = nil, "", nil
	a.Hover.staleMouse() // a hover the pointer asked for and not answered yet is for there too
	a.Sig.close()
	a.endSnippet()
	// t is the HEAD view of diff mode (diffhead.go) when it shows one; the tab
	// itself goes to the same place, for when the view is dropped.
	for _, tab := range []*Tab{a.curTab(), t} {
		b := tab.Buf
		last := max(0, len(b.Lines)-1)
		start, end := min(p.Start, last), min(p.End, last)
		b.ClearExtra()
		b.SetCursor(start, 0, false) // also ends the column kept for j/k and the undo step being typed
		b.ScrollCol = 0
		a.scrollToPoint(tab, start, end, p)
	}
}

// lineCount is the number of lines of the file at path as the editor would
// show it (shownLines).
func (a *Core) lineCount(path string) (int, error) {
	lines, err := a.shownLines(path)
	return len(lines), err
}

// shownLines is the lines of the file at path as the editor would show it:
// its open tab's (with the edits not saved yet), HEAD's when diff mode shows
// HEAD on the right and the file is one of the changes (the tab opened for it
// will show that), or the disk's.
func (a *Core) shownLines(path string) ([][]rune, error) {
	if t := a.openTab(path); t != nil {
		return a.Gd.shownTab(t).Buf.Lines, nil
	}
	if f := a.Gd.ByAbs[path]; a.Gd.HeadShown() && hasHeadView(f) {
		return buffer.NewReadOnly(path, a.headText(f)).Lines, nil
	}
	b, err := buffer.Open(path)
	if err != nil {
		return nil, err
	}
	return b.Lines, nil
}

// openTab is the text tab of the file at path, or nil when it is not open.
func (a *Core) openTab(path string) *Tab {
	for _, t := range a.Tabs {
		if t.Kind() == TabText && sameFile(t.Path(), path) {
			return t
		}
	}
	return nil
}

// sameFile reports whether the paths a and b name one file, also when one of
// them goes through a symbolic link.
func sameFile(a, b string) bool {
	if a == b {
		return true
	}
	sa, err := os.Stat(a)
	if err != nil {
		return false
	}
	sb, err := os.Stat(b)
	return err == nil && os.SameFile(sa, sb)
}

// scrollToPoint scrolls t so that lines start to end and the bubble of p
// under them (if it has one) are in view, with a few lines above them when there is room.
// The cursor is on start, so the scroll that follows the cursor leaves it.
func (a *Core) scrollToPoint(t *Tab, start, end int, p Pointer) {
	h := a.EditRows()
	if h <= 0 {
		a.Follow = true // no size yet: follow the cursor once there is one
		return
	}
	notes := a.marksOn(t) // the lines with a note row under them
	bubble := 0
	if p.HasBubble() {
		bubble = p.Room(a.TextCols(), h, start, end, notes).Rows
	}
	// top is the first row in view, in the rows of the view: the buffer's
	// lines, or the diff's rows (which count the deleted lines too).
	under := a.under(t)
	row := func(line int) int { return line + under.In(0, line) }
	dv := a.DiffFor(t)
	if dv != nil && len(dv.NewIdx) > 0 {
		h = diffRows(h)
		row = func(line int) int { return dv.NewIdx[min(line, len(dv.NewIdx)-1)] }
	}
	s, e := row(start), row(end)
	if _, ok := notes[end]; ok {
		e++ // the bubble hangs under the note row of the last line
	}
	top := max(0, s-3)
	if need := e + bubble + 1 - h; need > top {
		top = need
	}
	top = min(top, s) // the first line stays in view
	b := t.Buf
	if dv != nil && len(dv.NewIdx) > 0 {
		dv.Sub = 0
		b.ScrollRow = dv.ScrollFor(top)
	} else {
		b.ScrollRow = 0
		for b.ScrollRow < len(b.Lines)-1 && row(b.ScrollRow) < top {
			b.ScrollRow++
		}
	}
	b.ScrollRow = Clamp(b.ScrollRow, 0, a.maxScrollRow(t, a.EditRows()))
	a.Follow = false
}

// lit reports which lines of t are lit by the pointing.
func (pg *Pointing) lit(t *Tab) (start, end int, ok bool) {
	if t == nil || t.Kind() != TabText {
		return 0, 0, false
	}
	return pg.LitIn(t.Buf.Path)
}

// Bubble reports whether t shows the bubble of the pointing, and under
// which lines it hangs.
func (pg *Pointing) Bubble(t *Tab) (start, end int, ok bool) {
	if t == nil || t.Kind() != TabText {
		return 0, 0, false
	}
	return pg.BubbleIn(t.Buf.Path, len(t.Buf.Lines))
}

// bubbleRoom is the room the view of t leaves for the bubble of the pointing,
// so that it hides no line: none unless t is the tab that shows the bubble
// (the focused one).
func (a *Core) bubbleRoom(t *Tab) agent.Bubble {
	none := agent.Bubble{After: 0, Rows: 0}
	start, end, ok := a.Point.Bubble(t)
	if !ok || t != a.CurText() || t.leftOf != nil || a.FullPreview(t) {
		return none
	}
	return a.Point.Cur().Room(a.TextCols(), a.EditRows(), start, end, a.marksOn(t))
}

// BubbleRows is how many rows the bubble of the pointing takes in t, its
// borders included; 0 when t shows none.
func (a *Core) BubbleRows(t *Tab) int { return a.bubbleRoom(t).Rows }
