package core

import (
	"os"
	"path/filepath"
	"slices"
	"strings"

	"github.com/mm1995tk/shijimi-editor/core/internal/base/msg"
	"github.com/mm1995tk/shijimi-editor/core/internal/base/picture"
	"github.com/mm1995tk/shijimi-editor/core/internal/base/syntax"
)

// Cur is the tab shown in the focused pane, or nil when there is none: the
// tab, or its HEAD view while diff mode shows HEAD on the right (curTab is
// the tab itself).
func (a *Core) Cur() *Tab {
	t := a.shownTab(a.curTab())
	if a.onLeft && t.IsText() && t.Dv != nil && t.Dv.Left != nil {
		return t.Dv.Left // a key acts on the left side of diff mode (diffleft.go)
	}
	return t
}

// CurText is the current tab when it holds text, or nil.
func (a *Core) CurText() *Tab {
	if t := a.Cur(); t != nil && t.Kind() == TabText {
		return t
	}
	return nil
}

// addTab opens t as the last tab and shows it.
func (a *Core) addTab(t *Tab) {
	a.Tabs = append(a.Tabs, t)
	a.Active = len(a.Tabs) - 1
	a.Follow = true
	a.Helix.Mode = ModeNormal
}

// reveal selects path in the file tree, which single-file mode does not have.
func (a *Core) reveal(path string) {
	if !a.single {
		a.Explorer.Reveal(path)
	}
}

// maxOpenSize is the largest file (in bytes) the editor opens as text.
const maxOpenSize = 10 << 20

// OpenFile shows the file at path, opening a tab for it unless one is open. It
// reports whether the file is shown.
func (a *Core) OpenFile(path string) bool {
	abs, _ := filepath.Abs(path)
	for i, t := range a.Tabs {
		if t.Path() == abs {
			a.Active = i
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
		if kind := MediaKind(abs); kind != "" {
			if v, isV := a.port.(PaneOpener); isV {
				if ok, err := v.OpenMedia(kind, abs); ok {
					if err != nil {
						a.Status.Fail(err)
						return false
					}
					return true
				}
			}
		}
		if picture.Readable(abs) {
			a.addTab(NewImageTab(picture.Load(abs)))
			a.reveal(abs)
			return true
		}
		if !st.Mode().IsRegular() {
			a.Status.Fail(msg.Err("app.notregular", a.Rel(abs)))
			return false
		}
		if st.Size() > maxOpenSize {
			a.Status.Fail(msg.Err("app.toolarge", a.Rel(abs)))
			return false
		}
	}
	b, err := a.shared.buffers().Open(abs)
	if err != nil {
		a.Status.Fail(err)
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
func (a *Core) openTransient(path string) bool {
	abs, _ := filepath.Abs(path)
	for i, t := range a.Tabs {
		if t.Path() == abs {
			a.Active = i
			a.reveal(abs)
			return true
		}
	}
	old := slices.IndexFunc(a.Tabs, func(t *Tab) bool { return t.Transient })
	n := len(a.Tabs)
	if !a.OpenFile(abs) || len(a.Tabs) == n {
		return false
	}
	t := a.Tabs[a.Active]
	t.Transient = true
	if t.Kind() == TabText {
		t.transientVer = t.Buf.Version
	}
	if old >= 0 {
		a.dropTab(old)
		a.Tabs = slices.Insert(a.Tabs[:len(a.Tabs)-1], old, t)
		a.Active = old
	}
	return true
}

// KeepTransients turns transient tabs that have been edited into normal tabs.
func (a *Core) KeepTransients() {
	for _, t := range a.Tabs {
		if t.Kind() == TabText && t.Transient && t.Buf.Version != t.transientVer {
			t.Transient = false
		}
	}
}

// CloseTab closes the current tab; force closes it without asking about unsaved
// changes.
func (a *Core) CloseTab(force bool) []Effect {
	t := a.curTab()
	if t == nil {
		return nil
	}
	if !force && t.dirty() && !a.closing.tab {
		a.closing.tab = true
		a.closing.asked = true
		a.Status.Msg, a.Status.Err = msg.T("app.closeunsaved"), true
		return nil
	}
	a.closing.tab = false
	keep := a.Panes.Other
	a.dropTab(a.Active)
	switch {
	case a.Panes.Split && keep != nil:
		// the pane of the closed file goes, and the other file fills the area
		a.Panes.Split, a.Panes.Pane, a.Panes.Other, a.Panes.otherPrev = false, 0, nil, nil
		a.Active = a.tabIndex(keep)
	case a.Active >= len(a.Tabs):
		a.Active = len(a.Tabs) - 1
	}
	a.LspUI.Comp = nil
	a.Helix.Mode = ModeNormal
	if a.single {
		return a.Quit()
	}
	if len(a.Tabs) == 0 && a.Focus == FocusEditor {
		a.Focus = a.explorerFocus()
	}
	return nil
}

// CloseTabs closes every tab but keep (nil keeps none). When any tab to close
// has unsaved changes and force is off, nothing is closed.
func (a *Core) CloseTabs(keep *Tab, force bool) []Effect {
	if a.single {
		return nil
	}
	n := 0
	for _, t := range a.Tabs {
		if t != keep && t.dirty() {
			n++
		}
	}
	if !force && n > 0 {
		a.Status.Fail(msg.Err("app.closeunsavedn", n))
		return nil
	}
	for i, v := range slices.Backward(a.Tabs) {
		if v != keep {
			a.dropTab(i)
		}
	}
	a.Panes.Split, a.Panes.Pane, a.Panes.Other, a.Panes.otherPrev, a.Panes.Prev = false, 0, nil, nil, nil
	a.Active = max(a.tabIndex(keep), 0)
	a.seenTab = a.curTab()
	a.closing.tab = false
	a.LspUI.Comp = nil
	a.Helix.Mode = ModeNormal
	if len(a.Tabs) == 0 && a.Focus == FocusEditor {
		a.Focus = FocusExplorer
	}
	return nil
}

// dropTab removes tab i and releases what it holds; the caller fixes active.
func (a *Core) dropTab(i int) {
	t := a.Tabs[i]
	if t.Kind() == TabText && t.Lang != nil {
		a.detachLSP(t)
	}
	if t.Image() != nil {
		a.port.ImageClosed(t.Image().Id)
	}
	if t.Kind() == TabText {
		t.Buf.Release()
	}
	a.Tabs = append(a.Tabs[:i], a.Tabs[i+1:]...)
}

// SwitchLast shows the file shown before the current one (ga).
func (a *Core) SwitchLast() {
	i := slices.Index(a.Tabs, a.Panes.Prev)
	if a.Panes.Prev == nil || i < 0 || i == a.Active {
		a.Status.InfoText(msg.T("app.nolast"))
		return
	}
	a.pushJump()
	a.showInPane(i)
}

// TrackLast remembers the file that was current before the active one changed.
// A file that was closed in the meantime is not remembered.
func (a *Core) TrackLast() {
	cur := a.curTab()
	if cur != a.seenTab {
		if a.seenTab != nil && slices.Contains(a.Tabs, a.seenTab) {
			a.Panes.Prev = a.seenTab
		}
		a.seenTab = cur
	}
}

// MovePaths follows a rename of old to v on disk: the open text and image
// tabs on old, or on a file under old, move to the new path.
func (a *Core) MovePaths(old, v string) {
	for _, t := range a.Tabs {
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
