package state

import (
	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/core/internal/feature/regions"
	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/core/internal/ops"
	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/core/internal/scene"
)

// scene.go gives each part of the screen (package scene) what it is drawn from, as it is at
// the moment it is asked for.

// texts is where things are in the texts that the panes show.
func (a *State) texts() scene.Texts {
	return scene.NewTexts(&a.desk, &a.link, a.regions.Sizes())
}

// previews is the Markdown previews.
func (a *State) previews() scene.Previews {
	return scene.NewPreviews(a.desk.Previews(), a.settings.Config.Editor.MermaidCommand)
}

// Panes is the panes of the editor. A UI that draws or measures a part of one asks it, its
// Texts and its Previews.
func (a *State) Panes() scene.Panes {
	return scene.NewPanes(a.texts(), a.previews(), scene.PaneParts{
		Keys: &a.editKeys, Lang: &a.lang, Pulls: &a.pulls, Find: &a.find, Set: &a.settings.Config.Editor,
		Root: a.root, Single: a.single, Copied: a.copied.Path(), Relative: a.lineFlip.relative(a.settings.Config.Editor.LineNumber), Typing: a.cmd.IsOpen(),
	})
}

// side is the side bar.
func (a *State) side() scene.Side {
	return scene.Side{
		Desk: &a.desk, Tree: a.explorer, Pulls: &a.pulls, Link: &a.link, Root: a.root, TreeRows: a.SideBar().TreeH(),
		OnTree: a.focusIn(regions.FocusExplorer), OnChanges: a.focusIn(regions.FocusChanges),
	}
}

// languagePopups is the popups of the language servers.
func (a *State) languagePopups() scene.Language {
	return scene.Language{Texts: a.texts(), Lang: &a.lang, Field: a.embedded != nil, Icons: a.settings.Config.Editor.FileIcons}
}

// reviewPopups is the popups of the review.
func (a *State) reviewPopups() scene.Review {
	return scene.Review{Texts: a.texts(), Previews: a.previews(), Review: a.pulls.Review()}
}

// Images is the images that the parts of the screen name.
func (a *State) Images() scene.Images { return scene.NewImages(&a.desk) }

// Caret is where the keys are on the screen now.
func (a *State) Caret() scene.Caret {
	return scene.Caret{
		Taker: a.route().Taker(), Regions: &a.regions, Side: a.side(), Search: a.search, Palette: &a.pal.State,
		PaletteW: ops.PaletteWidth(a.regions.Sizes()), Review: a.pulls.Review(), Line: &a.cmd, Find: &a.find,
	}
}

// textKeys is what the keys that act on the text can do.
func (a *State) textKeys() scene.TextKeys {
	return scene.TextKeys{
		Desk: &a.desk, Keys: &a.editKeys, Focus: a.regions.Focus(), Taker: a.route().Taker(), CtrlHeld: a.ctrlHeld,
		Field: a.embedded != nil,
	}
}
