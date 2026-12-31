package state

import (
	"strings"

	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/core/internal/color/theme"
	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/core/internal/event"
	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/core/internal/feature/palette"
	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/core/internal/feature/statusline"
	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/core/internal/msg"
	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/core/internal/ops"
	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/dict"
)

// ActivateTheme makes t the theme core reads, and drops the caches of what was
// made with the old one. The UI calls it from its Port.SetPalette, which also
// rebuilds what it draws with.
func ActivateTheme(t *theme.Theme) { theme.Activate(t) }

// Themes changes the theme while the editor runs.
type Themes struct {
	ui      event.DisplayPort
	status  *statusline.State
	palette *ops.Palette // the list to pick from
}

// themes is what changes the theme.
func (a *State) themes() Themes { return Themes{ui: a.out.ui, status: &a.status, palette: a.pal} }

// setTheme has ui draw with the theme called name. It reports whether there is one.
func setTheme(ui event.DisplayPort, name string) bool {
	t, ok := theme.Lookup(name)
	if !ok {
		return false
	}
	ui.SetPalette(t)
	return true
}

// choose changes to the theme called name, or says that there is none. Without a name the
// person picks one.
func (x Themes) choose(name string) []event.Effect {
	if name == "" {
		return x.pick()
	}
	if !setTheme(x.ui, name) {
		x.status.Fail(msg.Err2(dict.Dict.ExUnknownTheme, name, strings.Join(theme.Names(), ", ")))
		return nil
	}
	x.status.Info(msg.T1(dict.Dict.ExThemeIs, theme.Current().Name))
	return nil
}

// pick opens a list of the built-in themes.
func (x Themes) pick() []event.Effect {
	items := make([]palette.Item, 0, len(theme.All))
	names := theme.Names()
	for _, n := range names {
		var d msg.Msg
		if n == theme.Current().Name {
			d = msg.T(dict.Dict.ThemeCurrent)
		}
		items = append(items, palette.Item{
			Label:  msg.S(n),
			Detail: d,
			About:  nil,
		})
	}
	return x.palette.Pick(msg.T(dict.Dict.ThemeTitle), items, func(i int) []event.Effect {
		setTheme(x.ui, names[i])
		x.status.Info(msg.T1(dict.Dict.ExThemeIs, theme.Current().Name))
		return nil
	})
}
