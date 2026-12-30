package state

import (
	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/core/internal/color/theme"
	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/core/internal/feature/explorer"
	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/core/internal/feature/regions"
	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/core/internal/keys"
)

// The file tree (internal/core/internal/feature/explorer) in the editor: what the editor
// does about what happened in it.

// explored does what the outcomes of the file tree ask of the editor.
func (a *State) explored(outcomes []explorer.Outcome) []Effect {
	var effs []Effect
	for _, o := range outcomes {
		switch o := o.(type) {
		case explorer.Open:
			if a.OpenFile(o.Path) {
				effs = append(effs, a.SetFocus(regions.FocusEditor)...)
			} else {
				effs = append(effs, a.explored(a.explorer.NotOpened(o))...)
			}
		case explorer.Peek:
			a.openTransient(o.Path)
		case explorer.Focus:
			effs = append(effs, a.SetFocus(regions.FocusExplorer)...)
		case explorer.Ask:
			effs = append(effs, a.pal.Ask(o.Question, o.Initial, func(v string) []Effect {
				return a.explored(a.explorer.Answered(o, v))
			})...)
		case explorer.Confirm:
			a.ask.Open(Question{
				Prompt: o.Question,
				Yes:    o.Yes,
				No:     o.No,
				OnYes:  func() []Effect { return a.explored(a.explorer.Confirmed(o)) },
				OnNo:   nothing,

				Discards: false, // deleting a file is not about what is unsaved: held until then, it would bring the file back
			})
		case explorer.Renamed:
			a.MovePaths(o.From, o.To)
			effs = append(effs, a.explored(a.explorer.ShowRenamed(o))...)
		case explorer.Notice:
			a.status.Say(o.Msg, o.Bad)
		}
	}
	return effs
}

// newFile asks for a name and creates the file in the root.
func (a *State) newFile() []Effect {
	if a.single {
		return nil
	}
	return a.explored(a.explorer.NewFileAtRoot())
}

// IconFor is the icon of a node of the tree in the active theme.
func IconFor(n *explorer.Node) explorer.Icon { return explorer.IconFor(n, theme.Current().Icons) }

// HandleExplorerKey handles a key press while the file tree has the focus.
func (a *State) HandleExplorerKey(in keys.Key) []Effect {
	key := in.String()
	if a.editKeys.InSpaceTree() {
		return a.spaceKey(key)
	}
	effs, _ := a.areaKey(regions.AreaTree, key)
	return effs
}
