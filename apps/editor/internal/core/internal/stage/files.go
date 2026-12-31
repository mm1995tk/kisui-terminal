package stage

import (
	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/core/internal/desk"
	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/core/internal/feature/editkeys"
	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/core/internal/feature/explorer"
	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/core/internal/feature/regions"
	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/core/internal/feature/statusline"
	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/core/internal/flow/language"
	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/core/internal/msg"
	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/core/internal/system/paths"
	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/core/internal/text/buffer"
	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/dict"
)

// Files shows, closes and saves the files of the desk, with what must follow it: the language
// servers know the open files, the modal editing begins in normal mode, the file tree selects
// what is shown, and the status line says what went wrong.
type Files struct {
	Stage  Stage
	Desk   *desk.State
	Keys   *editkeys.State
	Lang   *language.State
	Tree   *explorer.Tree
	Status *statusline.State

	Root        string          // the folder that a path is told from
	ImageClosed func(id uint32) // tells the UI that an image is not shown any more
}

// Did does what the outcomes of the desk ask.
func (f Files) Did(outcomes []desk.Outcome) {
	for _, o := range outcomes {
		switch o := o.(type) {
		case desk.Opened:
			f.Keys.BackToNormal()
			f.Attach(o.Tab)
		case desk.Closed:
			f.Lang.Detach(o.Tab)
			if o.Tab.Image() != nil {
				f.ImageClosed(o.Tab.Image().Id)
			}
		case desk.Turned:
			f.LeftText()
		case desk.Reveal:
			f.Reveal(o.Path)
		case desk.Notice:
			f.Status.Say(o.Msg, o.Bad)
		case desk.Failed:
			f.Status.Fail(o.Err)
		}
	}
}

// LeftText ends what belongs to the text that was typed in.
func (f Files) LeftText() {
	f.Keys.BackToNormal()
	f.Lang.Popups().CloseCompletion()
}

// Attach opens t on the language servers of its language, which single-file mode does
// without.
func (f Files) Attach(t *desk.Tab) {
	if f.Stage.Single {
		return
	}
	for _, err := range f.Lang.Attach(t) {
		f.Status.Fail(err)
	}
}

// Reveal selects path in the file tree, which single-file mode does not have.
func (f Files) Reveal(path string) {
	if !f.Stage.Single {
		f.Tree.Reveal(path)
	}
}

// ---- showing ----

// Open shows the file at path, opening a tab for it unless one is open. The keys stay where
// they are. It reports whether the file is shown.
func (f Files) Open(path string) bool {
	outs, ok := f.Desk.Open(path)
	f.Did(outs)
	return ok
}

// OpenText is Open for a text that is about to be edited. t is the file, not the view of HEAD
// that diff mode may show in its place, and nil when it holds no text.
func (f Files) OpenText(path string) (t *desk.Tab, ok bool) {
	if !f.Open(path) {
		return nil, false
	}
	if t = f.Desk.CurTab(); !t.IsText() {
		return nil, true
	}
	return t, true
}

// Show opens the file at path and gives it the keys. at, unless it is nil, puts the cursor in
// the text of the file. It reports whether the file is shown; when it is not, the keys stay.
func (f Files) Show(path string, at func(t *desk.Tab)) bool {
	if !f.Open(path) {
		return false
	}
	if t := f.Desk.CurText(); t != nil && at != nil {
		at(t)
	}
	f.Stage.Focus(regions.FocusEditor)
	return true
}

// GoTo is Show from a place that Ctrl+O goes back to.
func (f Files) GoTo(path string, at func(t *desk.Tab)) bool {
	f.Desk.MarkJump(f.Desk.Cur())
	return f.Show(path, at)
}

// GoToTab is GoTo for a file that is open.
func (f Files) GoToTab(t *desk.Tab) {
	f.Desk.MarkJump(f.Desk.Cur())
	f.Did(f.Desk.ShowHere(t))
	f.Stage.Focus(regions.FocusEditor)
}

// GoToLine goes to line n, counted from 1, of t, where the cursor is.
func (f Files) GoToLine(t *desk.Tab, n int) {
	f.Desk.MarkJump(t)
	if t.IsText() {
		t.Buf.GotoLine(n)
		f.Desk.Follow()
	}
	f.Stage.Focus(regions.FocusEditor)
}

// Jump goes back (dir -1) or forward (dir +1) in the positions jumped from. The cursor
// is in t, and hang is what hangs under the lines of a tab.
func (f Files) Jump(t *desk.Tab, dir int, hang func(t *desk.Tab) desk.Hang) {
	outs, ok := f.Desk.Jump(t, dir, hang)
	f.Did(outs)
	if ok {
		f.Stage.Focus(regions.FocusEditor)
	}
}

// ToPane moves the keys to the pane on side (0 = left, 1 = right).
func (f Files) ToPane(side int) {
	outs, ok := f.Desk.FocusSide(side)
	f.Did(outs)
	if ok {
		f.Stage.Focus(regions.FocusEditor)
	}
}

// ---- closing ----

// Close closes t, whatever is not saved.
func (f Files) Close(t *desk.Tab) { f.closed(f.Desk.Close(t)) }

// CloseAllBut closes every tab but keep (nil keeps none), whatever is not saved.
func (f Files) CloseAllBut(keep *desk.Tab) { f.closed(f.Desk.CloseAllBut(keep)) }

// closed follows the tabs of outs being closed: another file is shown, or none,
// and then the file tree has the keys.
func (f Files) closed(outs []desk.Outcome) {
	f.Did(outs)
	f.LeftText()
	if !f.Stage.Single && len(f.Desk.All()) == 0 && f.Stage.Regions.Focus() == regions.FocusEditor {
		f.Stage.Focus(regions.FocusExplorer)
	}
}

// LeaveReadOnly ends insert mode when the text the cursor is in takes no edits:
// it may have become so while it was typed in (diff mode switched to HEAD, a tour
// began).
func (f Files) LeaveReadOnly() {
	t := f.Desk.Side()
	if f.Keys.Mode() == editkeys.Insert && (t.ReadOnlyShown() || t.IsText() && t.Buf.Locked) {
		f.LeftText()
	}
}

// ---- saving ----

// Save writes t to its file and tells who follows it. The status line says how it went.
func (f Files) Save(t *desk.Tab) error {
	if err := f.Desk.Save(t); err != nil {
		f.Status.Fail(err)
		return err
	}
	f.saved(t)
	f.Status.Info(msg.T1(dict.Dict.Saved, paths.RelTo(f.Root, t.Buf.Path)))
	return nil
}

// SaveAll writes every changed file that has a name, up to the first that cannot be written.
func (f Files) SaveAll() error {
	ts, err := f.Desk.SaveAll()
	f.saved(ts...)
	if err != nil {
		f.Status.Fail(err)
		return err
	}
	f.Status.Info(msg.T1(dict.Dict.SavedMany, len(ts)))
	return nil
}

// SaveAs writes t to path, which is its name from then on.
func (f Files) SaveAs(t *desk.Tab, path string) {
	isNew := t.SaveAs(path)
	f.Save(t)
	if isNew {
		f.Attach(t)
	}
	f.Tree.Refresh()
	f.Tree.Reveal(path)
}

// saved tells who follows the files on disk that ts were written.
func (f Files) saved(ts ...*desk.Tab) {
	for _, t := range ts {
		f.Lang.Saved(f.Desk.All(), t)
	}
	if len(ts) > 0 {
		f.Tree.LoadGitStatus()
	}
}

// PutAt puts the cursor of t on line and col, counted from 1 and kept in the
// text. Without a line (0) it stays where it is.
func (f Files) PutAt(t *desk.Tab, line, col int) {
	if line == 0 {
		return
	}
	b := t.Buf
	b.GotoLine(line)
	if col > 0 {
		row := b.Cur.Row
		b.SetCursor(row, buffer.VisualCol(b.Lines[row], min(col-1, len(b.Lines[row]))), false)
	}
	f.Desk.Follow()
}
