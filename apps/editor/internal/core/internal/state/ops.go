package state

import (
	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/core/internal/ops"
	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/core/internal/ops/configuring"
	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/core/internal/ops/editing"
	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/core/internal/ops/langserver"
	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/core/internal/ops/previewing"
	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/core/internal/ops/saving"
	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/core/internal/ops/searching"
)

// ops.go makes the operations of the packages under internal/core/internal/ops, each with the
// parts of the editor that it uses.

// Copies is what copies a text.
func (a *State) Copies() ops.Copies {
	return ops.NewCopies(&a.yanks, &a.editKeys, a.out.ui, &a.status, a.root)
}

// webPages is what opens web pages.
func (a *State) webPages() ops.WebPages {
	return ops.NewWebPages(a.out.ui, &a.status, a.Copies())
}

// Closing is what closes the tabs.
func (a *State) Closing() saving.Closing {
	return saving.NewClosing(&a.desk, a.files(), &a.ask, a.Leaving(), a.root, a.single)
}

// Leaving is what ends the program.
func (a *State) Leaving() saving.Leaving {
	return saving.NewLeaving(
		&a.desk, a.saves(), &a.ask, &a.link, &a.status, a.out.ui, a.embedded != nil,
	)
}

// HoverPointer is the pointer while the hover popup may be open.
func (a *State) HoverPointer() langserver.HoverPointer {
	return langserver.NewHoverPointer(a.lang.Popups().Hover(), a.hoverCopies(), a.webPages())
}

// Preview is the Markdown preview.
func (a *State) Preview() previewing.Preview {
	return previewing.NewPreview(
		a.desk.Previews(), a.settings.Config.Editor.MermaidCommand, a.previews(), &a.desk, &a.pulls, &a.editKeys,
		a.lang.Popups(), &a.status, a.out.ui, a.Copies(),
	)
}

// SearchWindow is the project search with the files it is about.
func (a *State) SearchWindow() searching.SearchWindow {
	return searching.NewSearchWindow(
		a.search, &a.desk, a.files(), &a.editKeys, a.edits(), &a.status, a.regions.Sizes(), a.root, a.single,
		a.settings.Config.Search,
	)
}

// Editing is the modal editing with the texts it acts on.
func (a *State) Editing() editing.Editing {
	return editing.NewEditing(
		&a.editKeys, &a.desk, a.texts(), &a.status, a.Copies(), &a.cmd, &a.lang, a.embedded, a.releases,
	)
}

// YankPicker is the list of the history of yanks.
func (a *State) YankPicker() editing.YankPicker {
	return editing.NewYankPicker(
		&a.yanks, a.Copies(), &a.editKeys, &a.desk, a.pal, &a.status, a.root,
	)
}

// folderTrust is the trust of the folder with what follows from the answers about it.
func (a *State) folderTrust() configuring.FolderTrust {
	return configuring.NewFolderTrust(
		&a.trust, a.configuration(), a.servers(), a.search, a.explorer, &a.desk, &a.pulls, &a.status, a.root,
	)
}

// themes is what changes the theme.
func (a *State) themes() configuring.Themes { return configuring.NewThemes(a.out.ui, &a.status, a.pal) }
