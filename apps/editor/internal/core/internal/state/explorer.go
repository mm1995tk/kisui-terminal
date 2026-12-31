package state

import (
	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/core/internal/desk"
	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/core/internal/event"
	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/core/internal/feature/ask"
	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/core/internal/feature/explorer"
	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/core/internal/feature/regions"
	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/core/internal/feature/statusline"
	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/core/internal/keys"
	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/core/internal/ops"
	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/core/internal/stage"
)

// FileTree is the file tree (internal/core/internal/feature/explorer) in the editor: what
// is done with its nodes, and what the editor does about what happened in it.
type FileTree struct {
	tree   *explorer.Tree
	desk   *desk.State
	files  stage.Files
	stage  stage.Stage
	ask    *ask.State[func() []event.Effect]
	pal    *ops.Palette
	term   event.TerminalPort
	copy   ops.Copies // copies the names and the paths of the nodes
	status *statusline.State
	root   string
}

// Tree is the file tree.
func (a *State) Tree() FileTree {
	return FileTree{
		tree: a.explorer, desk: &a.desk, files: a.files(), stage: a.stage(), ask: &a.ask, pal: a.pal, term: a.out.ui, copy: a.Copies(),
		status: &a.status, root: a.root,
	}
}

// did does what the outcomes of the file tree ask of the editor.
func (t FileTree) did(outcomes []explorer.Outcome) []event.Effect {
	var effs []event.Effect
	desk, tree := t.desk, t.tree
	for _, o := range outcomes {
		switch o := o.(type) {
		case explorer.Open:
			if !t.files.Show(o.Path, nil) {
				effs = append(effs, t.did(tree.NotOpened(o))...)
			}
		case explorer.Peek:
			outs, _ := desk.OpenTransient(o.Path)
			t.files.Did(outs)
		case explorer.Focus:
			t.stage.Focus(regions.FocusExplorer)
		case explorer.Ask:
			effs = append(effs, t.pal.Ask(o.Question, o.Initial, func(v string) []event.Effect {
				return t.did(tree.Answered(o, v))
			})...)
		case explorer.Confirm:
			t.ask.Open(ops.Question{
				Prompt: o.Question,
				Yes:    o.Yes,
				No:     o.No,
				OnYes:  func() []event.Effect { return t.did(tree.Confirmed(o)) },
				OnNo:   ops.Nothing,

				Discards: false, // deleting a file is not about what is unsaved: held until then, it would bring the file back
			})
		case explorer.Renamed:
			desk.Move(o.From, o.To)
			effs = append(effs, t.did(tree.ShowRenamed(o))...)
		case explorer.CopyPath:
			t.copy.Path(o.Path, o.Abs)
		case explorer.Next:
			switch {
			case desk.Diff().On():
				t.stage.Focus(regions.FocusChanges)
			case len(desk.All()) > 0:
				t.stage.Focus(regions.FocusEditor)
			}
		case explorer.Leave:
			if len(desk.All()) > 0 {
				t.stage.Focus(regions.FocusEditor)
			}
		case explorer.Notice:
			t.status.Say(o.Msg, o.Bad)
		}
	}
	return effs
}

// newFile asks for a name and creates the file in the root.
func (t FileTree) newFile() []event.Effect {
	if t.stage.Single {
		return nil
	}
	return t.did(t.tree.NewFileAtRoot())
}

// focus goes to the file tree, on the file being edited, also after its cursor went
// elsewhere.
func (t FileTree) focus() {
	t.stage.ShowSide(true)
	if cur := t.desk.Cur(); cur != nil && cur.Path() != "" {
		t.files.Reveal(cur.Path())
	}
	t.stage.Focus(regions.FocusExplorer)
}

// HandleExplorerKey handles a key press while the file tree has the focus.
func (a *State) HandleExplorerKey(in keys.Key) []event.Effect {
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
	"tree_new_file":   func(a *State) []event.Effect { return a.Tree().did(a.explorer.NewFileHere()) },
	"tree_new_folder": func(a *State) []event.Effect { return a.Tree().did(a.explorer.NewFolderHere()) },
	"tree_rename":     func(a *State) []event.Effect { return a.Tree().did(a.explorer.Rename()) },
	"tree_delete":     func(a *State) []event.Effect { return a.Tree().did(a.explorer.Delete()) },
}
