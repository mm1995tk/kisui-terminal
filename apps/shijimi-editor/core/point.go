package core

import (
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"time"

	"github.com/charmbracelet/x/ansi"

	"github.com/mm1995tk/shijimi-editor/core/cells"
	"github.com/mm1995tk/shijimi-editor/core/ctl"
	"github.com/mm1995tk/shijimi-editor/core/internal/buffer"
	"github.com/mm1995tk/shijimi-editor/core/msg"
	"github.com/mm1995tk/shijimi-editor/core/screen"
)

// point.go is the pointing of an agent (shj point, #697): lines of a file lit
// in yellow for a moment, with a bubble of text under them that stays until
// the next key of the editor or the next pointing. A tour (#698) shows each of
// its stops the same way, with its own heading and hint on the bubble and
// lines that stay lit: it fills a Pointer and calls pointAt.

// pointFade is how long the lines that shj point points at stay lit.
const pointFade = 3 * time.Second

// pointing is the place an agent points at, and the count that tells the timer
// of an older one's light.
type pointing struct {
	cur *Pointer // the lines an agent points at and its bubble; nil = none
	seq int      // bumped on every pointing; the timer of an older one's light is dropped
}

// Pointer is a place shown to the person: lines of a file, lit, and a bubble
// of text under them.
type Pointer struct {
	Path       string  // the file, an absolute path
	Start, End int     // the lines, 0-based, End included
	Text       string  // the words of the bubble; "" = none (no bubble then, unless Bare)
	Title      msg.Msg // the heading on the bubble's top border
	Hint       msg.Msg // the keys on the bubble's bottom border
	Lit        bool    // the lines are lit
	Bubble     bool    // the bubble is shown
	Bare       bool    // the bubble is shown also without text, with its heading and keys only (a stop of a tour)
}

// hasBubble reports whether p is shown with a bubble: it has text, or it is
// a stop of a tour, whose bubble shows where the tour is and its keys.
func (p Pointer) hasBubble() bool { return p.Text != "" || p.Bare }

// bubbleLines is the lines of text in the bubble of text, w cells wide: none
// for a bubble without text (a stop of a tour), pointLines otherwise.
func bubbleLines(text string, w int) [][]rune {
	if text == "" {
		return nil
	}
	return pointLines(text, w)
}

// PointFade ends the light of the pointing seq when it is still the one shown.
type PointFade struct{ seq int }

func (PointFade) isEvent() {}

// ParseLineRange reads "35" or "35-37" (1-based, as people write lines) as the
// 0-based lines start and end, end included.
func ParseLineRange(s string) (start, end int, ok bool) {
	a, b, isRange := strings.Cut(strings.TrimSpace(s), "-")
	first, err := strconv.Atoi(a)
	if err != nil || first < 1 {
		return 0, 0, false
	}
	last := first
	if isRange {
		if last, err = strconv.Atoi(b); err != nil || last < first {
			return 0, 0, false
		}
	}
	return first - 1, last - 1, true
}

// ctlPoint handles "point" of the control socket: shj point <path> <lines> [text].
func (a *Core) ctlPoint(r ctl.Request) (CtlResponse, []Effect) {
	p, m := pointerOf(r.Path, r.Line, r.Text)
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

// pointerOf is the Pointer of a place as the control socket gives it (shj
// point, a stop of shj tour): an absolute path, lines as "35" or "35-37" and
// the words of the bubble. The answer is the reason when they are not written
// as they should be; whether the place is there is pointTarget's.
func pointerOf(path, lines, text string) (Pointer, msg.Msg) {
	start, end, ok := ParseLineRange(lines)
	if !ok {
		return Pointer{
			Path:   "",
			Start:  0,
			End:    0,
			Text:   "",
			Title:  msg.Msg{Key: "", Args: nil},
			Hint:   msg.Msg{Key: "", Args: nil},
			Lit:    false,
			Bubble: false,
			Bare:   false,
		}, msg.T("ctl.point.badline", lines)
	}
	if !filepath.IsAbs(path) {
		return Pointer{
			Path:   "",
			Start:  0,
			End:    0,
			Text:   "",
			Title:  msg.Msg{Key: "", Args: nil},
			Hint:   msg.Msg{Key: "", Args: nil},
			Lit:    false,
			Bubble: false,
			Bare:   false,
		}, msg.T("ctl.cantopen").Add(path)
	}
	return Pointer{
		Path:   path,
		Start:  start,
		End:    end,
		Text:   strings.TrimSpace(text),
		Title:  msg.Msg{Key: "", Args: nil},
		Hint:   msg.Msg{Key: "", Args: nil},
		Lit:    false,
		Bubble: false,
		Bare:   false,
	}, msg.Msg{Key: "", Args: nil}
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
	a.placeAtPoint(t, p)
	a.point.seq++
	p.Lit, p.Bubble = true, p.hasBubble()
	a.point.cur = &p
	if fade <= 0 {
		return msg.Msg{Key: "", Args: nil}, nil
	}
	return msg.Msg{Key: "", Args: nil}, []Effect{StartTimer{After: fade, Fire: PointFade{seq: a.point.seq}}}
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
	a.staleMouseHover() // a hover the pointer asked for and not answered yet is for there too
	a.closeSignature()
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
		return a.shownTab(t).Buf.Lines, nil
	}
	if f := a.Gd.ByAbs[path]; a.headShown() && hasHeadView(f) {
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
		if t.Kind == TabText && sameFile(t.Path(), path) {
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
	bubble := 0
	if p.hasBubble() {
		bubble = len(bubbleLines(p.Text, pointTextW(a.TextCols()))) + 2
	}
	// top is the first row in view, in the rows of the view: the buffer's
	// lines, or the diff's rows (which count the deleted lines too).
	notes := a.marksOn(t) // the lines with a note row under them
	row := func(line int) int { return line + notesIn(notes, 0, line) }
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
		dv.sub = 0
		b.ScrollRow = dv.scrollFor(top)
	} else {
		b.ScrollRow = 0
		for b.ScrollRow < len(b.Lines)-1 && row(b.ScrollRow) < top {
			b.ScrollRow++
		}
	}
	b.ScrollRow = Clamp(b.ScrollRow, 0, a.maxScrollRow(t, a.EditRows()))
	a.Follow = false
}

// pointFaded ends the light of the pointing that m belongs to.
func (a *Core) pointFaded(m PointFade) {
	if a.point.cur == nil || m.seq != a.point.seq {
		return
	}
	a.point.cur.Lit = false
	if !a.point.cur.Bubble {
		a.point.cur = nil
	}
}

// closePointBubble closes the bubble of the pointing; its light stays for as
// long as it was to stay.
func (a *Core) closePointBubble() {
	if a.point.cur == nil {
		return
	}
	a.point.cur.Bubble = false
	if !a.point.cur.Lit {
		a.point.cur = nil
	}
}

// pointLit reports which lines of t are lit by the pointing.
func (a *Core) pointLit(t *Tab) (start, end int, ok bool) {
	p := a.point.cur
	if p == nil || !p.Lit || t == nil || t.Kind != TabText || t.Buf.Path != p.Path {
		return 0, 0, false
	}
	return p.Start, p.End, true
}

// PointBubble reports whether t shows the bubble of the pointing, and under
// which lines it hangs.
func (a *Core) PointBubble(t *Tab) (start, end int, ok bool) {
	p := a.point.cur
	if p == nil || !p.Bubble || t == nil || t.Kind != TabText || t.Buf.Path != p.Path {
		return 0, 0, false
	}
	last := max(0, len(t.Buf.Lines)-1)
	return min(p.Start, last), min(p.End, last), true
}

// pointTextW is the width of the text inside a bubble w cells wide: the
// border and a space on each side take 4.
func pointTextW(w int) int { return max(1, w-4) }

// pointLines wraps the bubble's text to w cells, with its control characters
// made visible (Visible), at the line breaks of the text and with cells.Wrap.
func pointLines(text string, w int) [][]rune {
	var out [][]rune
	for l := range strings.SplitSeq(text, "\n") {
		// The text comes from the agent, which may have it from a file or a pull
		// request: no control character reaches the terminal (each line, after
		// the split, so the line breaks stay breaks).
		rs := []rune(cells.Visible(strings.ReplaceAll(strings.TrimRight(l, "\r"), "\t", " ")))
		texts, widths := make([]string, len(rs)), make([]int, len(rs))
		for i, r := range rs {
			texts[i] = string(r)
			widths[i] = ansi.StringWidth(texts[i])
		}
		for _, r := range cells.Wrap(texts, widths, w, true) {
			out = append(out, rs[r.Start:r.End])
		}
	}
	return out
}

// PointOverlay is the bubble of the pointing as an Overlay w cells wide (its
// border included), with at most rows lines of text: a text longer than that
// ends in "…".
func (a *Core) PointOverlay(w, rows int) screen.Overlay {
	p := a.point.cur
	if p == nil {
		return screen.Overlay{
			Kind:      screen.OverlayPoint,
			Pane:      "",
			At:        nil,
			Title:     msg.Msg{Key: "", Args: nil},
			Lines:     nil,
			Items:     nil,
			Active:    0,
			Field:     nil,
			View:      nil,
			Hint:      msg.Msg{Key: "", Args: nil},
			CopyLabel: msg.Msg{Key: "", Args: nil},
			Images:    nil,
			Compose:   nil,
		}
	}
	tw := pointTextW(w)
	lines := bubbleLines(p.Text, tw)
	rows = max(1, rows)
	cut := len(lines) > rows
	if cut {
		lines = lines[:rows]
	}
	pos := screen.Pos{Line: p.End + 1, Col: 0}
	viewport := screen.Viewport{
		Rows:  len(lines),
		Cols:  tw,
		Total: len(lines),
		Top:   0,
		Left:  0,
	}
	var out []screen.Line
	for i, l := range lines {
		s := string(l)
		if cut && i == len(lines)-1 {
			s = ansi.Truncate(s+" …", tw, "…")
		}
		out = append(out, screen.Line{
			No: i,
			Spans: []screen.Span{{
				Text:      s,
				Style:     "",
				Bg:        "",
				Bold:      false,
				Italic:    false,
				Underline: false,
				Strike:    false,
				Link:      "",
			}},
			Marks:  nil,
			Diag:   nil,
			Guides: nil,
			Blank:  false,
			Words:  nil,
			Indent: 0,
			Band:   "",
			Dim:    false,
			Rule:   false,
			Point:  false,
			Note:   "",
			Head:   nil,
		})
	}
	return screen.Overlay{
		Kind:      screen.OverlayPoint,
		Pane:      p.Path,
		At:        &pos,
		Title:     p.Title,
		Lines:     out,
		Items:     nil,
		Active:    0,
		Field:     nil,
		View:      &viewport,
		Hint:      p.Hint,
		CopyLabel: msg.Msg{Key: "", Args: nil},
		Images:    nil,
		Compose:   nil,
	}
}
