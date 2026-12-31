package state

import (
	"errors"
	"fmt"
	"strings"

	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/core/internal/color/theme"
	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/core/internal/event"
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
func (a *State) settingsCommand(c excmd.Settings) []event.Effect {
	switch c.Do {
	case excmd.Trust:
		return a.comparing().PullDid(a.folderTrust().command())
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
	inUse  *inUse           // the settings that reading them again replaces
	build  settings.Options // where the settings are, as the UI said
	root   string           // the folder, which may have settings of its own
	single bool             // single-file mode
	trust  *trust.State     // whether the project's settings may be read
	status *statusline.State

	// The parts of the editor that have settings.
	ui   event.DisplayPort
	lang *language.State
	tree *explorer.Tree
	keys *editkeys.State
}

// configuration is what reads the settings again.
func (a *State) configuration() Configuration {
	return Configuration{
		inUse: &a.settings, build: a.build().Config, root: a.root, single: a.single, trust: &a.trust, status: &a.status,
		ui: a.out.ui, lang: &a.lang, tree: a.explorer, keys: &a.editKeys,
	}
}

// options are the options the settings of the folder are read with: in
// restricted mode, without the project's.
func (c Configuration) options() settings.Options {
	o := c.build
	o.NoProject = c.trust.Restricted()
	return o
}

// reload reads the settings again. Unlike at startup the editor is running: when
// they cannot be read it keeps those it has and says what is wrong.
func (c Configuration) reload() {
	status := c.status
	c.trust.RestrictIfNeeded(c.root, c.single)
	cfg, err := settings.Load(c.root, c.options())
	if err != nil {
		if ce, ok := errors.AsType[*settings.Error](err); ok {
			status.Fail(msg.ErrOf(msg.T1[fmt.Stringer](dict.Dict.ConfigErrorReload, ce.Summary())))
		} else {
			status.Fail(err)
		}
		return
	}
	c.inUse.cfg = cfg
	prhost.UseSettings(cfg, c.build)
	c.ui.ConfigRead(cfg)
	c.inUse.commands = palette.Commands()
	c.lang.Configure(cfg)
	c.tree.UseIcons(cfg.Editor.FileIcons)
	// No theme (or an unknown one) falls back to the default theme, as at startup.
	if name := cfg.Editor.Theme; name == "" || !setTheme(c.ui, name) {
		setTheme(c.ui, theme.Default().Name)
		if name != "" {
			status.Fail(msg.Err1(dict.Dict.ExUnknownThemeDefault, name))
			return
		}
	}
	status.Info(msg.T1(dict.Dict.ExConfigReloaded, strings.Join(cfg.Sources, ", ")))
	status.WarnConfig(cfg.Warnings)
	bindKeys(c.keys, status, cfg.Keys)
}
