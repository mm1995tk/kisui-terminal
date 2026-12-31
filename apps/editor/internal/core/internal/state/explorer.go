package state

import (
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
			outs, _ := a.desk.OpenTransient(o.Path)
			a.deskDid(outs)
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
			a.desk.Move(o.From, o.To)
			effs = append(effs, a.explored(a.explorer.ShowRenamed(o))...)
		case explorer.CopyPath:
			a.copyPath(o.Path, o.Abs)
		case explorer.Next:
			switch {
			case a.desk.Diff().On():
				effs = append(effs, a.SetFocus(regions.FocusChanges)...)
			case len(a.desk.All()) > 0:
				effs = append(effs, a.SetFocus(regions.FocusEditor)...)
			}
		case explorer.Leave:
			if len(a.desk.All()) > 0 {
				effs = append(effs, a.SetFocus(regions.FocusEditor)...)
			}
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

// HandleExplorerKey handles a key press while the file tree has the focus.
func (a *State) HandleExplorerKey(in keys.Key) []Effect {
	key := in.String()
	if a.editKeys.InSpaceTree() {
		return a.spaceKey(key)
	}
	effs, _ := a.areaKey(regions.AreaTree, key)
	return effs
}

// treeOperations is the operations on the file tree.
var treeOperations = operations{
	"focus_file_tree": (*State).focusTree,
	"tree_refresh":    quiet(func(a *State) { a.explorer.Refresh() }),
	"tree_new_file":   func(a *State) []Effect { return a.explored(a.explorer.NewFileHere()) },
	"tree_new_folder": func(a *State) []Effect { return a.explored(a.explorer.NewFolderHere()) },
	"tree_rename":     func(a *State) []Effect { return a.explored(a.explorer.Rename()) },
	"tree_delete":     func(a *State) []Effect { return a.explored(a.explorer.Delete()) },
}

// focusTree goes to the file tree, on the file being edited, also after its cursor went
// elsewhere.
func (a *State) focusTree() []Effect {
	a.stage().ShowSide(true)
	if t := a.desk.Cur(); t != nil && t.Path() != "" {
		a.reveal(t.Path())
	}
	return a.SetFocus(regions.FocusExplorer)
}
