package state

import (
	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/core/internal/color/theme"
	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/core/internal/ops/configuring"
)

// ActivateTheme makes t the theme core reads, and drops the caches of what was
// made with the old one. The UI calls it from its Port.SetPalette, which also
// rebuilds what it draws with.
func ActivateTheme(t *theme.Theme) { theme.Activate(t) }

// themes is what changes the theme.
func (a *State) themes() configuring.Themes { return configuring.NewThemes(a.out.ui, &a.status, a.pal) }
