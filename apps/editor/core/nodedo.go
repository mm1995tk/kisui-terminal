package core

import (
	"path/filepath"
	"slices"
	"strings"
	"unicode"
	"unicode/utf8"

	"github.com/mm1995tk/kisui-terminal/apps/editor/core/internal/base/cells"
	"github.com/mm1995tk/kisui-terminal/apps/editor/core/internal/base/msg"
	"github.com/mm1995tk/kisui-terminal/apps/editor/core/internal/feature/explorer"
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

// nodeID is which node of the file tree n is (view.Node.ID): its path from the
// root, as JSON gives it back (it is made for every node of a frame).
func (a *Core) nodeID(n *explorer.Node) string {
	p := strings.TrimPrefix(n.Path, a.Root+string(filepath.Separator))
	if !utf8.ValidString(p) {
		p = string([]rune(p))
	}
	return p
}

// DoNode does act with the node id (view.Node.ID) of the file tree, which it
// selects. The menu opened on row i of all the nodes; the tree may have changed
// since, and a node that is not there any more is only told of. The tree gets the
// keys, and what must be asked is asked as for its keys.
func (a *Core) DoNode(i int, id string, act NodeAct) []Effect {
	e := a.Explorer
	is := func(n *explorer.Node) bool { return a.nodeID(n) == id }
	if i < 0 || i >= len(e.Flat) || !is(e.Flat[i]) {
		i = slices.IndexFunc(e.Flat, is)
	}
	if i < 0 {
		a.Status.Fail(msg.Err("app.nodegone", cells.Visible(id)))
		return nil
	}
	e.Sel = i
	n := e.Flat[i]
	effs := a.SetFocus(FocusExplorer)
	switch act {
	case NodeCopyName:
		a.CopyText(n.Name)
		a.Status.Info("app.pathcopied", n.Name)
	case NodeCopyRel:
		a.copyPath(n.Path, false)
	case NodeCopyAbs:
		a.copyPath(n.Path, true)
	case NodeNewFile:
		effs = append(effs, a.explored(e.NewFileHere())...)
	case NodeNewDir:
		effs = append(effs, a.explored(e.NewFolderHere())...)
	case NodeRename:
		effs = append(effs, a.explored(e.Rename())...)
	case NodeDelete:
		effs = append(effs, a.explored(e.Delete())...)
	case NodeCd:
		if !n.IsDir() {
			break
		}
		if !typable(n.Path) {
			a.Status.Fail(msg.Err("app.cdcontrol", cells.Visible(n.Name)))
			break
		}
		a.port.TermRun("cd " + shellQuote(n.Path))
	}
	return effs
}

// typable reports whether path can be typed into a shell: a control character edits
// the line there, also inside quotes, so that a folder could be named to run
// anything.
func typable(path string) bool {
	return utf8.ValidString(path) && !strings.ContainsFunc(path, unicode.IsControl)
}

// shellQuote is s as one word of a shell.
func shellQuote(s string) string { return "'" + strings.ReplaceAll(s, "'", `'\''`) + "'" }
