package stage

import (
	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/core/internal/desk"
	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/core/internal/feature/editkeys"
	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/core/internal/feature/explorer"
	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/core/internal/feature/lspui"
	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/core/internal/feature/regions"
	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/core/internal/feature/statusline"
	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/core/internal/text/buffer"
)

// Files shows and closes the files of the desk, with what must follow it: the language
// servers know the open files, the modal editing begins in normal mode, the file tree selects
// what is shown, and the status line says what went wrong. What is written to the disk goes
// through Disk.
//
// Its parts are its own. Who has a Files can show and close files with it, and nothing else:
// who also needs the desk or the status line is given them beside it.
type Files struct {
	stage       Stage
	desk        *desk.State
	keys        *editkeys.State
	servers     Servers
	tree        *explorer.Tree
	status      *statusline.State
	imageClosed func(id uint32)
}

// NewFiles is what shows and closes the files that d writes. keys is the modal editing in
// them, and imageClosed tells the UI that an image is not shown any more.
func NewFiles(s Stage, d Disk, keys *editkeys.State, imageClosed func(id uint32)) Files {
	return Files{stage: s, desk: d.Desk, keys: keys, servers: d.Servers, tree: d.Tree, status: d.Status, imageClosed: imageClosed}
}

// Did does what the outcomes of the desk ask.
func (f Files) Did(outcomes []desk.Outcome) {
	for _, o := range outcomes {
		switch o := o.(type) {
		case desk.Opened:
			f.keys.BackToNormal()
			f.servers.Attach(o.Tab)
		case desk.Closed:
			f.servers.Lang.Detach(o.Tab)
			if o.Tab.Image() != nil {
				f.imageClosed(o.Tab.Image().Id)
			}
		case desk.Turned:
			f.leftText()
		case desk.Reveal:
			f.Reveal(o.Path)
		case desk.Notice:
			f.status.Say(o.Msg, o.Bad)
		case desk.Failed:
			f.status.Fail(o.Err)
		}
	}
}

// LeftText ends what belongs to the text that was typed in with keys, whose popups are
// popups.
func LeftText(keys *editkeys.State, popups *lspui.State) {
	keys.BackToNormal()
	popups.CloseCompletion()
}

func (f Files) leftText() { LeftText(f.keys, f.servers.Lang.Popups()) }

// Reveal selects path in the file tree, which single-file mode does not have.
func (f Files) Reveal(path string) {
	if !f.stage.Single {
		f.tree.Reveal(path)
	}
}

// ---- showing ----

// Open shows the file at path, opening a tab for it unless one is open. The keys stay where
// they are. It reports whether the file is shown.
func (f Files) Open(path string) bool {
	outs, ok := f.desk.Open(path)
	f.Did(outs)
	return ok
}

// OpenText is Open for a text that is about to be edited. t is the file, not the view of HEAD
// that diff mode may show in its place, and nil when it holds no text.
func (f Files) OpenText(path string) (t *desk.Tab, ok bool) {
	if !f.Open(path) {
		return nil, false
	}
	if t = f.desk.CurTab(); !t.IsText() {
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
	if t := f.desk.CurText(); t != nil && at != nil {
		at(t)
	}
	f.stage.Focus(regions.FocusEditor)
	return true
}

// GoTo is Show from a place that Ctrl+O goes back to.
func (f Files) GoTo(path string, at func(t *desk.Tab)) bool {
	f.desk.MarkJump(f.desk.Cur())
	return f.Show(path, at)
}

// GoToTab is GoTo for a file that is open.
func (f Files) GoToTab(t *desk.Tab) {
	f.desk.MarkJump(f.desk.Cur())
	f.Did(f.desk.ShowHere(t))
	f.stage.Focus(regions.FocusEditor)
}

// GoToLine goes to line n, counted from 1, of t, where the cursor is.
func (f Files) GoToLine(t *desk.Tab, n int) {
	f.desk.MarkJump(t)
	if t.IsText() {
		t.Buf.GotoLine(n)
		f.desk.Follow()
	}
	f.stage.Focus(regions.FocusEditor)
}

// Jump goes back (dir -1) or forward (dir +1) in the positions jumped from. The cursor
// is in t, and hang is what hangs under the lines of a tab.
func (f Files) Jump(t *desk.Tab, dir int, hang func(t *desk.Tab) desk.Hang) {
	outs, ok := f.desk.Jump(t, dir, hang)
	f.Did(outs)
	if ok {
		f.stage.Focus(regions.FocusEditor)
	}
}

// ToPane moves the keys to the pane on side (0 = left, 1 = right).
func (f Files) ToPane(side int) {
	outs, ok := f.desk.FocusSide(side)
	f.Did(outs)
	if ok {
		f.stage.Focus(regions.FocusEditor)
	}
}

// ---- closing ----

// Close closes t, whatever is not saved.
func (f Files) Close(t *desk.Tab) { f.closed(f.desk.Close(t)) }

// CloseAllBut closes every tab but keep (nil keeps none), whatever is not saved.
func (f Files) CloseAllBut(keep *desk.Tab) { f.closed(f.desk.CloseAllBut(keep)) }

// closed follows the tabs of outs being closed: another file is shown, or none,
// and then the file tree has the keys.
func (f Files) closed(outs []desk.Outcome) {
	f.Did(outs)
	f.leftText()
	if !f.stage.Single && len(f.desk.All()) == 0 && f.stage.Regions.Focus() == regions.FocusEditor {
		f.stage.Focus(regions.FocusExplorer)
	}
}

// LeaveReadOnly ends insert mode when the text the cursor is in takes no edits:
// it may have become so while it was typed in (diff mode switched to HEAD, a tour
// began).
func (f Files) LeaveReadOnly() {
	t := f.desk.Side()
	if f.keys.Mode() == editkeys.Insert && (t.ReadOnlyShown() || t.IsText() && t.Buf.Locked) {
		f.leftText()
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
	f.desk.Follow()
}
