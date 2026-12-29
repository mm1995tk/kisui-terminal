package editor

import (
	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/core/internal/base/keys"
	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/core/internal/base/theme"
	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/core/internal/feature/explorer"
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
				effs = append(effs, a.SetFocus(FocusEditor)...)
			} else {
				effs = append(effs, a.explored(a.Explorer.NotOpened(o))...)
			}
		case explorer.Peek:
			a.openTransient(o.Path)
		case explorer.Focus:
			effs = append(effs, a.SetFocus(FocusExplorer)...)
		case explorer.Ask:
			effs = append(effs, a.Pal.Ask(o.Question, o.Initial, func(v string) []Effect {
				return a.explored(a.Explorer.Answered(o, v))
			})...)
		case explorer.Confirm:
			yesNo := YesNo{
				Prompt: o.Question,
				Yes:    o.Yes,
				No:     o.No,
				yes:    func() []Effect { return a.explored(a.Explorer.Confirmed(o)) },
				no:     nothing,

				discards: false, // deleting a file is not about what is unsaved: held until then, it would bring the file back
			}
			a.Confirm = &yesNo
		case explorer.Renamed:
			a.MovePaths(o.From, o.To)
			effs = append(effs, a.explored(a.Explorer.ShowRenamed(o))...)
		case explorer.Notice:
			a.Status.Msg, a.Status.Err = o.Msg, o.Bad
		}
	}
	return effs
}

// newFile asks for a name and creates the file in the root.
func (a *State) newFile() []Effect {
	if a.single {
		return nil
	}
	return a.explored(a.Explorer.NewFileAtRoot())
}

// IconFor is the icon of a node of the tree in the active theme.
func IconFor(n *explorer.Node) explorer.Icon { return explorer.IconFor(n, theme.Current().Icons) }

// HandleExplorerKey handles a key press while the file tree has the focus.
func (a *State) HandleExplorerKey(in keys.Key) []Effect {
	key := in.String()
	if a.EditKeys.InSpaceTree() {
		return a.spaceKey(key)
	}
	effs, _ := a.areaKey(AreaTree, key)
	return effs
}
