package gitdiff

import (
	"path/filepath"
	"sort"
	"strings"

	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/core/internal/text/diff"
)

// TreeRow is one row of the CHANGES tree: a folder, or a changed file.
type TreeRow struct {
	Depth int
	Name  string // folder path (single-child folders joined) or file name
	Path  string // folder path from the repository top; "" for a file
	File  int    // index into State.Files; -1 for a folder
}

// ChangeTree orders files as a folder tree (folders first, then files, each
// sorted by name) and returns them with the rows that show the tree. A folder
// whose only child is a folder shares its row, as in "core/config".
func ChangeTree(files []*diff.File) ([]*diff.File, []TreeRow) {
	type node struct {
		dirs  map[string]*node
		files []*diff.File
	}
	newNode := func() *node {
		node2 := node{dirs: map[string]*node{}, files: nil}
		return &node2
	}
	root := newNode()
	for _, f := range files {
		n := root
		parts := strings.Split(f.Path(), "/")
		for _, d := range parts[:len(parts)-1] {
			if n.dirs[d] == nil {
				n.dirs[d] = newNode()
			}
			n = n.dirs[d]
		}
		n.files = append(n.files, f)
	}
	var ordered []*diff.File
	var rows []TreeRow
	var walk func(n *node, depth int, parent string)
	walk = func(n *node, depth int, parent string) {
		names := make([]string, 0, len(n.dirs))
		for d := range n.dirs {
			names = append(names, d)
		}
		sort.Strings(names)
		for _, d := range names {
			c, name := n.dirs[d], d
			for len(c.files) == 0 && len(c.dirs) == 1 {
				for sub, cc := range c.dirs {
					name, c = name+"/"+sub, cc
				}
			}
			path := parent + name
			rows = append(rows, TreeRow{Depth: depth, Name: name, Path: path, File: -1})
			walk(c, depth+1, path+"/")
		}
		sort.SliceStable(n.files, func(i, j int) bool { return n.files[i].Path() < n.files[j].Path() })
		for _, f := range n.files {
			rows = append(rows, TreeRow{
				Depth: depth,
				Name:  filepath.Base(f.Path()),
				File:  len(ordered),
				Path:  "",
			})
			ordered = append(ordered, f)
		}
	}
	walk(root, 0, "")
	return ordered, rows
}

// RowOf returns the row that shows file i.
func (g *State) RowOf(i int) int {
	for r, row := range g.rows {
		if row.File == i {
			return r
		}
	}
	return 0
}

// HasFolder reports whether a folder row has the path.
func (g *State) HasFolder(path string) bool {
	return path != "" && g.FolderRow(path) >= 0
}

func (g *State) FolderRow(path string) int {
	for r, row := range g.rows {
		if row.File < 0 && row.Path == path {
			return r
		}
	}
	return -1
}

// Vis returns the rows shown: all rows except those inside a collapsed
// folder.
func (g *State) Vis() []int {
	out := make([]int, 0, len(g.rows))
	hide := -1 // depth of the collapsed folder being skipped
	for r, row := range g.rows {
		if hide >= 0 {
			if row.Depth > hide {
				continue
			}
			hide = -1
		}
		out = append(out, r)
		if row.File < 0 && g.closed[row.Path] {
			hide = row.Depth
		}
	}
	return out
}

// SelRow is the row of the selection.
func (g *State) SelRow() int {
	if g.selDir != "" {
		if r := g.FolderRow(g.selDir); r >= 0 {
			return r
		}
	}
	return g.RowOf(g.sel)
}

// SelectRow moves the selection onto row r.
func (g *State) SelectRow(r int) {
	if row := g.rows[r]; row.File >= 0 {
		g.sel, g.selDir = row.File, ""
	} else {
		g.selDir = row.Path
	}
}

// VisPos is the position in vis of row r, or of the nearest shown row above.
func VisPos(vis []int, r int) int {
	p := 0
	for i, v := range vis {
		if v <= r {
			p = i
		}
	}
	return p
}

// Move moves the selection by d shown rows.
func (g *State) Move(d int) {
	vis := g.Vis()
	if len(vis) == 0 {
		return
	}
	g.SelectRow(vis[clamp(VisPos(vis, g.SelRow())+d, 0, len(vis)-1)])
}

// SetFolder opens or closes the folder at row r. When the selection was
// inside the folder just closed, it moves to the folder.
func (g *State) SetFolder(r int, open bool) {
	if g.closed == nil {
		g.closed = map[string]bool{}
	}
	if open {
		delete(g.closed, g.rows[r].Path)
		return
	}
	g.closed[g.rows[r].Path] = true
	for i := r + 1; i < len(g.rows) && g.rows[i].Depth > g.rows[r].Depth; i++ {
		if i == g.SelRow() {
			g.SelectRow(r)
			return
		}
	}
}

// ParentRow is the folder row that holds row r, or -1.
func (g *State) ParentRow(r int) int {
	for i := r - 1; i >= 0; i-- {
		if g.rows[i].File < 0 && g.rows[i].Depth < g.rows[r].Depth {
			return i
		}
	}
	return -1
}

// Enter opens the selected file, or opens or closes the selected folder.
func (g *State) Enter() []Outcome {
	if g.selDir != "" {
		g.SetFolder(g.SelRow(), g.closed[g.selDir])
		return nil
	}
	return g.chooseSelected()
}

// Peek opens the selected file, or the selected folder.
func (g *State) Peek() []Outcome {
	if g.selDir != "" {
		g.SetFolder(g.SelRow(), true)
		return nil
	}
	return g.chooseSelected()
}

func (g *State) chooseSelected() []Outcome {
	if f := g.File(); f != nil {
		return g.Choose(f)
	}
	return nil
}

// Parent closes the selected folder, or goes to the folder that holds the
// selection.
func (g *State) Parent() {
	if len(g.rows) == 0 {
		return
	}
	r := g.SelRow()
	if g.selDir != "" && !g.closed[g.selDir] {
		g.SetFolder(r, false)
	} else if p := g.ParentRow(r); p >= 0 {
		g.SelectRow(p)
	}
}

// Click is a press on row i of the list as it is shown: it selects the row, and
// opens the file, or opens or closes the folder. Nil means that no file is
// chosen: the list has the keys.
func (g *State) Click(i int) []Outcome { return g.ClickNode(i + g.scroll) }

// ClickNode is Click on row i of the whole list.
func (g *State) ClickNode(i int) []Outcome {
	vis := g.Vis()
	if i < 0 || i >= len(vis) {
		return nil
	}
	r := vis[i]
	g.SelectRow(r)
	if g.rows[r].File < 0 {
		g.SetFolder(r, g.closed[g.rows[r].Path])
		return nil
	}
	return g.Choose(g.files[g.sel])
}

// Wheel scrolls the list, whose body is body rows high, by d rows. The
// selection stays in view.
func (g *State) Wheel(d, body int) {
	g.scroll = clamp(g.scroll+d, 0, max(0, len(g.Vis())-body))
	g.KeepSelVisible(body)
}

// KeepSelVisible moves the selection onto a row inside the h rows shown from
// scroll, after the list was scrolled.
func (g *State) KeepSelVisible(h int) {
	vis := g.Vis()
	if len(vis) == 0 {
		return
	}
	p := VisPos(vis, g.SelRow())
	if p >= g.scroll && p < g.scroll+h {
		return
	}
	g.SelectRow(vis[clamp(g.scroll+h-1, 0, len(vis)-1)])
	if p < g.scroll {
		g.SelectRow(vis[clamp(g.scroll, 0, len(vis)-1)])
	}
}
