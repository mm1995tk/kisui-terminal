package state

import (
	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/core/internal/color/style"
	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/core/internal/desk"
	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/core/internal/feature/regions"
	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/core/internal/scene"
	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/core/internal/screen/frame"
	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/core/internal/screen/view"
	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/core/internal/shape"
	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/core/internal/text/buffer"
)

// scene.go gives each part of the screen (package scene) what it is drawn from, as it is at
// the moment it is asked for.

// texts is where things are in the texts that the panes show.
func (a *State) texts() scene.Texts {
	return scene.Texts{Desk: &a.desk, Link: &a.link, Sizes: a.regions.Sizes()}
}

// previews is the Markdown previews.
func (a *State) previews() scene.Previews {
	return scene.Previews{Kept: a.desk.Previews(), Command: a.cfg.Editor.MermaidCommand}
}

// panes is the panes of the editor.
func (a *State) panes() scene.Panes {
	return scene.Panes{
		Texts: a.texts(), Previews: a.previews(), Keys: &a.editKeys, Lang: &a.lang, Pulls: &a.pulls, Find: &a.find, Set: &a.cfg.Editor,
		Root: a.root, Single: a.single, Copied: a.copied.path, Relative: a.relativeLineNumbers(), Typing: a.cmd.IsOpen(),
	}
}

// side is the side bar.
func (a *State) side() scene.Side {
	return scene.Side{
		Desk: &a.desk, Tree: a.explorer, Pulls: &a.pulls, Link: &a.link, Root: a.root, TreeRows: a.explorerH(),
		OnTree: a.focusIn(regions.FocusExplorer), OnChanges: a.focusIn(regions.FocusChanges),
	}
}

// languagePopups is the popups of the language servers.
func (a *State) languagePopups() scene.Language {
	return scene.Language{Texts: a.texts(), Lang: &a.lang, Field: a.isField(), Icons: a.cfg.Editor.FileIcons}
}

// reviewPopups is the popups of the review.
func (a *State) reviewPopups() scene.Review {
	return scene.Review{Texts: a.texts(), Previews: a.previews(), Review: a.pulls.Review()}
}

// PaneView is what the pane of t shows in the room r. current says whether it is the pane
// the editor is in.
func (a *State) PaneView(t *desk.Tab, r frame.PaneRoom, current bool) view.View {
	return a.panes().Pane(t, r, current, current && a.focusIn(regions.FocusEditor))
}

// TitleOf is the title row of the pane showing t, nil when no file is open.
func (a *State) TitleOf(t *desk.Tab) *shape.Title { return a.panes().Title(t) }

// BuildPreviewPane is the pane of the Markdown preview of t, w columns wide and h rows high.
func (a *State) BuildPreviewPane(t *desk.Tab, w, h int) shape.Pane { return a.previews().Pane(t, w, h) }

// PreviewSelCols is the columns [from, to) of row of the preview of t, w columns wide, that
// are drawn selected; from == to when none are.
func (a *State) PreviewSelCols(t *desk.Tab, w, row int, l style.Line) (from, to int) {
	return a.previews().SelCols(t, w, row, l)
}

// DiffOf is the diff view that t shows, nil when it shows none. DiffFor brings it up to date.
func (a *State) DiffOf(t *desk.Tab) *desk.DiffView { return a.texts().DiffOf(t) }

// CursorAt is where the cursor is in the texts that the pane of t shows.
func (a *State) CursorAt(t *desk.Tab) view.AtText { return a.texts().Cursor(t) }

// PlaceOf is where the character at p is in the text of t, or when base is set,
// where the character at p of the base is in the text beside it.
func (a *State) PlaceOf(t *desk.Tab, base bool, p buffer.Pos) view.AtText {
	if base {
		return a.texts().AtBase(t, p)
	}
	return a.texts().At(t, p)
}
