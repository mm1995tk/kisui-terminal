package state

import (
	"fmt"
	"strings"

	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/core/internal/color/style"
	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/core/internal/feature/gitdiff"
	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/core/internal/feature/regions"
	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/core/internal/msg"
	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/core/internal/screen/cells"
	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/core/internal/screen/view"
	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/dict"
)

// sideView is the side bar in the room r: the file tree, and in the diff mode
// the list of changes below it. nil while it is not on screen.
func (a *State) sideView(r Room) view.View {
	if !a.regions.Layout().SideShown {
		return nil
	}
	h, treeH := r.SideRows, a.ExplorerH()
	fileTop, fileRows, changes := a.explorer.Scroll(), max(0, treeH-1), a.ChangesOf
	if r.Whole {
		fileTop, fileRows, changes = 0, len(a.explorer.Flat()), func(int) gitdiff.ChangesList { return a.allChanges() }
	}
	files := a.filesTree(fileTop, fileRows)
	if !a.gd.On {
		return files
	}
	return view.Split{
		Head:   view.NoBar(),
		Border: view.BorderTree,
		First:  files,
		Second: a.changesTree(changes(h - treeH)),
		Active: 0,
	}
}

// filesTree is the file tree: rows of its nodes from top on.
func (a *State) filesTree(top, rows int) view.Tree {
	e := a.explorer
	open := ""
	if t := a.Cur(); t != nil {
		open = t.Path()
	}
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
			ID:       a.nodeID(n),
		})
	}
	return view.Tree{
		ID:      TreeFiles,
		Head:    view.Caption(style.StyleSideBg, view.Loud(" EXPLORER: "+strings.ToUpper(e.RootName()), style.StyleSideTitle)),
		Nodes:   nodes,
		Top:     top,
		Total:   len(e.Flat()),
		Focused: a.FocusIn(regions.FocusExplorer),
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

// changesTree is l, the list of changed files.
func (a *State) changesTree(l gitdiff.ChangesList) view.Tree {
	empty := ""
	if l.Total == 0 {
		switch {
		case l.Loading:
			empty = a.say(msg.T(dict.Dict.DiffLoading))
		case !l.Err.IsZero():
			empty = a.say(msg.T(dict.Dict.DiffError)) + a.say(l.Err)
		default:
			empty = a.say(msg.T(dict.Dict.DiffNoChanges))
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
		Focused: a.FocusIn(regions.FocusChanges),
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
