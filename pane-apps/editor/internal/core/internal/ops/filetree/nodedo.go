package filetree

import (
	"slices"
	"strings"
	"unicode"
	"unicode/utf8"

	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/core/internal/event"
	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/core/internal/feature/explorer"
	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/core/internal/feature/regions"
	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/core/internal/msg"
	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/core/internal/screen/cells"
	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/core/internal/shape"
	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/dict"
)

// NodeAct is something to do with a node of the file tree besides opening it: an
// item of the menu that a UI opens on the node.
type NodeAct string

// The acts on a node.
const (
	NodeCopyName NodeAct = "copyName"
	NodeCopyRel  NodeAct = "copyRel" // the path from the root
	NodeCopyAbs  NodeAct = "copyAbs"
	NodeNewFile  NodeAct = "newFile" // in the folder, or beside the file
	NodeNewDir   NodeAct = "newDir"
	NodeRename   NodeAct = "rename"
	NodeDelete   NodeAct = "delete"
	NodeCd       NodeAct = "cd" // take the terminal to the folder
)

// Do does act with the node id (view.Node.ID) of the file tree, which it
// selects. The menu opened on row i of all the nodes; the tree may have changed
// since, and a node that is not there any more is only told of. The tree gets the
// keys, and what must be asked is asked as for its keys.
func (t FileTree) Do(i int, id string, act NodeAct) []event.Effect {
	e, status := t.tree, t.status
	is := func(n *explorer.Node) bool { return shape.NodeID(t.root, n) == id }
	if i < 0 || i >= len(e.Flat()) || !is(e.Flat()[i]) {
		i = slices.IndexFunc(e.Flat(), is)
	}
	if i < 0 {
		status.Fail(msg.Err1(dict.Dict.TreeNodeGone, cells.Visible(id)))
		return nil
	}
	e.SelectRow(i)
	n := e.Flat()[i]
	t.stage.Focus(regions.FocusExplorer)
	switch act {
	case NodeCopyName:
		t.copy.Text(n.Name)
		status.Info(msg.T1(dict.Dict.PathCopied, n.Name))
	case NodeCopyRel:
		t.copy.Path(n.Path, false)
	case NodeCopyAbs:
		t.copy.Path(n.Path, true)
	case NodeNewFile:
		return t.Did(e.NewFileHere())
	case NodeNewDir:
		return t.Did(e.NewFolderHere())
	case NodeRename:
		return t.Did(e.Rename())
	case NodeDelete:
		return t.Did(e.Delete())
	case NodeCd:
		if !n.IsDir() {
			break
		}
		if !typable(n.Path) {
			status.Fail(msg.Err1(dict.Dict.TermCDControl, cells.Visible(n.Name)))
			break
		}
		status.Clear() // why the last one was refused; what refuses this one comes back
		t.term.TermCd(n.Path)
	}
	return nil
}

// typable reports whether path can be typed into a shell: a control character edits
// the line there, also inside quotes, so that a folder could be named to run
// anything.
func typable(path string) bool {
	return utf8.ValidString(path) && !strings.ContainsFunc(path, unicode.IsControl)
}
