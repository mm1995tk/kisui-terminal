package state

import (
	"path/filepath"

	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/core/internal/desk"
	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/core/internal/feature/excmd"
	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/core/internal/feature/regions"
	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/core/internal/msg"
	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/dict"
)

// What a ":" command does to the files that are open.

// filesCommand carries out c.
func (a *State) filesCommand(c excmd.Files) []Effect {
	switch c.Do {
	case excmd.Save:
		if t := a.desk.CurText(); t != nil && c.Arg != "" {
			return a.saveTo(t, c.Arg)
		}
		return shown(a.save())
	case excmd.SaveAll:
		a.saveAll()
	case excmd.Open:
		return a.openNamed(c.Arg)
	case excmd.New:
		if c.Arg == "" {
			a.status.Fail(msg.Err(dict.Dict.ExNewFileUsage))
			return nil
		}
		return a.explored(a.explorer.CreateFile(c.Arg))
	case excmd.Close:
		return a.CloseTab(c.Force)
	case excmd.CloseAll:
		return a.CloseTabs(nil, c.Force)
	case excmd.CloseOthers:
		if t := a.desk.CurTab(); t != nil {
			return a.CloseTabs(t, c.Force)
		}
	case excmd.Reload:
		a.reloadFile()
	case excmd.CopyRel:
		return a.CopyActivePath()
	case excmd.CopyAbs:
		a.copyPath(a.activePath(), true)
	}
	return nil
}

// openNamed opens the file at p, from the folder of the editor on, or lets the person
// pick one when p is "".
func (a *State) openNamed(p string) []Effect {
	if p == "" {
		return a.pal.Show(a.root, "")
	}
	if !filepath.IsAbs(p) {
		p = filepath.Join(a.root, p)
	}
	a.desk.MarkJump(a.desk.Cur())
	if !a.OpenFile(p) {
		return nil
	}
	return a.SetFocus(regions.FocusEditor)
}

// reloadFile reads the current file from the disk again, whatever is not saved.
func (a *State) reloadFile() {
	t := a.desk.CurTab()
	if t == nil || t.Kind() != desk.TabText || t.Buf.Path == "" {
		return
	}
	if err := t.Reload(); err != nil {
		a.status.Fail(err)
		return
	}
	a.status.Info(msg.T(dict.Dict.ExReloaded))
}
