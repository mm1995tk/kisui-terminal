package agentlink

import (
	"os"
	"path/filepath"
	"time"

	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/core/internal/desk"
	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/core/internal/feature/agent"
	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/core/internal/msg"
	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/core/internal/protocol/ctl"
	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/core/internal/screen/frame"
	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/core/internal/screen/hang"
	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/core/internal/screen/picture"
	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/dict"
)

// point.go is the pointing of an agent (shj point, #697): lines of a file lit
// in yellow for a moment, with a bubble of text under them that stays until
// the next key of the editor or the next pointing. A tour (#698) shows each of
// its stops the same way, with its own heading and hint on the bubble and
// lines that stay lit. Here is what opens the file and moves the cursor.

// pointFade is how long the lines that shj point points at stay lit.
const pointFade = 3 * time.Second

// Point handles "point" of the control socket: shj point <path> <lines> [text].
func (s *State) Point(d *desk.State, sz frame.Sizes, r ctl.Request) (Answer, []Outcome) {
	p, why := agent.PointerOf(r.Path, r.Line, r.Text)
	if !why.IsZero() {
		return Refused(why), nil
	}
	p.Title, p.Hint = msg.T(dict.Dict.PointTitle), msg.T(dict.Dict.PointHint)
	why, outs := s.show(d, sz, p, pointFade)
	if !why.IsZero() {
		return Refused(why), outs
	}
	return Done(msg.S("")), outs
}

// show shows p: it opens its file (the diff of it when it is one of the
// changes of the diff mode, pointing at the changed side), puts the cursor on
// its first line, scrolls so that the lines and the bubble are in view, and
// lights the lines; the light ends after fade (0 = it stays). The keys stay
// where they are, so a person talking to the agent in the terminal goes on
// doing so. why is the reason when p cannot be shown; a file or a line that is
// not there is found before anything changes (target).
func (s *State) show(d *desk.State, sz frame.Sizes, p agent.Pointer, fade time.Duration) (why msg.Msg, outs []Outcome) {
	p, why = s.target(d, p)
	if !why.IsZero() {
		return why, nil
	}
	d.MarkJump(d.Cur())
	t, why, outs := s.open(d, p)
	if !why.IsZero() {
		return why, outs
	}
	p.Path = t.Path() // a file open through a symbolic link keeps the name it was opened by
	seq := s.agent.Point().Show(p)
	outs = append(outs, s.place(d, sz, t, p)) // once it is shown: the scroll counts the room of its bubble
	if fade > 0 {
		outs = append(outs, After{Wait: fade, Then: Faded{seq: seq}})
	}
	return why, outs
}

// target checks, changing nothing, that p can be shown: the file is
// there, is text (not an image, a video or a PDF), not too large, and has the
// lines. The answer is p with the path it
// is opened by (the name of a tab open through a symbolic link), or the
// reason it cannot be shown.
func (s *State) target(d *desk.State, p agent.Pointer) (agent.Pointer, msg.Msg) {
	p.Path = filepath.Clean(p.Path)
	rel := s.rel(p.Path)
	st, err := os.Stat(p.Path)
	if err != nil || st.IsDir() {
		return p, msg.T1(dict.Dict.ControlPointNoFile, rel)
	}
	if picture.Readable(p.Path) || isMedia(p.Path) {
		return p, cantOpen(rel) // it has no lines to point at
	}
	open := d.TextTab(p.Path)
	if st.Size() > desk.MaxOpenSize && open == nil {
		return p, msg.T1(dict.Dict.FileTooLarge, rel) // as desk.State.Open, before reading it to count the lines
	}
	lines, err := d.Lines(p.Path)
	if err != nil {
		return p, msg.Cat(cantOpen(rel), ": ", msg.Of(err))
	}
	if n := len(lines); p.End >= n {
		return p, msg.T3(dict.Dict.ControlPointOutside, p.End+1, rel, n)
	}
	if open != nil {
		p.Path = open.Path() // the tab open through a symbolic link, not a second one
	}
	return p, msg.S("")
}

// open shows the file of p, which target checked: in the diff of
// diff mode at its changed side when it is one of the changes, with its
// source in view when it is a Markdown file shown as a full preview. The
// answer is the tab that shows it (the HEAD view of diff mode when there is
// one), or the reason it cannot be shown (the file went away or cannot be
// read since target checked it).
func (s *State) open(d *desk.State, p agent.Pointer) (t *desk.Tab, why msg.Msg, outs []Outcome) {
	if f := d.Diff().ByAbs()[p.Path]; d.Diff().On() && f != nil {
		_, _ = d.Diff().Cross(f, false) // the changed side, where the lines are
	}
	opened, ok := d.Open(p.Path)
	outs = []Outcome{InDesk{Outs: opened}}
	if !ok {
		return nil, cantOpen(s.rel(p.Path)), outs
	}
	d.SyncHeads() // a tab just opened gets its HEAD view now, which is what is shown
	t = d.CurText()
	if t == nil || !desk.SameFile(t.Path(), p.Path) {
		return nil, cantOpen(s.rel(p.Path)), outs
	}
	t.Preview().ShowText() // the lines are not shown in the full preview
	return t, msg.S(""), outs
}

// place puts the cursor on the first line of p in t and scrolls t so that the lines and
// the bubble are in view.
func (s *State) place(d *desk.State, sz frame.Sizes, t *desk.Tab, p agent.Pointer) Outcome {
	// t is the HEAD view of diff mode when it shows one; the tab
	// itself goes to the same place, for when the view is dropped.
	for _, tab := range []*desk.Tab{d.CurTab(), t} {
		last := max(0, len(tab.Buf.Lines)-1)
		start, end := min(p.Start, last), min(p.End, last)
		v, bubble := desk.Sight{Sizes: sz, Hang: s.Hang(d, sz, tab)}, 0
		if p.HasBubble() && sz.EditRows > 0 {
			bubble = p.Room(sz.TextCols, sz.EditRows, start, end, v.Hang.Rows.Notes).Rows
		}
		d.PlaceAt(tab, start, end, bubble, v)
	}
	return Placed{}
}

// Lit reports which lines of t are lit by the pointing.
func (s *State) Lit(t *desk.Tab) (start, end int, ok bool) {
	if t == nil || t.Kind() != desk.TabText {
		return 0, 0, false
	}
	return s.agent.Point().LitIn(t.Buf.Path)
}

// Bubble reports whether t shows the bubble of the pointing, and under
// which lines it hangs.
func (s *State) Bubble(t *desk.Tab) (start, end int, ok bool) {
	if t == nil || t.Kind() != desk.TabText {
		return 0, 0, false
	}
	return s.agent.Point().BubbleIn(t.Buf.Path, len(t.Buf.Lines))
}

// bubbleRoom is the room the view of t leaves for the bubble of the pointing,
// so that it hides no line: none unless t is the tab that shows the bubble
// (the focused one).
func (s *State) bubbleRoom(d *desk.State, sz frame.Sizes, t *desk.Tab) hang.Bubble {
	start, end, ok := s.Bubble(t)
	if !ok || t != d.CurText() || t.IsBase() || d.FullPreview(t) {
		return hang.Bubble{After: 0, Rows: 0}
	}
	return s.agent.Point().Cur().Room(sz.TextCols, sz.EditRows, start, end, s.Notes(t))
}

// BubbleRows is how many rows the bubble of the pointing takes in t, its
// borders included; 0 when t shows none.
func (s *State) BubbleRows(d *desk.State, sz frame.Sizes, t *desk.Tab) int {
	return s.bubbleRoom(d, sz, t).Rows
}

// Hang is what hangs under the lines of t as it is shown now: the notes of its marks, and
// the room of the bubble of the pointing.
func (s *State) Hang(d *desk.State, sz frame.Sizes, t *desk.Tab) desk.Hang {
	// this reads the marks when they were not yet, which moves their generation
	under := hang.Rows{Notes: s.Notes(t), Bubble: s.bubbleRoom(d, sz, t)}
	return desk.Hang{Rows: under, Gen: s.agent.Marks().Gen()}
}
