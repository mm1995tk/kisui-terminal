package state

import (
	"fmt"
	"path/filepath"
	"strings"
	"unicode/utf8"

	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/core/internal/desk"
	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/core/internal/feature/agent"
	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/core/internal/feature/palette"
	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/core/internal/feature/regions"
	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/core/internal/msg"
	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/core/internal/protocol/ctl"
	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/core/internal/screen/cells"
	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/core/internal/screen/hang"
	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/core/internal/screen/view"
	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/core/internal/text/buffer"
	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/dict"
)

// mark.go is the marks of an agent (shj mark, #699): "look at this later",
// left on a line with a few words, which stay until the person removes them.

// marksOn is the marks of the file of t as t shows it: the note of each line
// that has one (several marks on one line join their notes). nil when it has
// none.
func (a *State) marksOn(t *desk.Tab) map[int]string {
	if t == nil || t.Kind() != desk.TabText || t.Buf.Path == "" || t.IsBase() { // the base of a diff has no marks
		return nil
	}
	return a.marks().NotesOn(t.Buf.Path, t.Buf.Lines)
}

// hasNoteRow reports whether the editor shows a note row under line of t (in
// the plain editor and in the diff view alike, right under the line).
func (a *State) hasNoteRow(t *desk.Tab, line int) bool {
	_, ok := a.marksOn(t)[line]
	return ok
}

// MarkCount is how many marks the file at path (absolute) has.
func (a *State) MarkCount(path string) int {
	return a.marks().Count(path)
}

// placedMarks is every mark with the line it is shown on now (in the open
// tab of its file, or in the file on disk), sorted by path and that line. A
// file that cannot be read keeps the marks' own lines.
func (a *State) placedMarks() []agent.PlacedMark {
	return a.marks().Placed(func(path string) [][]rune {
		ls, _ := a.desk.Lines(path)
		return ls
	})
}

// settleMarks writes down where the marks of the file of t are now, when the
// file is saved: a mark whose line moved keeps its new number, so that it
// follows the next change from there.
func (a *State) settleMarks(t *desk.Tab) []Effect {
	if t == nil || t.Kind() != desk.TabText {
		return nil
	}
	return a.agentDid(a.marks().Settle(t.Buf.Path, t.Buf.Lines))
}

// markAtCursor is the note of the mark on the cursor's line of the current
// text tab, and whether there is one.
func (a *State) markAtCursor() (string, bool) {
	t := a.markTab()
	if t == nil {
		return "", false
	}
	n, ok := a.marksOn(t)[t.Buf.Cur.Row]
	return n, ok
}

// markTab is the current text tab when its lines can have marks: not the
// base side of a diff, whose lines are not the file's.
func (a *State) markTab() *desk.Tab {
	if t := a.CurText(); t != nil && !t.IsBase() {
		return t
	}
	return nil
}

// MarkHint is the keys of the marks, shown at the foot while the cursor of
// the editor is on a line with a mark; nothing otherwise.
func (a *State) MarkHint() msg.Msg {
	if a.regions.Focus() != regions.FocusEditor {
		return msg.S("")
	}
	if _, ok := a.markAtCursor(); !ok {
		return msg.S("")
	}
	return msg.T(dict.Dict.MarkHint)
}

// gotoMark moves to the next mark (d = 1) or the previous one (d = -1) after
// the cursor of t, going on into the next file and round from the last mark to
// the first.
func (a *State) gotoMark(t *desk.Tab, d int) []Effect {
	if a.single {
		return nil // single-file mode has no marks
	}
	path, row := "", -1
	if t.IsText() {
		path, row = t.Buf.Path, t.Buf.Cur.Row
	}
	return a.agentDidIn(t, agent.Step(a.placedMarks(), path, row, d))
}

// showMark opens the file of m and puts the cursor on its line, as a
// pointing does but without the light and the bubble, and gives the keys to
// the editor: the person moved to the mark (Space k n from the file tree, a
// pick from the list), unlike a pointing of an agent. The cursor was in from.
func (a *State) showMark(from *desk.Tab, m agent.PlacedMark) []Effect {
	p, e := a.pointTarget(agent.PointerTo(m.Path, m.At, m.At))
	if !e.IsZero() {
		a.status.Fail(msg.ErrOf(e))
		return nil
	}
	a.desk.MarkJump(from)
	t, e := a.openPointed(p)
	if !e.IsZero() {
		a.status.Fail(msg.ErrOf(e))
		return nil
	}
	a.placeAtPoint(t, p)
	return a.SetFocus(regions.FocusEditor)
}

// removeMarkAtCursor removes the marks on the cursor's line (Space k d: the
// person has looked at it).
func (a *State) removeMarkAtCursor() []Effect {
	path, lines, row := a.markCursor()
	return a.agentDid(a.marks().RemoveLine(path, lines, row))
}

// removeFileMarks removes the marks of the file of the current tab (Space k D).
func (a *State) removeFileMarks() []Effect {
	path, _, _ := a.markCursor()
	return a.agentDid(a.marks().RemoveFile(path))
}

// markCursor is the file whose lines can have marks (markTab) that is shown,
// with its lines and the cursor's; "" when there is none.
func (a *State) markCursor() (path string, lines [][]rune, row int) {
	t := a.markTab()
	if t == nil {
		return "", nil, 0
	}
	return t.Buf.Path, t.Buf.Lines, t.Buf.Cur.Row
}

// markPicker lists the marks (Space k l); picking one moves to it.
func (a *State) markPicker() []Effect { return a.agentDid(agent.Choose(a.placedMarks())) }

// pickMark opens the palette on ms.
func (a *State) pickMark(ms []agent.PlacedMark) []Effect {
	items := make([]palette.Item, len(ms))
	for i, m := range ms {
		at := fmt.Sprintf("%s:%d ", a.Rel(m.Path), m.At+1)
		about := view.AboutFile(cells.Visible(a.Rel(m.Path)), "")
		about.Lead = utf8.RuneCountInString(at)
		items[i] = palette.Item{
			Label:  msg.S(at + cells.Visible(m.Note)),
			About:  about,
			Detail: msg.S(""),
		}
	}
	return a.pal.Pick(msg.T(dict.Dict.MarkListTitle), items, func(i int) []Effect { return a.showMark(a.Cur(), ms[i]) })
}

// ctlMark handles "mark" of the control socket: shj mark add <path> <line>
// <note>, shj mark list and shj mark clear [path].
func (a *State) ctlMark(r ctl.Request) (CtlAnswer, []Effect) {
	if a.single {
		return CtlAnswer{Error: msg.T(dict.Dict.ControlMarkSingle), OK: false, Message: msg.S("")}, nil
	}
	switch r.Op {
	case "add":
		return a.ctlMarkAdd(r)
	case "list":
		var out []string
		for _, m := range a.placedMarks() {
			out = append(out, fmt.Sprintf("%s:%d: %s", a.Rel(m.Path), m.At+1, m.Note))
		}
		return CtlAnswer{OK: true, Message: msg.S(strings.Join(out, "\n")), Error: msg.S("")}, nil
	case "clear":
		path := ""
		if r.Path != "" {
			if !filepath.IsAbs(r.Path) {
				return CtlAnswer{Error: msg.T(dict.Dict.ControlCantOpen).Add(r.Path), OK: false, Message: msg.S("")}, nil
			}
			path = filepath.Clean(r.Path)
			if t := a.desk.TextTab(path); t != nil {
				path = t.Path() // the name the marks were put by when it is open through a symbolic link
			}
		}
		n, outs := a.marks().Clear(path)
		message := msg.S("")
		if n > 0 {
			message = msg.T1(dict.Dict.MarkCleared, n)
		}
		return CtlAnswer{OK: true, Error: msg.S(""), Message: message}, a.agentDid(outs)
	}
	return CtlAnswer{Error: msg.T(dict.Dict.ControlUnknownCmd).Add("mark " + r.Op), OK: false, Message: msg.S("")}, nil
}

// ctlMarkAdd puts a mark: the line (1-based, one line) of the file must be
// there, and the note must have words. A mark already on the line takes the
// new note.
func (a *State) ctlMarkAdd(r ctl.Request) (CtlAnswer, []Effect) {
	refuse := func(m msg.Msg) (CtlAnswer, []Effect) {
		return CtlAnswer{Error: m, OK: false, Message: msg.S("")}, nil
	}
	p, note, m := agent.MarkOf(r.Path, r.Line, r.Text)
	if !m.IsZero() {
		return refuse(m)
	}
	if p, m = a.pointTarget(p); !m.IsZero() {
		return refuse(m)
	}
	lines, err := a.desk.Lines(p.Path)
	if err != nil {
		return refuse(msg.Cat(msg.T(dict.Dict.ControlCantOpen), a.Rel(p.Path), ": ", msg.Of(err)))
	}
	m, outs := a.marks().Put(p, a.Rel(p.Path), lines, note)
	if !m.IsZero() {
		return refuse(m)
	}
	return CtlAnswer{OK: true, Error: msg.S(""), Message: msg.S("")}, a.agentDid(outs)
}

// ---- the rows under the lines of the plain editor ----
//
// The plain editor shows a note row under each line with a mark, and leaves
// room for the bubble of the pointing, so its rows are no longer its lines:
// these turn one into the other. The diff view has those rows among its
// display rows (DiffView.Build) and needs none of them.

// under is the rows that hang under the lines of t as it is shown now.
func (a *State) under(t *desk.Tab) hang.Rows {
	return hang.Rows{Notes: a.marksOn(t), Bubble: a.bubbleRoom(t)}
}

// TextRowOf is the row (0 = the first row of the text) on which the plain
// editor shows line of t, counting the rows that hang above it; negative when it
// is above the view.
func (a *State) TextRowOf(t *desk.Tab, line int) int {
	return a.under(t).RowOf(t.Buf.ScrollRow, line)
}

// TextLineAt is the line of t that the plain editor shows on row (0 = the
// first row of the text), and whether the row hangs under it (its note, the
// room of the bubble) rather than being the line itself. Past the end of the
// file the line is past the last one, as without such rows.
func (a *State) TextLineAt(t *desk.Tab, row int) (line int, under bool) {
	return a.under(t).LineAt(t.Buf.ScrollRow, row)
}

// plainTab is the current text tab when b is its buffer and it is shown in
// the plain editor, whose rows have those that hang under its lines among them; nil in the
// diff view (which counts its display rows on its own) and elsewhere.
func (a *State) plainTab(t *desk.Tab, b *buffer.Buffer) *desk.Tab {
	if t.IsText() && t.Buf == b && a.DiffFor(t) == nil {
		return t
	}
	return nil
}

// screenLine is the line of b the editor shows on row (0 = the first row of
// the text), counting the rows under the lines of the plain editor (TextLineAt).
func (a *State) screenLine(t *desk.Tab, b *buffer.Buffer, row int) int {
	if t := a.plainTab(t, b); t != nil {
		l, _ := a.TextLineAt(t, row)
		return l
	}
	return b.ScrollRow + row
}

// keepCursorAboveUnder scrolls the plain editor of t, h rows high, further
// down when the rows that hang above the cursor push it below the margin that
// EnsureCursorVisible keeps.
func (a *State) keepCursorAboveUnder(t *desk.Tab, h int) {
	t.Buf.ScrollRow = a.under(t).ScrollAbove(t.Buf.ScrollRow, t.Buf.Cur.Row, h)
}
