package state

import (
	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/core/internal/desk"
	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/core/internal/feature/ask"
	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/core/internal/msg"
	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/core/internal/stage"
	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/core/internal/system/paths"
	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/dict"
)

// Closing closes the tabs, so that nothing that is not saved is lost without the person
// agreeing to it.
type Closing struct {
	Desk    *desk.State
	Files   stage.Files
	Ask     *ask.State[func() []Effect]
	Leaving Leaving // single-file mode ends with its file
	Root    string  // the folder that a path is told from
	Single  bool    // single-file mode
}

// Closing is what closes the tabs.
func (a *State) Closing() Closing {
	return Closing{Desk: &a.desk, Files: a.files(), Ask: &a.ask, Leaving: a.Leaving(), Root: a.root, Single: a.single}
}

// Close closes the current tab, asking first when it has unsaved changes;
// force closes it without asking.
func (c Closing) Close(force bool) []Effect {
	t := c.Desk.CurTab()
	if t == nil {
		return nil
	}
	if force || !t.Dirty() {
		return c.closeTab(t)
	}
	c.Ask.Open(Question{
		Prompt: msg.T1(dict.Dict.CloseUnsaved, paths.RelTo(c.Root, t.Path())),
		Yes:    msg.T(dict.Dict.ConfirmClose),
		No:     msg.T(dict.Dict.ConfirmEdit),
		OnYes:  func() []Effect { return c.closeTab(t) },
		OnNo:   nothing,

		Discards: true,
	})
	return nil
}

// closeTab closes t, whatever is not saved. t may be gone, or not be shown, by
// the time the question of Close is answered.
func (c Closing) closeTab(t *desk.Tab) []Effect {
	if !c.Desk.Has(t) {
		return nil
	}
	c.Files.Close(t)
	if c.Single {
		return c.Leaving.Quit()
	}
	return nil
}

// CloseAllBut closes every tab but keep (nil keeps none). When any tab to close
// has unsaved changes and force is off, nothing is closed.
func (c Closing) CloseAllBut(keep *desk.Tab, force bool) []Effect {
	if c.Single {
		return nil
	}
	if n := c.Desk.Unsaved(keep); !force && n > 0 {
		c.Leaving.refuse(msg.T1(dict.Dict.CloseUnsavedMany, n))
		return nil
	}
	c.Files.CloseAllBut(keep)
	return nil
}
