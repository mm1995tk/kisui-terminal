package state

import (
	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/core/internal/desk"
	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/core/internal/feature/ask"
	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/core/internal/feature/explorer"
	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/core/internal/feature/regions"
	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/core/internal/feature/statusline"
	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/core/internal/keys"
	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/core/internal/stage"
)

// FileTree is the file tree (internal/core/internal/feature/explorer) in the editor: what
// is done with its nodes, and what the editor does about what happened in it.
type FileTree struct {
	Tree   *explorer.Tree
	Desk   *desk.State
	Files  stage.Files
	Stage  stage.Stage
	Ask    *ask.State[func() []Effect]
	Pal    *Palette
	Term   TerminalPort
	Copy   Copies // copies the names and the paths of the nodes
	Status *statusline.State
	Root   string
}

// Tree is the file tree.
func (a *State) Tree() FileTree {
	return FileTree{
		Tree: a.explorer, Desk: &a.desk, Files: a.files(), Stage: a.stage(), Ask: &a.ask, Pal: a.pal, Term: a.out.ui, Copy: a.Copies(),
		Status: &a.status, Root: a.root,
	}
}

// did does what the outcomes of the file tree ask of the editor.
func (t FileTree) did(outcomes []explorer.Outcome) []Effect {
	var effs []Effect
	desk, tree := t.Desk, t.Tree
	for _, o := range outcomes {
		switch o := o.(type) {
		case explorer.Open:
			if !t.Files.Show(o.Path, nil) {
				effs = append(effs, t.did(tree.NotOpened(o))...)
			}
		case explorer.Peek:
			outs, _ := desk.OpenTransient(o.Path)
			t.Files.Did(outs)
		case explorer.Focus:
			t.Stage.Focus(regions.FocusExplorer)
		case explorer.Ask:
			effs = append(effs, t.Pal.Ask(o.Question, o.Initial, func(v string) []Effect {
				return t.did(tree.Answered(o, v))
			})...)
		case explorer.Confirm:
			t.Ask.Open(Question{
				Prompt: o.Question,
				Yes:    o.Yes,
				No:     o.No,
				OnYes:  func() []Effect { return t.did(tree.Confirmed(o)) },
				OnNo:   nothing,

				Discards: false, // deleting a file is not about what is unsaved: held until then, it would bring the file back
			})
		case explorer.Renamed:
			desk.Move(o.From, o.To)
			effs = append(effs, t.did(tree.ShowRenamed(o))...)
		case explorer.CopyPath:
			t.Copy.Path(o.Path, o.Abs)
		case explorer.Next:
			switch {
			case desk.Diff().On():
				t.Stage.Focus(regions.FocusChanges)
			case len(desk.All()) > 0:
				t.Stage.Focus(regions.FocusEditor)
			}
		case explorer.Leave:
			if len(desk.All()) > 0 {
				t.Stage.Focus(regions.FocusEditor)
			}
		case explorer.Notice:
			t.Status.Say(o.Msg, o.Bad)
		}
	}
	return effs
}

// newFile asks for a name and creates the file in the root.
func (t FileTree) newFile() []Effect {
	if t.Stage.Single {
		return nil
	}
	return t.did(t.Tree.NewFileAtRoot())
}

// focus goes to the file tree, on the file being edited, also after its cursor went
// elsewhere.
func (t FileTree) focus() {
	t.Stage.ShowSide(true)
	if cur := t.Desk.Cur(); cur != nil && cur.Path() != "" {
		t.Files.Reveal(cur.Path())
	}
	t.Stage.Focus(regions.FocusExplorer)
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
	"focus_file_tree": quiet(func(a *State) { a.Tree().focus() }),
	"tree_refresh":    quiet(func(a *State) { a.explorer.Refresh() }),
	"tree_new_file":   func(a *State) []Effect { return a.Tree().did(a.explorer.NewFileHere()) },
	"tree_new_folder": func(a *State) []Effect { return a.Tree().did(a.explorer.NewFolderHere()) },
	"tree_rename":     func(a *State) []Effect { return a.Tree().did(a.explorer.Rename()) },
	"tree_delete":     func(a *State) []Effect { return a.Tree().did(a.explorer.Delete()) },
}
