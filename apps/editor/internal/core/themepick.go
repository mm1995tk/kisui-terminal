package core

import (
	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/core/internal/base/msg"
	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/core/internal/base/theme"
)

// ActivateTheme makes t the theme core reads, and drops the caches of what was
// made with the old one. The UI calls it from its Port.SetPalette, which also
// rebuilds what it draws with.
func ActivateTheme(t *Theme) { theme.Activate(t) }

// setTheme switches the active theme by name.
func (a *Core) setTheme(name string) bool {
	t, ok := theme.Lookup(name)
	if !ok {
		return false
	}
	a.port.SetPalette(t)
	return true
}

// themePicker opens a list of the built-in themes.
func (a *Core) themePicker() []Effect {
	items := make([]PaletteItem, 0, len(theme.All))
	names := theme.Names()
	for _, n := range names {
		var d msg.Msg
		if n == theme.Current().Name {
			d = msg.T("theme.current")
		}
		items = append(items, PaletteItem{
			Label:  msg.S(n),
			Detail: d,
			About:  nil,
		})
	}
	return a.Pal.Pick(msg.T("theme.title"), items, func(i int) []Effect {
		a.setTheme(names[i])
		a.Status.Info("ex.themeis", theme.Current().Name)
		return nil
	})
}
