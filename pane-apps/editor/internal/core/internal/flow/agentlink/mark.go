package agentlink

import (
	"fmt"
	"path/filepath"
	"strings"

	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/core/internal/desk"
	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/core/internal/feature/agent"
	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/core/internal/msg"
	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/core/internal/protocol/ctl"
	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/core/internal/screen/frame"
	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/core/internal/settings"
	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/dict"
)

// mark.go is the marks of an agent (shj mark, #699): "look at this later",
// left on a line with a few words, which stay until the person removes them.

// marks is the marks of the folder, read the first time they are asked for.
func (s *State) marks() *agent.Marks {
	m := s.agent.Marks()
	m.Read(s.root, s.single, func() settings.Options { return s.options })
	return m
}

// ReadMarks reads the marks kept for the folder, unless they were read before.
func (s *State) ReadMarks() { s.marks() }

// Notes is the marks of the file of t as t shows it: the note of each line
// that has one (several marks on one line join their notes). nil when it has
// none.
func (s *State) Notes(t *desk.Tab) map[int]string {
	if t == nil || t.Kind() != desk.TabText || t.Buf.Path == "" || t.IsBase() { // the base of a diff has no marks
		return nil
	}
	return s.marks().NotesOn(t.Buf.Path, t.Buf.Lines)
}

// MarkCount is how many marks the file at path (absolute) has.
func (s *State) MarkCount(path string) int { return s.marks().Count(path) }

// placed is every mark with the line it is shown on now (in the open
// tab of its file, or in the file on disk), sorted by path and that line. A
// file that cannot be read keeps the marks' own lines.
func (s *State) placed(d *desk.State) []agent.PlacedMark {
	return s.marks().Placed(func(path string) [][]rune {
		ls, _ := d.Lines(path)
		return ls
	})
}

// SettleMarks writes down where the marks of the file of t are now, when the
// file is saved: a mark whose line moved keeps its new number, so that it
// follows the next change from there.
func (s *State) SettleMarks(t *desk.Tab) []Outcome {
	if t == nil || t.Kind() != desk.TabText {
		return nil
	}
	return s.did(s.marks().Settle(t.Buf.Path, t.Buf.Lines))
}

// markTab is the tab in the focused pane when its lines can have marks: not the
// base side of a diff, whose lines are not the file's.
func markTab(d *desk.State) *desk.Tab {
	if t := d.CurText(); t != nil && !t.IsBase() {
		return t
	}
	return nil
}

// OnMark reports whether the cursor is on a line with a mark.
func (s *State) OnMark(d *desk.State) bool {
	t := markTab(d)
	if t == nil {
		return false
	}
	_, ok := s.Notes(t)[t.Buf.Cur.Row]
	return ok
}

// StepMark moves to the next mark (by = 1) or the previous one (by = -1) after
// the cursor of from, going on into the next file and round from the last mark to
// the first.
func (s *State) StepMark(d *desk.State, sz frame.Sizes, from *desk.Tab, by int) []Outcome {
	if s.single {
		return nil // single-file mode has no marks
	}
	path, row := "", -1
	if from.IsText() {
		path, row = from.Buf.Path, from.Buf.Cur.Row
	}
	return s.moved(d, sz, from, agent.Step(s.placed(d), path, row, by))
}

// OpenMark opens the file of m and puts the cursor on its line, as a
// pointing does but without the light and the bubble, and gives the keys to
// the editor: the person moved to the mark (Space k n from the file tree, a
// pick from the list), unlike a pointing of an agent. The cursor was in from.
func (s *State) OpenMark(d *desk.State, sz frame.Sizes, from *desk.Tab, m agent.PlacedMark) []Outcome {
	p, why := s.target(d, agent.PointerTo(m.Path, m.At, m.At))
	if !why.IsZero() {
		return []Outcome{failed(why)}
	}
	d.MarkJump(from)
	t, why, outs := s.open(d, p)
	if !why.IsZero() {
		return append(outs, failed(why))
	}
	return append(outs, s.place(d, sz, t, p), Focus{})
}

// RemoveMark removes the marks on the cursor's line (Space k d: the
// person has looked at it).
func (s *State) RemoveMark(d *desk.State) []Outcome {
	path, lines, row := markCursor(d)
	return s.did(s.marks().RemoveLine(path, lines, row))
}

// RemoveFileMarks removes the marks of the file of the current tab (Space k D).
func (s *State) RemoveFileMarks(d *desk.State) []Outcome {
	path, _, _ := markCursor(d)
	return s.did(s.marks().RemoveFile(path))
}

// markCursor is the file whose lines can have marks (markTab) that is shown,
// with its lines and the cursor's; "" when there is none.
func markCursor(d *desk.State) (path string, lines [][]rune, row int) {
	t := markTab(d)
	if t == nil {
		return "", nil, 0
	}
	return t.Buf.Path, t.Buf.Lines, t.Buf.Cur.Row
}

// PickMark lists the marks (Space k l) for the person to pick one.
func (s *State) PickMark(d *desk.State) []Outcome { return s.did(agent.Choose(s.placed(d))) }

// Mark handles "mark" of the control socket: shj mark add <path> <line>
// <note>, shj mark list and shj mark clear [path].
func (s *State) Mark(d *desk.State, r ctl.Request) (Answer, []Outcome) {
	if s.single {
		return Refused(msg.T(dict.Dict.ControlMarkSingle)), nil
	}
	switch r.Op {
	case "add":
		return s.addMark(d, r)
	case "list":
		var out []string
		for _, m := range s.placed(d) {
			out = append(out, fmt.Sprintf("%s:%d: %s", s.rel(m.Path), m.At+1, m.Note))
		}
		return Done(msg.S(strings.Join(out, "\n"))), nil
	case "clear":
		return s.clearMarks(d, r.Path)
	}
	return Refused(msg.T(dict.Dict.ControlUnknownCmd).Add("mark " + r.Op)), nil
}

// clearMarks removes the marks of the file at path, "" for those of every file.
func (s *State) clearMarks(d *desk.State, path string) (Answer, []Outcome) {
	if path != "" {
		if !filepath.IsAbs(path) {
			return CantOpen(path), nil
		}
		path = filepath.Clean(path)
		if t := d.TextTab(path); t != nil {
			path = t.Path() // the name the marks were put by when it is open through a symbolic link
		}
	}
	n, outs := s.marks().Clear(path)
	message := msg.S("")
	if n > 0 {
		message = msg.T1(dict.Dict.MarkCleared, n)
	}
	return Done(message), s.did(outs)
}

// addMark puts a mark: the line (1-based, one line) of the file must be
// there, and the note must have words. A mark already on the line takes the
// new note.
func (s *State) addMark(d *desk.State, r ctl.Request) (Answer, []Outcome) {
	p, note, why := agent.MarkOf(r.Path, r.Line, r.Text)
	if !why.IsZero() {
		return Refused(why), nil
	}
	if p, why = s.target(d, p); !why.IsZero() {
		return Refused(why), nil
	}
	lines, err := d.Lines(p.Path)
	if err != nil {
		return Refused(msg.Cat(cantOpen(s.rel(p.Path)), ": ", msg.Of(err))), nil
	}
	why, outs := s.marks().Put(p, s.rel(p.Path), lines, note)
	if !why.IsZero() {
		return Refused(why), nil
	}
	return Done(msg.S("")), s.did(outs)
}
