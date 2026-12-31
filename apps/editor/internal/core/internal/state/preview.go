package state

import "github.com/mm1995tk/kisui-terminal/apps/editor/internal/core/internal/ops/previewing"

// Preview is the Markdown preview.
func (a *State) Preview() previewing.Preview {
	return previewing.NewPreview(
		a.desk.Previews(), a.settings.Config.Editor.MermaidCommand, a.previews(), &a.desk, &a.pulls, &a.editKeys,
		a.lang.Popups(), &a.status, a.out.ui, a.Copies(),
	)
}
