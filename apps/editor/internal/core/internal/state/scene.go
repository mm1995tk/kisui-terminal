package state

import (
	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/core/internal/feature/regions"
	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/core/internal/scene"
)

// scene.go gives each part of the screen (package scene) what it is drawn from, as it is at
// the moment it is asked for.

// texts is where things are in the texts that the panes show.
func (a *State) texts() scene.Texts {
	return scene.Texts{Desk: &a.desk, Link: &a.link, Sizes: a.regions.Sizes()}
}

// previews is the Markdown previews.
func (a *State) previews() scene.Previews {
	return scene.Previews{Kept: a.desk.Previews(), Command: a.settings.cfg.Editor.MermaidCommand}
}

// Panes is the panes of the editor. A UI that draws or measures a part of one asks it, its
// Texts and its Previews.
func (a *State) Panes() scene.Panes {
	return scene.Panes{
		Texts: a.texts(), Previews: a.previews(), Keys: &a.editKeys, Lang: &a.lang, Pulls: &a.pulls, Find: &a.find, Set: &a.settings.cfg.Editor,
		Root: a.root, Single: a.single, Copied: a.copied.path, Relative: a.lineFlip.relative(a.settings.cfg.Editor.LineNumber), Typing: a.cmd.IsOpen(),
	}
}

// side is the side bar.
func (a *State) side() scene.Side {
	return scene.Side{
		Desk: &a.desk, Tree: a.explorer, Pulls: &a.pulls, Link: &a.link, Root: a.root, TreeRows: a.SideBar().treeH(),
		OnTree: a.focusIn(regions.FocusExplorer), OnChanges: a.focusIn(regions.FocusChanges),
	}
}

// languagePopups is the popups of the language servers.
func (a *State) languagePopups() scene.Language {
	return scene.Language{Texts: a.texts(), Lang: &a.lang, Field: a.embedded != nil, Icons: a.settings.cfg.Editor.FileIcons}
}

// reviewPopups is the popups of the review.
func (a *State) reviewPopups() scene.Review {
	return scene.Review{Texts: a.texts(), Previews: a.previews(), Review: a.pulls.Review()}
}

// Images is the images that the parts of the screen name.
func (a *State) Images() scene.Images { return scene.Images{Desk: &a.desk} }
