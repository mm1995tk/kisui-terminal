package state

import (
	"path/filepath"

	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/core/internal/event"
	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/core/internal/feature/excmd"
	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/core/internal/msg"
	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/dict"
)

// What a ":" command does to the files that are open.

// filesCommand carries out c.
func (a *State) filesCommand(c excmd.Files) []event.Effect {
	switch c.Do {
	case excmd.Save:
		if t := a.desk.CurText(); t != nil && c.Arg != "" {
			return a.saves().SaveTo(t, c.Arg)
		}
		return shown(a.saves().Save())
	case excmd.SaveAll:
		a.disk().SaveAll()
	case excmd.Open:
		if c.Arg == "" {
			return a.pal.Show(a.root, "") // for the person to pick one
		}
		p := c.Arg
		if !filepath.IsAbs(p) {
			p = filepath.Join(a.root, p)
		}
		a.files().GoTo(p, nil)
	case excmd.New:
		if c.Arg == "" {
			a.status.Fail(msg.Err(dict.Dict.ExNewFileUsage))
			return nil
		}
		return a.Tree().Did(a.explorer.CreateFile(c.Arg))
	case excmd.Close:
		return a.Closing().Close(c.Force)
	case excmd.CloseAll:
		return a.Closing().CloseAllBut(nil, c.Force)
	case excmd.CloseOthers:
		if t := a.desk.CurTab(); t != nil {
			return a.Closing().CloseAllBut(t, c.Force)
		}
	case excmd.Reload:
		a.saves().Reload()
	case excmd.CopyRel:
		return a.CurPath().CopyRel()
	case excmd.CopyAbs:
		a.CurPath().CopyAbs()
	}
	return nil
}
