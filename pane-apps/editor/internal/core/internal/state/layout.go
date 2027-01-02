package state

import (
	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/core/internal/event"
	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/core/internal/feature/excmd"
	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/core/internal/feature/regions"
)

// layoutOperations is the operations on the regions of the screen.
var layoutOperations = operations{
	"toggle_sidebar": quiet(func(a *State) { a.stage().ToggleSide() }),
	"resize_window":  func(a *State) []event.Effect { return a.Regions().StartResize() },
	"reset_sizes":    quiet(func(a *State) { a.Regions().ResetSizes() }),
}

// layoutCommand carries out the ":" command c, which is about the regions of the screen.
func (a *State) layoutCommand(c excmd.Layout) []event.Effect {
	switch c.Do {
	case excmd.Shell:
		a.stage().Run(c.Arg)
	case excmd.Preview:
		return a.Preview().Toggle()
	case excmd.Split:
		return a.TwoPanes().Split()
	case excmd.Unsplit:
		a.files().Did(a.desk.Unsplit(true))
	case excmd.Tree:
		a.stage().ToSide(regions.FocusExplorer)
	}
	return nil
}
