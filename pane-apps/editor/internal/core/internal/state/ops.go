package state

import (
	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/core/internal/ops"
	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/core/internal/ops/arranging"
	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/core/internal/ops/configuring"
	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/core/internal/ops/editing"
	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/core/internal/ops/embedding"
	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/core/internal/ops/finding"
	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/core/internal/ops/langserver"
	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/core/internal/ops/pasting"
	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/core/internal/ops/pointing"
	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/core/internal/ops/previewing"
	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/core/internal/ops/saving"
	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/core/internal/ops/searching"
	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/core/internal/route"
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

// Preview is the Markdown preview of the current file.
func (a *State) Preview() previewing.Preview {
	return previewing.NewPreview(&a.desk, &a.editKeys, a.lang.Popups(), &a.status)
}

// PreviewMedia is the images and the diagrams of the Markdown previews.
func (a *State) PreviewMedia() previewing.Media {
	return previewing.NewMedia(
		a.desk.Previews(), a.settings.Config.Editor.MermaidCommand, &a.desk, &a.pulls, a.out.ui.ImageClosed,
	)
}

// PreviewText is the text that the Markdown previews show.
func (a *State) PreviewText() previewing.Text {
	return previewing.NewText(a.desk.Previews(), a.previews(), &a.desk, a.Copies(), &a.status, a.out.ui)
}

// SearchWindow is the project search with the files it is about.
func (a *State) SearchWindow() searching.SearchWindow {
	return searching.NewSearchWindow(
		a.search, &a.desk, a.files(), &a.editKeys, a.edits(), &a.status, a.root, a.single,
		a.settings.Config.Search,
	)
}

// SearchView is how the window of the project search is drawn.
func (a *State) SearchView() searching.SearchView {
	return searching.NewSearchView(a.search, &a.desk, a.regions.Sizes(), a.root)
}

// Editing is the modal editing with the texts it acts on.
func (a *State) Editing() editing.Editing {
	return editing.NewEditing(
		&a.editKeys, &a.desk, a.texts(), &a.status, a.Copies(), &a.cmd, &a.lang, a.releases,
	)
}

// change is the changes to a text that the keys of the modal editing do not make.
func (a *State) change() editing.Change { return editing.NewChange(&a.desk, a.embedded) }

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

// Pasting is what pastes.
func (a *State) Pasting() pasting.Pasting {
	return pasting.NewPasting(&a.desk, &a.editKeys, &a.status, a.out.ui, &a.clip)
}

// FindBox is the find box with the text it searches.
func (a *State) FindBox() finding.FindBox {
	return finding.NewFindBox(&a.find, &a.desk, &a.editKeys, a.stage(), &a.status, a.texts())
}

// TextPointer is the pointer over the text of the pane with the focus.
func (a *State) TextPointer() pointing.TextPointer {
	return pointing.NewTextPointer(
		&a.desk, a.texts(), &a.editKeys, a.stage(), a.DiffSides(), &a.pulls, &a.lang,
		a.settings.Config.Editor.MouseHover, a.route().Taker() != route.TakerNone,
	)
}

// PopupPointer is the pointer while popups may be open.
func (a *State) PopupPointer() pointing.PopupPointer {
	return pointing.NewPopupPointer(a.lang.Popups(), a.pulls.Review(), a.FindBox().Leave, a.pal, a.search, &a.trust)
}

// SideBar is the side bar.
func (a *State) SideBar() pointing.SideBar {
	return pointing.NewSideBar(&a.regions, a.desk.Diff(), a.explorer)
}

// SidePointer is what a press on the side bar does.
func (a *State) SidePointer() pointing.SidePointer {
	return pointing.NewSidePointer(a.SideBar(), a.Tree().Did, a.comparing().DiffDid, a.stage())
}

// Scroll is the scrolls of the panes.
func (a *State) Scroll() pointing.Scroll { return pointing.NewScroll(&a.desk, a.texts()) }

// Regions is how the screen is divided.
func (a *State) Regions() arranging.Regions {
	return arranging.NewRegions(&a.regions, &a.desk, a.lang.Popups(), &a.status, a.out.ui)
}

// TwoPanes is what moves the cursor between the panes and the sides of the diff.
func (a *State) TwoPanes() arranging.TwoPanes {
	return arranging.NewTwoPanes(
		&a.desk, a.files(), a.stage(), a.DiffSides(), a.pal, a.root, a.regions.Sizes().EditorCols,
	)
}

// BufferPicker is the list of the open tabs.
func (a *State) BufferPicker() arranging.BufferPicker {
	return arranging.NewBufferPicker(&a.desk, a.files(), a.pal, a.root)
}

// CurPath is what copies the path of the current file.
func (a *State) CurPath() ops.CurPath { return ops.NewCurPath(&a.desk, a.Copies(), &a.copied) }

// Field is the editor as a field. Only a State that NewField made is one.
func (a *State) Field() embedding.Field {
	return embedding.NewField(
		a.embedded, a.out.app, &a.desk, a.files(), &a.editKeys, &a.lang, a.completions(),
		a.route().Taker() != route.TakerNone,
	)
}
