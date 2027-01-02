package explorer

import (
	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/core/internal/keys"
	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/core/internal/msg"
	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/dict"
)

// Place is the tree as its keys act on it.
type Place struct {
	Tree *Tree
	Half int // the rows that half a page is
}

// moves is a key that only moves in the tree.
func moves(move func(p Place)) func(Place) []Outcome {
	return func(p Place) []Outcome { move(p); return nil }
}

// Keys is the keys of the file tree.
var Keys = keys.Table[Place, Outcome]{
	{Key: "j", Also: []string{"down"}, Label: dict.Dict.KeyDown, OK: nil, Run: moves(func(p Place) { p.Tree.Down(1) })},
	{Key: "k", Also: []string{"up"}, Label: dict.Dict.KeyUp, OK: nil, Run: moves(func(p Place) { p.Tree.Up(1) })},
	{Key: "ctrl+d", Also: []string{"pgdown"}, Label: dict.Dict.KeyHalfDown, OK: nil, Run: moves(func(p Place) { p.Tree.Down(p.Half) })},
	{Key: "ctrl+u", Also: []string{"pgup"}, Label: dict.Dict.KeyHalfUp, OK: nil, Run: moves(func(p Place) { p.Tree.Up(p.Half) })},
	{Key: "g", Also: []string{"home"}, Label: dict.Dict.KeyTop, OK: nil, Run: moves(func(p Place) { p.Tree.Top() })},
	{Key: "G", Also: []string{"end"}, Label: dict.Dict.KeyBottom, OK: nil, Run: moves(func(p Place) { p.Tree.Bottom() })},
	{Key: "enter", Also: []string{"o"}, Label: dict.Dict.KeyTreeOpen, OK: nil, Run: func(p Place) []Outcome { return p.Tree.OpenSelected() }},
	{Key: "l", Also: []string{"right"}, Label: dict.Dict.KeyTreePeek, OK: nil, Run: func(p Place) []Outcome { return p.Tree.PeekSelected() }},
	{Key: "h", Also: []string{"left"}, Label: dict.Dict.KeyTreeParent, OK: nil, Run: moves(func(p Place) { p.Tree.CollapseOrParent() })},
	{Key: "a", Also: []string{"n"}, Label: dict.Dict.KeyTreeNewFile, OK: nil, Run: func(p Place) []Outcome { return p.Tree.NewFileHere() }},
	{Key: "A", Also: []string{"N"}, Label: dict.Dict.KeyTreeNewFolder, OK: nil, Run: func(p Place) []Outcome { return p.Tree.NewFolderHere() }},
	{Key: "r", Also: nil, Label: dict.Dict.KeyTreeRename, OK: nil, Run: func(p Place) []Outcome { return p.Tree.Rename() }},
	{Key: "d", Also: []string{"delete"}, Label: dict.Dict.KeyTreeDelete, OK: nil, Run: func(p Place) []Outcome { return p.Tree.Delete() }},
	{Key: "y", Also: nil, Label: dict.Dict.KeyTreeCopyRel, OK: nil, Run: func(p Place) []Outcome { return p.Tree.copyPath(false) }},
	{Key: "Y", Also: nil, Label: dict.Dict.KeyTreeCopyAbs, OK: nil, Run: func(p Place) []Outcome { return p.Tree.copyPath(true) }},
	{Key: "R", Also: nil, Label: dict.Dict.KeyTreeRefresh, OK: nil, Run: func(p Place) []Outcome {
		p.Tree.Refresh()
		return said(msg.T(dict.Dict.TreeRefreshed))
	}},
	{Key: "tab", Also: nil, Label: dict.Dict.KeyTreeNext, OK: nil, Run: func(Place) []Outcome { return []Outcome{Next{}} }},
	{Key: "esc", Also: []string{"q"}, Label: dict.Dict.KeyToEditor, OK: nil, Run: func(Place) []Outcome { return []Outcome{Leave{}} }},
}

// copyPath copies the path of the selected entry.
func (t *Tree) copyPath(abs bool) []Outcome {
	n := t.Selected()
	if n == nil {
		return nil
	}
	return []Outcome{CopyPath{Path: n.Path, Abs: abs}}
}
