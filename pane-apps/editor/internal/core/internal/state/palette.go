package state

import (
	"path/filepath"

	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/core/internal/desk"
	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/core/internal/event"
	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/core/internal/feature/palette"
)

// paletteDid does what the outcomes of the palette ask of the editor.
func (a *State) paletteDid(outcomes []palette.Outcome) []event.Effect {
	var effs []event.Effect
	for _, o := range outcomes {
		switch o := o.(type) {
		case palette.Picked:
			if y := a.pal.Yanks(); y != nil {
				effs = append(effs, a.edited(a.YankPicker().Picked(y.All()[o.Index], o.Key))...)
			} else {
				effs = append(effs, a.pal.Picked(o.Index)...)
			}
		case palette.Answered:
			effs = append(effs, a.pal.Answered(o.Text)...)
		case palette.Open:
			files := a.files()
			files.GoTo(filepath.Join(a.root, o.File), func(t *desk.Tab) { files.PutAt(t, o.Line, o.Col) })
		case palette.Run:
			effs = append(effs, a.operate(a.settings.Commands[o.Index].Cmd, a.settings.Commands[o.Index].Ex)...)
		case palette.Line:
			effs = append(effs, a.ExecCommand(o.Text)...)
		case palette.Typed:
			effs = append(effs, a.language().PopupsDid(a.lang.Popups().Symbols().Typed())...)
		}
	}
	return effs
}
