package state

import (
	"errors"
	"fmt"
	"strings"

	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/core/internal/color/theme"
	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/core/internal/external/prhost"
	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/core/internal/feature/editkeys"
	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/core/internal/feature/excmd"
	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/core/internal/feature/explorer"
	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/core/internal/feature/palette"
	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/core/internal/feature/statusline"
	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/core/internal/feature/trust"
	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/core/internal/flow/language"
	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/core/internal/msg"
	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/core/internal/settings"
	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/dict"
)

// settingsCommand carries out the ":" command c, which is about the settings.
func (a *State) settingsCommand(c excmd.Settings) []Effect {
	switch c.Do {
	case excmd.Trust:
		return a.comparing().pullDid(a.folderTrust().command())
	case excmd.ReloadConfig:
		a.configuration().reload()
	case excmd.Theme:
		return a.themes().choose(c.Arg)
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
	Build  settings.Options // where the settings are, as the UI said
	Root   string           // the folder, which may have settings of its own
	Single bool             // single-file mode
	Trust  *trust.State     // whether the project's settings may be read
	Status *statusline.State

	// The parts of the editor that have settings.
	UI   DisplayPort
	Lang *language.State
	Tree *explorer.Tree
	Keys *editkeys.State
}

// configuration is what reads the settings again.
func (a *State) configuration() Configuration {
	return Configuration{
		InUse: &a.settings, Build: a.build().Config, Root: a.root, Single: a.single, Trust: &a.trust, Status: &a.status,
		UI: a.out.ui, Lang: &a.lang, Tree: a.explorer, Keys: &a.editKeys,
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
	status := c.Status
	c.Trust.RestrictIfNeeded(c.Root, c.Single)
	cfg, err := settings.Load(c.Root, c.options())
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
	c.Lang.Configure(cfg)
	c.Tree.UseIcons(cfg.Editor.FileIcons)
	// No theme (or an unknown one) falls back to the default theme, as at startup.
	if name := cfg.Editor.Theme; name == "" || !setTheme(c.UI, name) {
		setTheme(c.UI, theme.Default().Name)
		if name != "" {
			status.Fail(msg.Err1(dict.Dict.ExUnknownThemeDefault, name))
			return
		}
	}
	status.Info(msg.T1(dict.Dict.ExConfigReloaded, strings.Join(cfg.Sources, ", ")))
	status.WarnConfig(cfg.Warnings)
	bindKeys(c.Keys, status, cfg.Keys)
}
