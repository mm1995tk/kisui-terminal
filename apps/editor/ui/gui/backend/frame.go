package backend

import (
	"fmt"
	"path/filepath"
	"strings"

	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/core"
	"github.com/mm1995tk/kisui-terminal/apps/editor/ui/gui/schema"
)

// maxHold is the most rows of a text that the window may ask to hold.
const maxHold = 5000

// text is what the session knows of a text that the window shows in the panes,
// by its key.
type text struct {
	tab     *core.Tab
	id      string
	side    int  // of the pane it is in
	base    bool // the base side of a diff
	preview bool
	cols    int // the cells of its lines
	rows    int // the rows in view

	want core.RowRange // the rows the window asked to hold, and those added since (hold); none = around those in view
	at   spot          // where the core had it when the window last knew where it is
	held held          // the lines the window has
	made made          // the lines as they were last made
	// scroll is the last scroll message of the text (schema.ScrollMsg.N).
	scroll int
}

// spot is how far a text is scrolled.
type spot struct{ top, left int }

// forget makes the next frame a whole one.
func (s *Session) forget() {
	s.sent, s.texts, s.trees = map[string]string{}, map[string]*text{}, map[string]*tree{}
}

// frame is the messages that bring the window up to date. Until there is a
// window nothing is said to it, and what is to be said waits.
func (s *Session) frame() []byte {
	var out []byte
	if on := s.core.Unsaved(); on != s.unsaved {
		s.unsaved = on
		out = s.host.Unsaved(on)
	}
	if s.again != nil {
		out = append(out, s.host.Again(s.again)...)
		s.again = nil
	}
	if !s.attached {
		return out
	}
	if s.core.IsField() {
		s.tellField()
	}
	f := framer{s: s, out: out, seen: map[string]bool{}, ids: map[string]string{}, after: nil}
	f.say("hello", schema.HelloMsg{T: "hello", V: schema.Version})
	f.write(s.said...)
	s.said = nil
	s.keepKeysInSight()
	if s.sideAsked && s.keysInSide() {
		f.write(encode(schema.ShowSideMsg{T: "showSide"}))
		s.sideClosed = false
	}
	s.sideAsked = false
	if s.size.Main.Cols > 0 && s.size.Main.Rows > 0 {
		f.draw(s.fit())
	}
	return f.out
}

// ---- the room ----

// fit brings what depends on the size of the window and on what is open up to
// date, and returns the room there is.
func (s *Session) fit() core.Room {
	c := s.core
	room, side := s.measure()
	s.fitTab(c.Cur(), side, &room.Main)
	if room.Split {
		s.fitTab(c.OtherTab(), 1-side, &room.Other)
	}
	c.FitPopups(room)
	if !c.LspUI.Hover.Open() {
		s.hover = noHoverSel()
	}
	return room
}

// measure tells the core how big the panes are, and returns the room they have
// and the side of the one with the focus. It scrolls nothing: a press gives the
// focus to a pane of another width, and is on the text as the window shows it.
func (s *Session) measure() (room core.Room, side int) {
	c := s.core
	cols := s.size.Main.Cols
	first := cols
	split := c.SplitWanted() && cols >= core.MinSplitW
	s.split = split
	if split {
		first = part(cols-1, s.share(core.BorderPanes))
	}
	widths := [2]int{first, cols - 1 - first}
	if split {
		side = c.Tabs.Side()
	}
	var other core.PaneRoom
	if split {
		other = s.paneRoom(c.OtherTab(), widths[1-side])
	}
	room = core.Room{Main: s.paneRoom(c.Cur(), widths[side]), Other: other, Split: split, SideRows: s.size.Side.Rows, Whole: true}
	c.SetSizes(core.Sizes{
		ScreenW: s.size.Cols, ScreenH: s.size.Rows, EditRows: room.Main.Rows, EditorCols: cols, TextCols: room.Main.Cols, DiffBaseCols: room.Main.Diff.LeftW,
		PopupPad: popupPad, PopupPadCols: popupPadCols,
	})
	return room, side
}

// popupPad is core.Sizes.PopupPad of the window: its frames have more space in
// them, and its titles and keys have rows higher than those of a text.
const popupPad = 6

// popupPadCols is core.Sizes.PopupPadCols of the window: the comment editor has
// 34px of space on each side of its text (.ed-placed and the composer in
// popups.css), more than 10 cells in all, and a cell more for the cursor at the
// end of a full row. In a terminal it has 6 cells less than its pane.
const popupPadCols = 6

// minPart is the least cells of a part of a split.
const minPart = 10

// part is the cells of the first side of a split of n cells at share.
func part(n int, share float64) int {
	return core.Clamp(int(float64(n)*share), min(minPart, n), max(min(minPart, n), n-minPart))
}

// paneRoom is the room t has in a pane w cells wide. A text keeps the last cell
// for its scroll bar.
func (s *Session) paneRoom(t *core.Tab, w int) core.PaneRoom {
	rows, bar := s.size.Main.Rows, max(0, w-1)
	cols, preview := bar, 0
	leftW, rightX, rightW := 0, 0, bar // of a diff
	switch {
	case !t.IsText():
		cols = w
	case s.core.DiffFileOf(t) != nil:
		if s.core.Gd.SplitShown(s.core.DiffFileOf(t)) {
			leftW = part(max(0, w-2), s.share(core.BorderDiff))
			rightX, rightW = leftW+1, max(0, w-2-leftW)
		}
		cols = rightW
	case t.Md.Mode == core.PreviewFull:
		cols, preview = 0, bar
	case t.Md.Mode == core.PreviewSplit:
		left := part(bar, s.share(core.BorderPreview))
		cols, preview = max(0, left-1), max(0, w-left-2)
	}
	none := core.RowRange{From: 0, To: 0}
	return core.PaneRoom{
		Width: w, Cols: cols, Rows: rows, PreviewCols: preview, Hold: none, HoldPreview: none,
		Diff: core.DiffGeom{Top: 0, H: rows, LeftW: leftW, RightX: rightX, RightW: rightW, BarX: bar},
	}
}

// fitTab makes the diff and the preview of t, the tab in the pane side, follows
// its cursor, and says in r which rows the window holds.
func (s *Session) fitTab(t *core.Tab, side int, r *core.PaneRoom) {
	if !t.IsText() {
		return
	}
	c := s.core
	c.DiffFor(t)
	if r.PreviewCols > 0 {
		c.FitPreview(t, r.PreviewCols)
	}
	if t == c.CurText() {
		c.FitCursor(t, r.Cols, r.Rows)
	}
	if r.Cols > 0 {
		r.Hold = s.hold(keyOfText(side, partText), t.Path(), c.TextTop(t), r.Rows)
	}
	if r.PreviewCols > 0 {
		p := c.BuildPreviewPane(t, r.PreviewCols, r.Rows)
		r.HoldPreview = s.hold(keyOfText(side, partPreview), p.ID, p.Viewport.Top, r.Rows)
	}
}

// hold is the rows of the text key that the window holds from now on. Those it
// asked for stay while any of them is in view, and grow with a view that sticks
// out of them, as when lines are added at the end. A view that has left them, and
// another text, begin again with the rows around the view.
func (s *Session) hold(key, id string, top, rows int) core.RowRange {
	around := core.RowRange{From: max(0, top-rows), To: top + 2*rows}
	t := s.texts[key]
	if t == nil || t.id != id || t.want.From >= top+rows || t.want.To <= top {
		return around
	}
	if t.want.From > top {
		t.want.From = around.From
		t.want.To = min(t.want.To, t.want.From+maxHold)
	}
	if t.want.To < top+rows {
		t.want.To = around.To
		t.want.From = max(t.want.From, t.want.To-maxHold)
	}
	return t.want
}

// The parts of a pane that a text can be, as the ends of its key.
const (
	partText    = "text"
	partBase    = "base"
	partPreview = "preview"
)

func keyOfText(side int, part string) string { return fmt.Sprintf("%d.%s", side, part) }

// ---- the scroll ----

// scrolled is the window saying where a text is. An image and the first screen
// are texts to the window too, and do not scroll.
func (s *Session) scrolled(m schema.Request) {
	t := s.texts[m.Key]
	if t == nil || t.tab == nil || !t.tab.IsText() || m.N > 0 && m.N < t.scroll {
		return
	}
	if t.preview {
		s.core.ScrollPreview(t.tab, m.Top)
		t.at = spot{top: max(0, m.Top), left: 0}
		return
	}
	s.core.ScrollText(t.tab, m.Top, m.Left)
	t.at = s.spotOf(t)
	for _, part := range []string{partText, partBase} { // the sides of a diff scroll together
		if o := s.texts[keyOfText(t.side, part)]; o != nil && o.tab == t.tab {
			o.at = t.at
		}
	}
}

func (s *Session) spotOf(t *text) spot {
	return spot{top: s.core.TextTop(t.tab), left: t.tab.Buf.ScrollCol}
}

// ---- the messages ----

// framer makes the messages of a frame.
type framer struct {
	s    *Session
	out  []byte
	seen map[string]bool   // the keys of the texts and trees in this frame
	ids  map[string]string // the keys of the texts of the pane with the focus, by their ids
	// after is what follows the message of the view that names its texts and trees.
	after []any
}

func (f *framer) write(messages ...[]byte) {
	for _, m := range messages {
		f.out = append(f.out, m...)
	}
}

// say sends m, unless the message called name was the same the last time.
func (f *framer) say(name string, m any) {
	b := encode(m)
	if f.s.sent[name] == string(b) {
		return
	}
	f.s.sent[name] = string(b)
	f.write(b)
}

// view is say for a view with its texts and trees after it.
func (f *framer) view(name string, v any) {
	f.say(name, schema.ViewMsg{T: name, View: v})
	for _, m := range f.after {
		f.write(encode(m))
	}
	f.after = nil
}

// draw makes the messages of what there is in room.
func (f *framer) draw(room core.Room) {
	s, c := f.s, f.s.core
	f.say("colors", schema.ColorsMsg{T: "colors", Colors: core.CurTheme().Palette()})
	f.say("title", titleOf(c))
	screen, popups := c.Screen(room), c.Popups(room)
	f.say("head", schema.BarsMsg{T: "head", Bars: barsOf(screen.Head)})
	if screen.Side == nil {
		f.view("side", nil)
	} else {
		f.view("side", f.shape(screen.Side, place{side: 0, tab: nil, focus: false}))
	}
	f.view("main", f.panes(screen.Main))
	f.say("foot", footOf(c, screen.Foot))
	f.say("popups", schema.PopupsMsg{T: "popups", Popups: f.popups(popups)})
	for key := range s.texts { // what the window does not show any more, it does not hold
		if !f.seen[key] {
			delete(s.texts, key)
		}
	}
	for key := range s.trees {
		if !f.seen[key] {
			delete(s.trees, key)
		}
	}
}

func titleOf(c *core.Core) schema.TitleMsg {
	folder := core.VisibleText(filepath.Base(c.Root))
	t := c.TitleOf(c.Cur())
	if t == nil {
		return schema.TitleMsg{T: "title", Path: "", Dirty: false, Folder: folder}
	}
	return schema.TitleMsg{T: "title", Path: core.VisibleText(t.Text), Dirty: t.Dirty, Folder: folder}
}

// place is the pane that a shape is in.
type place struct {
	side  int
	tab   *core.Tab
	focus bool // it is the pane the editor is in
}

// panes is the panes of the editor.
func (f *framer) panes(v core.View) any {
	c := f.s.core
	if v, ok := v.(core.Split); ok && v.Border == core.BorderPanes {
		at := func(side int) place {
			if side == c.Tabs.Side() {
				return place{side: side, tab: c.Cur(), focus: true}
			}
			return place{side: side, tab: c.OtherTab(), focus: false}
		}
		return schema.SplitView{
			Kind: "split", Head: nil, Border: v.Border, Down: false, First: f.shape(v.First, at(0)), Second: f.shape(v.Second, at(1)), Active: v.Active,
		}
	}
	return f.shape(v, place{side: 0, tab: c.Cur(), focus: true})
}

// shape is v, a part of the pane at.
func (f *framer) shape(v core.View, at place) any {
	switch v := v.(type) {
	case core.Text:
		return f.text(v, at)
	case core.Tree:
		return f.tree(v)
	case core.Split:
		return schema.SplitView{
			Kind: "split", Head: barOf(v.Head), Border: v.Border, Down: v.Border.Down(),
			First: f.shape(v.First, at), Second: f.shape(v.Second, at), Active: v.Active,
		}
	case core.List:
		return listOf(v)
	}
	return nil
}

// text is v, a text of the pane at. Its lines and its scroll follow the view.
func (f *framer) text(v core.Text, at place) any {
	s := f.s
	part, isPreview := partText, strings.HasSuffix(v.ID, "#preview") && v.Edit == nil
	switch {
	case isPreview:
		part = partPreview
	case v.Side == core.SideOld:
		part = partBase
	}
	key := keyOfText(at.side, part)
	f.seen[key] = true
	if at.focus {
		f.ids[v.ID] = key
	}
	t := s.texts[key]
	fresh := t == nil || t.id != v.ID || t.tab != at.tab
	if fresh {
		none := text{
			tab: at.tab, id: v.ID, side: 0, base: false, preview: false, cols: 0, rows: 0, want: core.RowRange{From: 0, To: 0}, at: spot{top: 0, left: 0},
			held: held{told: false, from: 0, rows: nil, total: 0, wide: 0}, made: made{side: "", from: 0, rows: nil}, scroll: 0,
		}
		t = &none
		s.texts[key] = t
	}
	t.side, t.base, t.preview = at.side, part == partBase, isPreview
	if v.Edit == nil && t.cols != v.View.Cols {
		t.held.wide = 0 // its lines are laid out for the width: the widest of the old ones says nothing
	}
	t.cols, t.rows = v.View.Cols, v.View.Rows

	var selected func(core.PaneLine) (from, to int)
	if isPreview {
		selected = func(l core.PaneLine) (int, int) {
			return s.core.PreviewSelCols(at.tab, t.cols, l.No, core.Line{No: l.No, Spans: l.Spans})
		}
	}
	lc := lineMaker{text: v, popup: false, selected: selected}
	var lines []schema.Line
	var rows []heldRow
	if v.Edit != nil {
		lines, rows = t.made.lines(lc, v)
	} else {
		lines, rows = make([]schema.Line, len(v.Lines)), make([]heldRow, len(v.Lines))
		for i, l := range v.Lines {
			lines[i] = lc.line(l)
			rows[i] = rowOf(lines[i])
		}
	}
	total := v.View.Total
	if v.Edit == nil && !isPreview {
		total = len(v.Lines) // the first screen, or an image: as high as the pane
	}
	if m := t.held.take(key, v.ID, v.From, total, lines, rows); m != nil {
		f.after = append(f.after, *m)
	}
	if now := (spot{top: v.View.Top, left: v.View.Left}); fresh || now != t.at {
		t.at = now
		s.scrolls++
		t.scroll = s.scrolls
		f.after = append(f.after, schema.ScrollMsg{T: "scroll", Key: key, Top: now.top, Left: now.left, N: s.scrolls})
	}
	return schema.TextView{
		Kind: "text", Key: key, ID: v.ID, Head: barOf(v.Head), Edit: s.editOf(v, at.tab, t.base), Side: v.Side, Dim: v.Dim, Bar: scrollOf(v.Bar),
		Top: 0, Total: 0, Cols: 0, Lines: nil, Images: imagesOf(v.Images), Start: startOf(v.Start),
	}
}
