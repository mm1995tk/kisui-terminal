package configuring

import (
	"errors"
	"fmt"
	"strings"

	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/core/internal/color/theme"
	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/core/internal/event"
	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/core/internal/external/prhost"
	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/core/internal/feature/editkeys"
	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/core/internal/feature/explorer"
	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/core/internal/feature/palette"
	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/core/internal/feature/spacemenu"
	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/core/internal/feature/statusline"
	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/core/internal/feature/trust"
	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/core/internal/flow/language"
	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/core/internal/msg"
	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/core/internal/settings"
	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/dict"
)

// BindKeys builds the keymap of keys from the configuration k and reports problems in the
// status line.
func BindKeys(keys *editkeys.State, status *statusline.State, k settings.Keys) {
	w := keys.Bind(k, spacemenu.IsCommand)
	if len(w) == 0 {
		return
	}
	m := w[0]
	if len(w) > 1 {
		m = m.Add(msg.T1(dict.Dict.ConfigMoreKeys, len(w)-1))
	}
	status.Fail(msg.ErrOf(m))
}

// InUse is the settings the editor runs with, and what is made from them. Whoever follows
// the settings while they can be read again keeps a pointer to it, not to the settings.
type InUse struct {
	Config   *settings.Config
	Commands []palette.Command // of the palette, in the language of the settings
}

// Configuration reads the settings again while the editor runs, and tells the parts that
// follow them.
type Configuration struct {
	inUse  *InUse           // the settings that reading them again replaces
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

// NewConfiguration is what reads the settings again.
func NewConfiguration(
	inUse *InUse, build settings.Options, root string, single bool, trust *trust.State, status *statusline.State,
	ui event.DisplayPort, lang *language.State, tree *explorer.Tree, keys *editkeys.State,
) Configuration {
	return Configuration{
		inUse: inUse, build: build, root: root, single: single, trust: trust, status: status, ui: ui,
		lang: lang, tree: tree, keys: keys,
	}
}

// options are the options the settings of the folder are read with: in
// restricted mode, without the project's.
func (c Configuration) options() settings.Options {
	o := c.build
	o.NoProject = c.trust.Restricted()
	return o
}

// Reload reads the settings again. Unlike at startup the editor is running: when
// they cannot be read it keeps those it has and says what is wrong.
func (c Configuration) Reload() {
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
	c.inUse.Config = cfg
	prhost.UseSettings(cfg, c.build)
	c.ui.ConfigRead(cfg)
	c.inUse.Commands = palette.Commands()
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
	BindKeys(c.keys, status, cfg.Keys)
}
