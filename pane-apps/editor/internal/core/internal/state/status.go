package state

import (
	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/core/internal/scene"
	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/core/internal/shape"
)

// StatusOf is the status line as it is now.
func (a *State) StatusOf() shape.Status {
	return scene.StatusLine{
		Texts: a.texts(), Keys: &a.editKeys, Lang: &a.lang, Trust: &a.trust, Pulls: &a.pulls, Line: &a.status,
		Focus: a.regions.Focus(), Asking: a.ask.Current() != nil, Mark: a.Agents().MarkHint(), Version: a.build().Version,
	}.Status()
}
