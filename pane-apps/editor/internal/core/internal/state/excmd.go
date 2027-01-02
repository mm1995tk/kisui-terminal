package state

import (
	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/core/internal/event"
	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/core/internal/feature/excmd"
	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/core/internal/feature/gitdiff"
	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/core/internal/msg"
	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/dict"
)

// The ":" commands (internal/core/internal/feature/excmd) in the editor: what each does.

// ExecCommand runs a Helix-style ":" command, written as line without the ":".
func (a *State) ExecCommand(line string) []event.Effect {
	if line == "" {
		return nil
	}
	return a.exec(excmd.Parse(line))
}

// exec runs the ":" command w: the part of the editor that it is about carries it out.
func (a *State) exec(w excmd.Written) []event.Effect {
	if a.embedded != nil { // a field has none: they are for files
		return nil
	}
	if a.single && w.Folder {
		a.status.Fail(msg.Err1(dict.Dict.ExNoSubst, w.Name))
		return nil
	}
	switch c := w.What.(type) {
	case excmd.Unknown:
		a.status.Fail(msg.Err1(dict.Dict.ExUnknownCmd, w.Name))
	case excmd.GoTo:
		a.files().GoToLine(a.desk.Cur(), c.Line)
	case excmd.Files:
		return a.filesCommand(c)
	case excmd.Leave:
		return a.Leaving().Command(c)
	case excmd.Language:
		return a.language().Command(c.Do)
	case excmd.Diff:
		return a.comparing().DiffDid(a.desk.Diff().Command(c.Arg))
	case excmd.PullRequest:
		if n, ok := c.Number(); ok {
			return a.comparing().DiffDid(a.desk.Diff().Compare(n, gitdiff.RightWork))
		}
		return a.comparing().DiffDid(a.desk.Diff().AskPR())
	case excmd.Search:
		return a.SearchWindow().OpenArgs(c.Arg, c.Replace)
	case excmd.Layout:
		return a.layoutCommand(c)
	case excmd.Settings:
		return a.settingsCommand(c)
	}
	return nil
}
