package core

import "strings"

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

// DoNode does act with node i of all the nodes of the file tree, which it selects.
// The tree gets the keys, and what must be asked is asked as for its keys.
func (a *Core) DoNode(i int, act NodeAct) []Effect {
	e := a.Explorer
	if i < 0 || i >= len(e.Flat) {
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
		if n.IsDir() {
			a.port.TermRun("cd " + shellQuote(n.Path))
		}
	}
	return effs
}

// shellQuote is s as one word of a shell.
func shellQuote(s string) string { return "'" + strings.ReplaceAll(s, "'", `'\''`) + "'" }
