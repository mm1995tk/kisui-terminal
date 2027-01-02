package saving

import (
	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/core/internal/desk"
	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/core/internal/event"
	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/core/internal/feature/ask"
	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/core/internal/msg"
	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/core/internal/ops"
	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/core/internal/stage"
	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/core/internal/system/paths"
	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/dict"
)

// Closing closes the tabs, so that nothing that is not saved is lost without the person
// agreeing to it.
type Closing struct {
	desk    *desk.State
	files   stage.Files
	ask     *ask.State[func() []event.Effect]
	leaving Leaving // single-file mode ends with its file
	root    string  // the folder that a path is told from
	single  bool    // single-file mode
}

// NewClosing is what closes the tabs.
func NewClosing(
	desk *desk.State, files stage.Files, ask *ask.State[func() []event.Effect], leaving Leaving, root string,
	single bool,
) Closing {
	return Closing{desk: desk, files: files, ask: ask, leaving: leaving, root: root, single: single}
}

// Close closes the current tab, asking first when it has unsaved changes;
// force closes it without asking.
func (c Closing) Close(force bool) []event.Effect {
	t := c.desk.CurTab()
	if t == nil {
		return nil
	}
	if force || !t.Dirty() {
		return c.closeTab(t)
	}
	c.ask.Open(ops.Question{
		Prompt: msg.T1(dict.Dict.CloseUnsaved, paths.RelTo(c.root, t.Path())),
		Yes:    msg.T(dict.Dict.ConfirmClose),
		No:     msg.T(dict.Dict.ConfirmEdit),
		OnYes:  func() []event.Effect { return c.closeTab(t) },
		OnNo:   ops.Nothing,

		Discards: true,
	})
	return nil
}

// closeTab closes t, whatever is not saved. t may be gone, or not be shown, by
// the time the question of Close is answered.
func (c Closing) closeTab(t *desk.Tab) []event.Effect {
	if !c.desk.Has(t) {
		return nil
	}
	c.files.Close(t)
	if c.single {
		return c.leaving.Quit()
	}
	return nil
}

// CloseAllBut closes every tab but keep (nil keeps none). When any tab to close
// has unsaved changes and force is off, nothing is closed.
func (c Closing) CloseAllBut(keep *desk.Tab, force bool) []event.Effect {
	if c.single {
		return nil
	}
	if n := c.desk.Unsaved(keep); !force && n > 0 {
		c.leaving.refuse(msg.T1(dict.Dict.CloseUnsavedMany, n))
		return nil
	}
	c.files.CloseAllBut(keep)
	return nil
}
