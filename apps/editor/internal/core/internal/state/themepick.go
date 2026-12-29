package state

import (
	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/core/internal/base/msg"
	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/core/internal/base/theme"
	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/core/internal/feature/palette"
	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/dict"
)

// ActivateTheme makes t the theme core reads, and drops the caches of what was
// made with the old one. The UI calls it from its Port.SetPalette, which also
// rebuilds what it draws with.
func ActivateTheme(t *theme.Theme) { theme.Activate(t) }

// setTheme switches the active theme by name.
func (a *State) setTheme(name string) bool {
	t, ok := theme.Lookup(name)
	if !ok {
		return false
	}
	a.out.ui.SetPalette(t)
	return true
}

// themePicker opens a list of the built-in themes.
func (a *State) themePicker() []Effect {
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
	return a.pal.Pick(msg.T(dict.Dict.ThemeTitle), items, func(i int) []Effect {
		a.setTheme(names[i])
		a.status.Info(msg.T1(dict.Dict.ExThemeIs, theme.Current().Name))
		return nil
	})
}
