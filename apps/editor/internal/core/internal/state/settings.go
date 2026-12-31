package state

import (
	"errors"
	"fmt"
	"strings"

	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/core/internal/color/theme"
	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/core/internal/external/prhost"
	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/core/internal/feature/excmd"
	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/core/internal/feature/palette"
	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/core/internal/feature/trust"
	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/core/internal/msg"
	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/core/internal/settings"
	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/core/internal/stage"
	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/dict"
)

// settingsCommand carries out the ":" command c, which is about the settings.
func (a *State) settingsCommand(c excmd.Settings) []Effect {
	switch c.Do {
	case excmd.Trust:
		return a.folderTrust().command()
	case excmd.ReloadConfig:
		a.configuration().reload()
	case excmd.Theme:
		return a.configuration().Themes.choose(c.Arg)
	}
	return nil
}

// inUse is the settings the editor runs with, and what is made from them. Whoever follows
// the settings while they can be read again keeps a pointer to it, not to the settings.
type inUse struct {
	cfg      *settings.Config
	commands []palette.Command // of the palette, in the language of the settings
}

// Configuration reads the settings again while the editor runs, and tells the parts that
// follow them.
type Configuration struct {
	InUse  *inUse           // the settings that reading them again replaces
	Files  stage.Files      // the folder, and the parts of the editor that have settings
	Trust  *trust.State     // whether the project's settings may be read
	Build  settings.Options // where the settings are, as the UI said
	UI     DisplayPort      // has settings of its own
	Themes Themes

	Editing Editing // binds the keys of the settings that were read, as at startup
}

// configuration is what reads the settings again.
func (a *State) configuration() Configuration {
	return Configuration{
		InUse:   &a.settings,
		Files:   a.files(),
		Trust:   &a.trust,
		Build:   a.build().Config,
		UI:      a.out.ui,
		Themes:  Themes{UI: a.out.ui, Status: &a.status, Palette: a.pal},
		Editing: a.Editing(),
	}
}

// options are the options the settings of the folder are read with: in
// restricted mode, without the project's.
func (c Configuration) options() settings.Options {
	o := c.Build
	o.NoProject = c.Trust.Restricted()
	return o
}

// reload reads the settings again. Unlike at startup the editor is running: when
// they cannot be read it keeps those it has and says what is wrong.
func (c Configuration) reload() {
	status := c.Files.Status
	c.Trust.RestrictIfNeeded(c.Files.Root, c.Files.Stage.Single)
	cfg, err := settings.Load(c.Files.Root, c.options())
	if err != nil {
		if ce, ok := errors.AsType[*settings.Error](err); ok {
			status.Fail(msg.ErrOf(msg.T1[fmt.Stringer](dict.Dict.ConfigErrorReload, ce.Summary())))
		} else {
			status.Fail(err)
		}
		return
	}
	c.InUse.cfg = cfg
	prhost.UseSettings(cfg, c.Build)
	c.UI.ConfigRead(cfg)
	c.InUse.commands = palette.Commands()
	c.Files.Lang.Configure(cfg)
	c.Files.Tree.UseIcons(cfg.Editor.FileIcons)
	// No theme (or an unknown one) falls back to the default theme, as at startup.
	if name := cfg.Editor.Theme; name == "" || !c.Themes.set(name) {
		c.Themes.set(theme.Default().Name)
		if name != "" {
			status.Fail(msg.Err1(dict.Dict.ExUnknownThemeDefault, name))
			return
		}
	}
	status.Info(msg.T1(dict.Dict.ExConfigReloaded, strings.Join(cfg.Sources, ", ")))
	status.WarnConfig(cfg.Warnings)
	c.Editing.bind(cfg.Keys)
}
