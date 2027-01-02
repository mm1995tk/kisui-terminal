package state

import (
	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/core/internal/event"
	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/core/internal/feature/excmd"
	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/core/internal/ops/configuring"
)

// settingsCommand carries out the ":" command c, which is about the settings.
func (a *State) settingsCommand(c excmd.Settings) []event.Effect {
	switch c.Do {
	case excmd.Trust:
		return a.comparing().PullDid(a.folderTrust().Command())
	case excmd.ReloadConfig:
		a.configuration().Reload()
	case excmd.Theme:
		return a.themes().Choose(c.Arg)
	}
	return nil
}

// configuration is what reads the settings again.
func (a *State) configuration() configuring.Configuration {
	return configuring.NewConfiguration(
		&a.settings, a.build().Config, a.root, a.single, &a.trust, &a.status, a.out.ui, &a.lang, a.explorer,
		&a.editKeys,
	)
}
