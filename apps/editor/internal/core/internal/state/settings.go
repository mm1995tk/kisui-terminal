package state

import (
	"errors"
	"fmt"
	"strings"

	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/core/internal/color/theme"
	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/core/internal/external/prhost"
	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/core/internal/feature/excmd"
	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/core/internal/feature/palette"
	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/core/internal/msg"
	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/core/internal/settings"
	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/dict"
)

// The settings in the editor: what a ":" command does to them, and what reading them again
// changes.

// settingsCommand carries out c.
func (a *State) settingsCommand(c excmd.Settings) []Effect {
	switch c.Do {
	case excmd.Trust:
		return a.trustCommand()
	case excmd.ReloadConfig:
		a.reloadConfig()
	case excmd.Theme:
		if c.Arg == "" {
			return a.themePicker()
		}
		a.takeTheme(c.Arg)
	}
	return nil
}

// takeTheme changes to the theme called name, or says that there is none.
func (a *State) takeTheme(name string) {
	if !a.setTheme(name) {
		a.status.Fail(msg.Err2(dict.Dict.ExUnknownTheme, name, strings.Join(theme.Names(), ", ")))
		return
	}
	a.status.Info(msg.T1(dict.Dict.ExThemeIs, theme.Current().Name))
}

// reloadConfig reads the settings again. Unlike at startup the editor is running: when
// they cannot be read it keeps those it has and says what is wrong.
func (a *State) reloadConfig() {
	a.trust.RestrictIfNeeded(a.root, a.single)
	cfg, err := settings.Load(a.root, a.configOptions())
	if err != nil {
		if ce, ok := errors.AsType[*settings.Error](err); ok {
			a.status.Fail(msg.ErrOf(msg.T1[fmt.Stringer](dict.Dict.ConfigErrorReload, ce.Summary())))
		} else {
			a.status.Fail(err)
		}
		return
	}
	a.cfg = cfg
	prhost.UseSettings(cfg, a.build().Config)
	a.out.ui.ConfigRead(a.cfg)
	a.commands = palette.Commands()
	a.lang.Configure(a.cfg)
	a.explorer.UseIcons(a.cfg.Editor.FileIcons)
	// No theme (or an unknown one) falls back to the default theme, as at startup.
	if name := a.cfg.Editor.Theme; name == "" || !a.setTheme(name) {
		a.setTheme(theme.Default().Name)
		if name != "" {
			a.status.Fail(msg.Err1(dict.Dict.ExUnknownThemeDefault, name))
			return
		}
	}
	a.status.Info(msg.T1(dict.Dict.ExConfigReloaded, strings.Join(a.cfg.Sources, ", ")))
	a.status.WarnConfig(a.cfg.Warnings)
	a.Editing().bind(a.cfg.Keys)
}
