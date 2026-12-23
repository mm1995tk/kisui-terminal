package core

import (
	"fmt"
	"path/filepath"
	"strconv"
	"strings"

	"github.com/mm1995tk/shijimi-editor/core/internal/base/buffer"
	"github.com/mm1995tk/shijimi-editor/core/internal/base/cells"
	"github.com/mm1995tk/shijimi-editor/core/internal/base/config"
	"github.com/mm1995tk/shijimi-editor/core/internal/base/ctl"
	"github.com/mm1995tk/shijimi-editor/core/internal/base/hang"
	"github.com/mm1995tk/shijimi-editor/core/internal/base/msg"
	"github.com/mm1995tk/shijimi-editor/core/internal/feature/agent"
)

// mark.go is the marks of an agent (shj mark, #699): "look at this later",
// left on a line with a few words, which stay until the person removes them.
// The marks, the file they are kept in and where a mark is shown when its
// file changed are agent's (core/internal/feature/agent); here are the handlers, the
// keys and what needs the tabs.

// MarksSaved is the end of a write of the marks file (agent.MarksWrite).
type MarksSaved struct{ agent.MarksWrite }

func (MarksSaved) isEvent() {}

// markList is the marks of the folder open now (agent.Marks.Of).
func (a *Core) markList() *agent.MarkState {
	return a.marks.Of(a.Root, a.single, func() config.Options { return a.build().Config })
}

// changeMarks applies op to the marks: the views built with the old ones are
// out of date, and the change is written to the marks file (off the main
// loop).
func (a *Core) changeMarks(op agent.MarkOp) []Effect {
	write := a.marks.Change(a.markList(), op)
	if write == nil {
		return nil
	}
	return async(func() Event { return MarksSaved{MarksWrite: write()} })
}

// marksSaved takes the marks the file has after a write, which has the changes
// of other shjs too, unless changes of this one are still to be written (a
// later write brings them) or a later write has ended already (its marks are
// newer); it reports a write that failed.
func (a *Core) marksSaved(m MarksSaved) {
	if m.Err != nil {
		a.Status.Fail(msg.ErrOf(msg.T("mark.savefail", m.Err)))
		return
	}
	a.marks.Saved(a.markList(), m.MarksWrite)
}

// marksOn is the marks of the file of t as t shows it: the note of each line
// that has one (several marks on one line join their notes). nil when it has
// none.
func (a *Core) marksOn(t *Tab) map[int]string {
	if t == nil || t.Kind() != TabText || t.Buf.Path == "" || t.leftOf != nil { // the base of a diff has no marks
		return nil
	}
	return agent.NotesOn(a.markList().List(), t.Buf.Path, t.Buf.Lines)
}

// HasNoteRow reports whether the editor shows a note row under line of t (in
// the plain editor and in the diff view alike, right under the line).
func (a *Core) HasNoteRow(t *Tab, line int) bool {
	_, ok := a.marksOn(t)[line]
	return ok
}

// MarkCount is how many marks the file at path (absolute) has.
func (a *Core) MarkCount(path string) int {
	return agent.Count(a.markList().List(), path)
}

// placedMarks is every mark with the line it is shown on now (in the open
// tab of its file, or in the file on disk), sorted by path and that line. A
// file that cannot be read keeps the marks' own lines.
func (a *Core) placedMarks() []agent.PlacedMark {
	return agent.Placed(a.markList().List(), func(path string) [][]rune {
		ls, _ := a.shownLines(path)
		return ls
	})
}

// settleMarks writes down where the marks of the file of t are now, when the
// file is saved: a mark whose line moved keeps its new number, so that it
// follows the next change from there.
func (a *Core) settleMarks(t *Tab) []Effect {
	if t == nil || t.Kind() != TabText {
		return nil
	}
	moved := agent.Moved(a.markList().List(), t.Buf.Path, t.Buf.Lines)
	if len(moved) == 0 {
		return nil
	}
	return a.changeMarks(agent.MoveOp(moved))
}

// markAtCursor is the note of the mark on the cursor's line of the current
// text tab, and whether there is one.
func (a *Core) markAtCursor() (string, bool) {
	t := a.markTab()
	if t == nil {
		return "", false
	}
	n, ok := a.marksOn(t)[t.Buf.Cur.Row]
	return n, ok
}

// markTab is the current text tab when its lines can have marks: not the
// base side of a diff, whose lines are not the file's.
func (a *Core) markTab() *Tab {
	if t := a.CurText(); t != nil && t.leftOf == nil {
		return t
	}
	return nil
}

// MarkHint is the keys of the marks, shown at the foot while the cursor of
// the editor is on a line with a mark; nothing otherwise.
func (a *Core) MarkHint() msg.Msg {
	if a.Focus != FocusEditor {
		return msg.Msg{Key: "", Args: nil}
	}
	if _, ok := a.markAtCursor(); !ok {
		return msg.Msg{Key: "", Args: nil}
	}
	return msg.T("mark.hint")
}

// gotoMark moves to the next mark (d = 1) or the previous one (d = -1) after
// the cursor, going on into the next file and round from the last mark to
// the first.
func (a *Core) gotoMark(d int) []Effect {
	if a.single {
		return nil // single-file mode has no marks
	}
	path, row := "", -1
	if t := a.CurText(); t != nil {
		path, row = t.Buf.Path, t.Buf.Cur.Row
	}
	ms := a.placedMarks()
	if len(ms) == 0 {
		a.Status.Info("mark.none")
		return nil
	}
	i := agent.Next(ms, path, row, d)
	return a.showMark(ms[i])
}

// showMark opens the file of m and puts the cursor on its line, as a
// pointing does but without the light and the bubble, and gives the keys to
// the editor: the person moved to the mark (Space k n from the file tree, a
// pick from the list), unlike a pointing of an agent.
func (a *Core) showMark(m agent.PlacedMark) []Effect {
	p, e := a.pointTarget(Pointer{
		Path:   m.Path,
		Start:  m.At,
		End:    m.At,
		Text:   "",
		Title:  msg.Msg{Key: "", Args: nil},
		Hint:   msg.Msg{Key: "", Args: nil},
		Lit:    false,
		Bubble: false,
		Bare:   false,
	})
	if !e.IsZero() {
		a.Status.Fail(msg.ErrOf(e))
		return nil
	}
	t, e := a.openPointed(p)
	if !e.IsZero() {
		a.Status.Fail(msg.ErrOf(e))
		return nil
	}
	a.placeAtPoint(t, p)
	return a.SetFocus(FocusEditor)
}

// removeMarkAtCursor removes the marks on the cursor's line (Space k d: the
// person has looked at it).
func (a *Core) removeMarkAtCursor() []Effect {
	t := a.markTab()
	if t == nil {
		a.Status.Info("mark.noneline")
		return nil
	}
	gone := agent.OnLine(a.markList().List(), t.Buf.Path, t.Buf.Lines, t.Buf.Cur.Row)
	if len(gone) == 0 {
		a.Status.Info("mark.noneline")
		return nil
	}
	a.Status.Info("mark.removed")
	return a.changeMarks(agent.RemoveOp(gone))
}

// removeFileMarks removes the marks of the file of the current tab (Space k D).
func (a *Core) removeFileMarks() []Effect {
	t := a.markTab()
	if t == nil {
		a.Status.Info("mark.nonefile")
		return nil
	}
	n := a.MarkCount(t.Buf.Path)
	if n == 0 {
		a.Status.Info("mark.nonefile")
		return nil
	}
	a.Status.Info("mark.cleared", n)
	return a.changeMarks(agent.ClearOp(t.Buf.Path))
}

// markPicker lists the marks (Space k l); picking one moves to it.
func (a *Core) markPicker() []Effect {
	ms := a.placedMarks()
	if len(ms) == 0 {
		a.Status.Info("mark.none")
		return nil
	}
	items := make([]PaletteItem, len(ms))
	for i, m := range ms {
		items[i] = PaletteItem{
			Label:   msg.S(fmt.Sprintf("%s:%d %s", a.Rel(m.Path), m.At+1, cells.Visible(m.Note))),
			Detail:  msg.Msg{Key: "", Args: nil},
			matched: nil,
			index:   0,
		}
	}
	return a.Pal.Pick(msg.T("mark.list.title"), items, func(i int) []Effect { return a.showMark(ms[i]) })
}

// ctlMark handles "mark" of the control socket: shj mark add <path> <line>
// <note>, shj mark list and shj mark clear [path].
func (a *Core) ctlMark(r ctl.Request) (CtlAnswer, []Effect) {
	if a.single {
		return CtlAnswer{Error: msg.T("ctl.mark.single"), OK: false, Message: msg.Msg{Key: "", Args: nil}}, nil
	}
	switch r.Op {
	case "add":
		return a.ctlMarkAdd(r)
	case "list":
		var out []string
		for _, m := range a.placedMarks() {
			out = append(out, fmt.Sprintf("%s:%d: %s", a.Rel(m.Path), m.At+1, m.Note))
		}
		return CtlAnswer{OK: true, Message: msg.S(strings.Join(out, "\n")), Error: msg.Msg{Key: "", Args: nil}}, nil
	case "clear":
		path := ""
		if r.Path != "" {
			if !filepath.IsAbs(r.Path) {
				return CtlAnswer{Error: msg.T("ctl.cantopen").Add(r.Path), OK: false, Message: msg.Msg{Key: "", Args: nil}}, nil
			}
			path = filepath.Clean(r.Path)
			if t := a.openTab(path); t != nil {
				path = t.Path() // the name the marks were put by when it is open through a symbolic link
			}
		}
		n := len(a.markList().List())
		if path != "" {
			n = a.MarkCount(path)
		}
		// The change goes to the marks file even when this shj knows of none:
		// another shj may have put some there since this one read it.
		message := msg.Msg{Key: "", Args: nil}
		if n > 0 {
			message = msg.T("mark.cleared", n)
		}
		return CtlAnswer{OK: true, Error: msg.Msg{Key: "", Args: nil}, Message: message}, a.changeMarks(agent.ClearOp(path))
	}
	return CtlAnswer{Error: msg.T("ctl.unknowncmd").Add("mark " + r.Op), OK: false, Message: msg.Msg{Key: "", Args: nil}}, nil
}

// ctlMarkAdd puts a mark: the line (1-based, one line) of the file must be
// there, and the note must have words. A mark already on the line takes the
// new note.
func (a *Core) ctlMarkAdd(r ctl.Request) (CtlAnswer, []Effect) {
	n, err := strconv.Atoi(strings.TrimSpace(r.Line))
	if err != nil || n < 1 {
		return CtlAnswer{Error: msg.T("ctl.mark.badline", r.Line), OK: false, Message: msg.Msg{Key: "", Args: nil}}, nil
	}
	note := strings.Join(strings.Fields(r.Text), " ") // one line
	if note == "" {
		return CtlAnswer{Error: msg.T("ctl.mark.nonote"), OK: false, Message: msg.Msg{Key: "", Args: nil}}, nil
	}
	if !filepath.IsAbs(r.Path) {
		return CtlAnswer{Error: msg.T("ctl.cantopen").Add(r.Path), OK: false, Message: msg.Msg{Key: "", Args: nil}}, nil
	}
	p, m := a.pointTarget(Pointer{
		Path:   r.Path,
		Start:  n - 1,
		End:    n - 1,
		Text:   "",
		Title:  msg.Msg{Key: "", Args: nil},
		Hint:   msg.Msg{Key: "", Args: nil},
		Lit:    false,
		Bubble: false,
		Bare:   false,
	})
	if !m.IsZero() {
		return CtlAnswer{Error: m, OK: false, Message: msg.Msg{Key: "", Args: nil}}, nil
	}
	lines, err := a.shownLines(p.Path)
	if err != nil {
		return CtlAnswer{Error: msg.Cat(msg.T("ctl.cantopen"), a.Rel(p.Path), ": ", msg.Of(err)), OK: false, Message: msg.Msg{Key: "", Args: nil}}, nil
	}
	mk, m := agent.NewMark(p, a.Rel(p.Path), lines, note)
	if !m.IsZero() {
		return CtlAnswer{Error: m, OK: false, Message: msg.Msg{Key: "", Args: nil}}, nil
	}
	return CtlAnswer{OK: true, Error: msg.Msg{Key: "", Args: nil}, Message: msg.Msg{Key: "", Args: nil}}, a.changeMarks(agent.PutOp(mk, lines))
}

// ---- the rows under the lines of the plain editor ----
//
// The plain editor shows a note row under each line with a mark, and leaves
// room for the bubble of the pointing, so its rows are no longer its lines:
// these turn one into the other. The diff view has those rows among its
// display rows (DiffView.Build) and needs none of them.

// under is the rows that hang under the lines of t as it is shown now.
func (a *Core) under(t *Tab) hang.Rows {
	return hang.Rows{Notes: a.marksOn(t), Bubble: a.bubbleRoom(t)}
}

// TextRowOf is the row (0 = the first row of the text) on which the plain
// editor shows line of t, counting the rows that hang above it; negative when it
// is above the view.
func (a *Core) TextRowOf(t *Tab, line int) int {
	return a.under(t).RowOf(t.Buf.ScrollRow, line)
}

// TextLineAt is the line of t that the plain editor shows on row (0 = the
// first row of the text), and whether the row hangs under it (its note, the
// room of the bubble) rather than being the line itself. Past the end of the
// file the line is past the last one, as without such rows.
func (a *Core) TextLineAt(t *Tab, row int) (line int, under bool) {
	return a.under(t).LineAt(t.Buf.ScrollRow, row)
}

// plainTab is the current text tab when b is its buffer and it is shown in
// the plain editor, whose rows have those that hang under its lines among them; nil in the
// diff view (which counts its display rows on its own) and elsewhere.
func (a *Core) plainTab(b *buffer.Buffer) *Tab {
	if t := a.CurText(); t != nil && t.Buf == b && a.DiffFor(t) == nil {
		return t
	}
	return nil
}

// screenLine is the line of b the editor shows on row (0 = the first row of
// the text), counting the rows under the lines of the plain editor (TextLineAt).
func (a *Core) screenLine(b *buffer.Buffer, row int) int {
	if t := a.plainTab(b); t != nil {
		l, _ := a.TextLineAt(t, row)
		return l
	}
	return b.ScrollRow + row
}

// keepCursorAboveUnder scrolls the plain editor of t, h rows high, further
// down when the rows that hang above the cursor push it below the margin that
// EnsureCursorVisible keeps.
func (a *Core) keepCursorAboveUnder(t *Tab, h int) {
	t.Buf.ScrollRow = a.under(t).ScrollAbove(t.Buf.ScrollRow, t.Buf.Cur.Row, h)
}
