package state

import (
	"os"
	"path/filepath"
	"slices"
	"strings"

	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/core/internal/color/syntax"
	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/core/internal/feature/regions"
	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/core/internal/msg"
	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/core/internal/screen/picture"
	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/dict"
)

// Cur is the tab shown in the focused pane, or nil when there is none: the
// tab, or its HEAD view while diff mode shows HEAD on the right (curTab is
// the tab itself). In a diff it is the file whichever side the cursor is on;
// sideTab is the side the cursor is on (diffleft.go).
func (a *State) Cur() *Tab {
	return a.shownTab(a.curTab())
}

// CurText is the current tab when it holds text, or nil.
func (a *State) CurText() *Tab {
	if t := a.Cur(); t != nil && t.Kind() == TabText {
		return t
	}
	return nil
}

// addTab opens t as the last tab and shows it.
func (a *State) addTab(t *Tab) {
	a.tabs.Add(t)
	a.follow = true
	a.editKeys.BackToNormal()
}

// reveal selects path in the file tree, which single-file mode does not have.
func (a *State) reveal(path string) {
	if !a.single {
		a.explorer.Reveal(path)
	}
}

// maxOpenSize is the largest file (in bytes) the editor opens as text.
const maxOpenSize = 10 << 20

// OpenFile shows the file at path, opening a tab for it unless one is open. It
// reports whether the file is shown.
func (a *State) OpenFile(path string) bool {
	abs, _ := filepath.Abs(path)
	for _, t := range a.tabs.All() {
		if t.Path() == abs {
			a.tabs.Show(t)
			t.Transient = false
			a.reveal(abs)
			return true
		}
	}
	if st, err := os.Stat(abs); err == nil {
		if st.IsDir() {
			a.reveal(abs)
			return false
		}
		if picture.Readable(abs) {
			a.addTab(NewImageTab(picture.Load(abs)))
			a.reveal(abs)
			return true
		}
		if !st.Mode().IsRegular() {
			a.status.Fail(msg.Err1(dict.Dict.NotRegular, a.Rel(abs)))
			return false
		}
		if st.Size() > maxOpenSize {
			a.status.Fail(msg.Err1(dict.Dict.FileTooLarge, a.Rel(abs)))
			return false
		}
	}
	b, err := a.shared.buffers().Open(abs)
	if err != nil {
		a.status.Fail(err)
		return false
	}
	t := NewTab(b)
	a.addTab(t)
	a.attachLSP(t)
	a.reveal(abs)
	return true
}

// openTransient opens path as the transient tab, which takes the place of the
// previous transient tab. A file already open is just shown as it is.
func (a *State) openTransient(path string) bool {
	abs, _ := filepath.Abs(path)
	for _, t := range a.tabs.All() {
		if t.Path() == abs {
			a.tabs.Show(t)
			a.reveal(abs)
			return true
		}
	}
	old := slices.IndexFunc(a.tabs.All(), func(t *Tab) bool { return t.Transient })
	n := len(a.tabs.All())
	if !a.OpenFile(abs) || len(a.tabs.All()) == n {
		return false
	}
	t := a.curTab()
	t.Transient = true
	if t.Kind() == TabText {
		t.transientVer = t.Buf.Version
	}
	if old >= 0 {
		was := a.tabs.All()[old]
		a.release(was)
		a.tabs.Replace(was, t)
	}
	return true
}

// KeepTransients turns transient tabs that have been edited into normal tabs.
func (a *State) KeepTransients() {
	for _, t := range a.tabs.All() {
		if t.Kind() == TabText && t.Transient && t.Buf.Version != t.transientVer {
			t.Transient = false
		}
	}
}

// CloseTab closes the current tab, asking first when it has unsaved changes;
// force closes it without asking.
func (a *State) CloseTab(force bool) []Effect {
	t := a.curTab()
	if t == nil {
		return nil
	}
	if force || !t.dirty() {
		return a.closeTab(t)
	}
	a.ask.Open(Question{
		Prompt: msg.T1(dict.Dict.CloseUnsaved, a.Rel(t.Path())),
		Yes:    msg.T(dict.Dict.ConfirmClose),
		No:     msg.T(dict.Dict.ConfirmEdit),
		OnYes:  func() []Effect { return a.closeTab(t) },
		OnNo:   nothing,

		Discards: true,
	})
	return nil
}

// closeTab closes t, whatever is not saved. t may be gone, or not be shown, by
// the time the question of CloseTab is answered.
func (a *State) closeTab(t *Tab) []Effect {
	if !a.tabs.Has(t) {
		return nil
	}
	a.release(t)
	a.tabs.Close(t)
	a.CloseCompletion()
	a.editKeys.BackToNormal()
	if a.single {
		return a.Quit()
	}
	if len(a.tabs.All()) == 0 && a.regions.Focus() == regions.FocusEditor {
		a.SetFocus(regions.FocusExplorer)
	}
	return nil
}

// CloseTabs closes every tab but keep (nil keeps none). When any tab to close
// has unsaved changes and force is off, nothing is closed.
func (a *State) CloseTabs(keep *Tab, force bool) []Effect {
	if a.single {
		return nil
	}
	n := 0
	for _, t := range a.tabs.All() {
		if t != keep && t.dirty() {
			n++
		}
	}
	if !force && n > 0 {
		a.refuse(msg.T1(dict.Dict.CloseUnsavedMany, n))
		return nil
	}
	for _, t := range a.tabs.CloseAllBut(keep) {
		a.release(t)
	}
	a.CloseCompletion()
	a.editKeys.BackToNormal()
	if len(a.tabs.All()) == 0 && a.regions.Focus() == regions.FocusEditor {
		a.SetFocus(regions.FocusExplorer)
	}
	return nil
}

// release lets go of what t, which is being closed, holds.
func (a *State) release(t *Tab) {
	if t.Kind() == TabText && t.Lang != nil {
		a.detachLSP(t)
	}
	if t.Image() != nil {
		a.out.ui.ImageClosed(t.Image().Id)
	}
	if t.Kind() == TabText {
		t.Buf.Release()
	}
}

// SwitchLast shows the file shown before the current one (ga). The cursor was in
// t.
func (a *State) SwitchLast(t *Tab) {
	last := a.tabs.Last()
	if last == nil {
		a.status.Info(msg.T(dict.Dict.NoLast))
		return
	}
	a.pushJumpIn(t)
	a.showInPane(last)
}

// MovePaths follows a rename of old to v on disk: the open text and image
// tabs on old, or on a file under old, move to the new path.
func (a *State) MovePaths(old, v string) {
	for _, t := range a.tabs.All() {
		switch {
		case t.Kind() == TabText && t.Buf.Path == old:
			t.Buf.SetPath(v)
			t.Hl = syntax.NewHighlighter(v)
		case t.Kind() == TabText && strings.HasPrefix(t.Buf.Path, old+string(filepath.Separator)):
			t.Buf.SetPath(v + t.Buf.Path[len(old):])
		case t.Kind() == TabImage && t.Image().Path == old:
			t.Image().Path = v
		}
	}
}
