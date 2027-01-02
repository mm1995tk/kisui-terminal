package shape

import (
	"fmt"
	"path/filepath"
	"strings"
	"unicode/utf8"

	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/core/internal/color/style"
	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/core/internal/color/theme"
	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/core/internal/feature/explorer"
	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/core/internal/feature/gitdiff"
	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/core/internal/msg"
	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/core/internal/screen/cells"
	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/core/internal/screen/view"
	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/dict"
)

// The names of the trees of the side bar (Tree.ID).
const (
	TreeFiles   = "files"
	TreeChanges = "changes"
)

// Files is the file tree e of the folder root: rows of its nodes from top on. open is
// the path of the file shown, and focused whether the tree has the keys.
func Files(e *explorer.Tree, root, open string, top, rows int, focused bool) view.Tree {
	var nodes []view.Node
	for idx := top; idx < min(top+rows, len(e.Flat())); idx++ {
		n := e.Flat()[idx]
		bold := n.IsDir() && idx != e.Sel()
		icon := view.Say("", "")
		if e.Icons() {
			ic := IconFor(n)
			icon = view.Say(ic.Glyph+" ", style.Style(ic.Color))
			icon.Bold = bold
		}
		fold := view.FoldNone
		switch {
		case n.IsDir() && n.Expanded():
			fold = view.FoldOpen
		case n.IsDir():
			fold = view.FoldClosed
		}
		label := view.Say(cells.Visible(n.Name), "")
		label.Bold = bold
		var right []style.Span
		if letter := e.Git()[n.Path]; e.IsIgnored(n) {
			label.Style, icon.Style = style.StyleDim, ""
		} else if letter != "" {
			label.Style = gitStyle(letter)
			tail := view.Say(" "+letter, label.Style)
			tail.Bold = bold
			right = []style.Span{tail}
		}
		nodes = append(nodes, view.Node{
			Depth:    n.Depth(),
			Fold:     fold,
			Mark:     view.Say("", ""),
			Icon:     icon,
			Label:    label,
			Right:    right,
			Selected: idx == e.Sel(),
			Current:  n.Path == open,
			ID:       NodeID(root, n),
		})
	}
	return view.Tree{
		ID:      TreeFiles,
		Head:    view.Caption(style.StyleSideBg, view.Loud(" EXPLORER: "+strings.ToUpper(e.RootName()), style.StyleSideTitle)),
		Nodes:   nodes,
		Top:     top,
		Total:   len(e.Flat()),
		Focused: focused,
		Guides:  true,
		Glyphs:  e.Icons(),
		Give:    view.GiveNone,
		Empty:   "",
	}
}

// gitStyle is the color of the letter of a git status in the file tree.
func gitStyle(letter string) style.Style {
	switch letter {
	case "U", "A", "R":
		return style.StyleGitAdded
	case "D":
		return style.StyleGitDeleted
	}
	return style.StyleDirty
}

// Changes is l, the list of changed files. focused is whether it has the keys.
func Changes(l gitdiff.ChangesList, focused bool) view.Tree {
	empty := ""
	if l.Total == 0 {
		switch {
		case l.Loading:
			empty = Say(msg.T(dict.Dict.DiffLoading))
		case !l.Err.IsZero():
			empty = Say(msg.T(dict.Dict.DiffError)) + Say(l.Err)
		default:
			empty = Say(msg.T(dict.Dict.DiffNoChanges))
		}
	}
	nodes := make([]view.Node, len(l.Rows))
	for i, row := range l.Rows {
		nodes[i] = changeNode(row)
	}
	return view.Tree{
		ID:      TreeChanges,
		Head:    changesBar(l),
		Nodes:   nodes,
		Top:     l.Top,
		Total:   l.Total,
		Focused: focused,
		Guides:  false,
		Glyphs:  false,
		Give:    view.GiveCut,
		Empty:   empty,
	}
}

// changesBar is the title of the list of changes: the number of changed files,
// how many of a pull request are viewed, and what they are compared with.
func changesBar(l gitdiff.ChangesList) view.Bar {
	long := fmt.Sprintf(" CHANGES (%d)", l.Files)
	var short []style.Span
	if l.PR {
		short = []style.Span{view.Loud(long+fmt.Sprintf(" ✓%d/%d", l.Viewed, l.Files), style.StyleSideTitle)}
		long += fmt.Sprintf("  viewed %d/%d", l.Viewed, l.Files)
	}
	bar := view.Caption(style.StyleSideBg, view.Loud(long, style.StyleSideTitle))
	bar.Short = short
	bar.Right = []style.Span{view.Loud(l.Base+" ", style.StyleAccent)}
	return bar
}

// changeNode is a row of the list of changed files.
func changeNode(row gitdiff.ChangeRow) view.Node {
	none := view.Say("", "")
	if row.Dir {
		fold := view.FoldOpen
		if row.Closed {
			fold = view.FoldClosed
		}
		return view.Node{
			Depth: row.Depth, Fold: fold, Mark: none, Icon: none, Label: view.Say(cells.Visible(row.Name), style.StyleListSubSel),
			Right: nil, Selected: row.Selected, Current: false, ID: "",
		}
	}
	name := cells.Visible(row.Name)
	if row.Stale {
		name += " ✎"
	}
	mark := none
	if row.Viewed {
		mark = view.Say("✓", style.StyleDiffAddSign)
	}
	var right []style.Span
	if row.Threads > 0 {
		right = append(right, view.Say(fmt.Sprintf(" ●%d", row.Threads), style.StyleGitRenamed))
	}
	if row.Marks > 0 {
		right = append(right, view.Say(fmt.Sprintf(" ◆%d", row.Marks), style.StyleMark))
	}
	right = append(right,
		view.Say(fmt.Sprintf(" +%d", row.Added), style.StyleDiffAddSign),
		view.Say(fmt.Sprintf(" -%d ", row.Deleted), style.StyleDiffDelSign),
	)
	letter, st := changeLetter(row.Status)
	return view.Node{
		Depth: row.Depth, Fold: view.FoldNone, Mark: mark, Icon: view.Loud(letter+" ", st), Label: view.Say(name, style.StyleSideFg),
		Right: right, Selected: row.Selected, Current: false, ID: "",
	}
}

// changeLetter is the letter of a changed file's status and its color.
func changeLetter(status string) (string, style.Style) {
	switch status {
	case "added":
		return "A", style.StyleDiffAddSign
	case "deleted":
		return "D", style.StyleDiffDelSign
	case "renamed":
		return "R", style.StyleGitRenamed
	case "binary":
		return "B", style.StyleLineNo
	}
	return "M", style.StyleDirty
}

// NodeID is which node of the file tree n is (view.Node.ID): its path from the
// root, as JSON gives it back (it is made for every node of a frame).
func NodeID(root string, n *explorer.Node) string {
	p := strings.TrimPrefix(n.Path, root+string(filepath.Separator))
	if !utf8.ValidString(p) {
		p = string([]rune(p))
	}
	return p
}

// IconFor is the icon of a node of the tree in the active theme.
func IconFor(n *explorer.Node) explorer.Icon { return explorer.IconFor(n, theme.Current().Icons) }
