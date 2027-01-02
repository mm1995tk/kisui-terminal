// Package explorer is the file tree of the folder: which folders are open in
// it, the entry its cursor is on, the marks of git, and the files that are
// created, renamed and deleted from it. What it asks of the rest of the editor
// it gives back as Outcomes.
package explorer

import (
	"os"
	"path/filepath"
	"slices"
	"sort"
	"strings"
	"time"

	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/core/internal/system/paths"
)

// Node is a file or directory in the file tree.
type Node struct {
	Name     string
	Path     string
	isDir    bool
	expanded bool
	loaded   bool
	modTime  time.Time // of the folder when it was last read (modTime)
	depth    int
	parent   *Node
	children []*Node
}

// Tree is the file tree shown in the sidebar.
type Tree struct {
	root   *Node
	flat   []*Node
	sel    int
	scroll int
	git    map[string]string
	// ignored holds paths matched by .gitignore; the tree shows them dimmed.
	// A directory entry stands for everything under it.
	ignored map[string]bool
	icons   bool // Nerd Font icons; off falls back to ▸/▾
	ticks   int  // watch ticks since the tree was last reloaded (Tick)
}

// New is the file tree of root, with root expanded.
func New(root string) *Tree {
	t := Unread(root)
	t.load(t.root)
	t.flatten()
	t.LoadGitStatus()
	return t
}

// Unread is the tree of root with nothing in it: root is not read.
func Unread(root string) *Tree {
	node := Node{
		Name:     filepath.Base(root),
		Path:     root,
		isDir:    true,
		expanded: true,
		depth:    -1,
		loaded:   false,
		modTime:  time.Time{},
		parent:   nil,
		children: nil,
	}
	tree := Tree{
		root:    &node,
		flat:    nil,
		sel:     0,
		scroll:  0,
		git:     nil,
		ignored: nil,
		icons:   false,
		ticks:   0,
	}
	return &tree
}

var hiddenNames = map[string]bool{".git": true}

// modTime is when an entry was last added to, removed from or renamed in the
// folder at path, or the zero time when it cannot be read.
func modTime(path string) time.Time {
	st, err := os.Stat(path)
	if err != nil {
		return time.Time{}
	}
	return st.ModTime()
}

// outdated reports whether the folder n has other entries on disk than when it
// was read, or was never read.
func (n *Node) outdated() bool { return !n.loaded || !modTime(n.Path).Equal(n.modTime) }

func (t *Tree) load(n *Node) {
	n.modTime = modTime(n.Path) // before the entries: a change in between is found later
	entries, err := os.ReadDir(n.Path)
	n.loaded = true
	if err != nil {
		return
	}
	old := map[string]*Node{}
	for _, c := range n.children {
		old[c.Name] = c
	}
	n.children = n.children[:0]
	for _, ent := range entries {
		if hiddenNames[ent.Name()] {
			continue
		}
		isDir := ent.IsDir()
		if ent.Type()&os.ModeSymlink != 0 {
			if st, err := os.Stat(filepath.Join(n.Path, ent.Name())); err == nil {
				isDir = st.IsDir()
			}
		}
		c := old[ent.Name()]
		if c == nil || c.isDir != isDir {
			node := Node{
				Name:     ent.Name(),
				Path:     filepath.Join(n.Path, ent.Name()),
				isDir:    isDir,
				expanded: false,
				loaded:   false,
				modTime:  time.Time{},
				depth:    0,
				parent:   nil,
				children: nil,
			}
			c = &node
		}
		c.depth = n.depth + 1
		c.parent = n
		n.children = append(n.children, c)
	}
	sort.SliceStable(n.children, func(i, j int) bool { return nodeLess(n.children[i], n.children[j]) })
}

// nodeLess orders: dot dirs, dirs, dot files, files.
func nodeLess(a, b *Node) bool {
	if a.isDir != b.isDir {
		return a.isDir
	}
	ad, bd := strings.HasPrefix(a.Name, "."), strings.HasPrefix(b.Name, ".")
	if ad != bd {
		return ad
	}
	return strings.ToLower(a.Name) < strings.ToLower(b.Name)
}

func (t *Tree) flatten() {
	t.flat = t.flat[:0]
	var walk func(n *Node)
	walk = func(n *Node) {
		for _, c := range n.children {
			t.flat = append(t.flat, c)
			if c.isDir && c.expanded {
				walk(c)
			}
		}
	}
	walk(t.root)
	t.sel = clamp(t.sel, 0, max(0, len(t.flat)-1))
}

// loadOpen reads the folder n, and the open folders in it.
func (t *Tree) loadOpen(n *Node) {
	t.load(n)
	for _, c := range n.children {
		if c.isDir && c.expanded {
			t.loadOpen(c)
		}
	}
}

// Refresh reloads every expanded directory from disk, and the marks of git.
func (t *Tree) Refresh() {
	t.reread()
	t.LoadGitStatus()
}

// reread reloads every expanded directory from disk.
func (t *Tree) reread() {
	var selPath string
	if n := t.Selected(); n != nil {
		selPath = n.Path
	}
	t.loadOpen(t.root)
	t.flatten()
	for i, n := range t.flat { // keep the cursor on the same entry when rows shift
		if n.Path == selPath {
			t.sel = i
		}
	}
	t.sel = clamp(t.sel, 0, max(0, len(t.flat)-1))
}

// moved reports whether a folder whose entries show has other ones on disk.
func (t *Tree) moved() bool {
	return t.root.outdated() || slices.ContainsFunc(t.flat, func(n *Node) bool { return n.isDir && n.expanded && n.outdated() })
}

// RefreshTicks is how many watch ticks pass between reloads of the tree with
// its git marks, so changes made outside the editor show up. Entries that come
// and go show at the next tick (Tick).
const RefreshTicks = 3

// Tick is a watch tick: the tree is reloaded when it is due, or when open
// files changed on disk (changed). Before that, only the entries are, when they
// are not those on disk (a git pull): asking git for the marks costs more.
func (t *Tree) Tick(changed bool) {
	t.ticks++
	if changed || t.ticks >= RefreshTicks {
		t.ticks = 0
		t.Refresh()
	} else if t.moved() {
		t.reread()
	}
}

// UseIcons draws the entries with Nerd Font icons, or with ▸ and ▾.
func (t *Tree) UseIcons(on bool) { t.icons = on }

// RefreshIn makes the reload due in n watch ticks.
func (t *Tree) RefreshIn(n int) { t.ticks = RefreshTicks - n }

// ---- the cursor ----

// Selected is the entry the cursor is on, or nil.
func (t *Tree) Selected() *Node {
	if t.sel < 0 || t.sel >= len(t.flat) {
		return nil
	}
	return t.flat[t.sel]
}

// Flat is the entries that show, from top to bottom.
func (t *Tree) Flat() []*Node { return t.flat }

// Sel is the row of Flat the cursor is on, and Scroll the first one in view.
func (t *Tree) Sel() int    { return t.sel }
func (t *Tree) Scroll() int { return t.scroll }

// Git is the letter of the git status of each path that has one.
func (t *Tree) Git() map[string]string { return t.git }

// Icons reports whether the entries are drawn with Nerd Font icons.
func (t *Tree) Icons() bool { return t.icons }

// SelectRow puts the cursor on row i of Flat.
func (t *Tree) SelectRow(i int) { t.sel = i }

// Down and Up move the cursor n rows, Top and Bottom to the ends.
func (t *Tree) Down(n int) { t.sel = min(len(t.flat)-1, t.sel+n) }
func (t *Tree) Up(n int)   { t.sel = max(0, t.sel-n) }
func (t *Tree) Top()       { t.sel = 0 }
func (t *Tree) Bottom()    { t.sel = len(t.flat) - 1 }

// Wheel scrolls the tree by d rows, h of which are in view, and keeps the
// cursor in view.
func (t *Tree) Wheel(d, h int) {
	t.scroll = clamp(t.scroll+d, 0, max(0, len(t.flat)-h))
	t.sel = clamp(t.sel, t.scroll, t.scroll+h-1)
}

// OpenSelected opens the selected file in the editor, or opens or closes the
// selected folder.
func (t *Tree) OpenSelected() []Outcome {
	n := t.Selected()
	switch {
	case n == nil:
		return nil
	case n.isDir:
		t.Toggle(n)
		return nil
	}
	return []Outcome{Open{Path: n.Path, clicked: false}}
}

// PeekSelected shows the selected file while the keys stay in the tree, or
// expands the selected folder.
func (t *Tree) PeekSelected() []Outcome {
	n := t.Selected()
	switch {
	case n == nil:
		return nil
	case n.isDir:
		if !n.expanded {
			t.Toggle(n)
		}
		return nil
	}
	return []Outcome{Peek{Path: n.Path}}
}

// Click is a press on row y of the rows in view (-1: the title), double the
// second press of a double click. The tree takes the keys, unless the editor
// shows the file and takes them.
func (t *Tree) Click(y int, double bool) []Outcome {
	if y < 0 {
		return []Outcome{Focus{}}
	}
	return t.ClickNode(y+t.scroll, double)
}

// ClickNode is Click on the node that is row row of the whole tree.
func (t *Tree) ClickNode(row int, double bool) []Outcome {
	if row < 0 || row >= len(t.flat) {
		return []Outcome{Focus{}}
	}
	t.sel = row
	n := t.flat[row]
	switch {
	case n.isDir:
		t.Toggle(n)
	case !double:
		return []Outcome{Peek{Path: n.Path}, Focus{}}
	default:
		return []Outcome{Open{Path: n.Path, clicked: true}}
	}
	return []Outcome{Focus{}}
}

// NotOpened says what follows when o could not be shown.
func (t *Tree) NotOpened(o Open) []Outcome {
	if o.clicked {
		return []Outcome{Focus{}}
	}
	return nil
}

// Toggle expands or collapses the directory n. A folder that is expanded shows what
// is on disk now: nothing follows the disk while it is closed.
func (t *Tree) Toggle(n *Node) {
	if !n.isDir {
		return
	}
	n.expanded = !n.expanded
	if n.expanded {
		t.loadOpen(n)
	}
	t.flatten()
}

// CollapseOrParent collapses the selected dir, or moves to its parent.
func (t *Tree) CollapseOrParent() {
	n := t.Selected()
	if n == nil {
		return
	}
	if n.isDir && n.expanded {
		t.Toggle(n)
		return
	}
	if n.parent != nil && n.parent != t.root {
		for i, f := range t.flat {
			if f == n.parent {
				t.sel = i
				return
			}
		}
	}
}

// Reveal expands parents of path and selects it.
func (t *Tree) Reveal(path string) {
	rel, err := filepath.Rel(t.root.Path, path)
	if err != nil || !paths.Within(path, t.root.Path) {
		return
	}
	cur := t.root
	for part := range strings.SplitSeq(rel, string(filepath.Separator)) {
		if cur.outdated() {
			t.load(cur)
		}
		var next *Node
		for _, c := range cur.children {
			if c.Name == part {
				next = c
				break
			}
		}
		if next == nil {
			break
		}
		if next.isDir && !next.expanded {
			next.expanded = true
			t.loadOpen(next) // as Toggle does
		}
		cur = next
	}
	t.flatten()
	for i, f := range t.flat {
		if f.Path == path {
			t.sel = i
		}
	}
}

// Expanded is the paths of the folders open in the tree.
func (t *Tree) Expanded() []string {
	var out []string
	for _, n := range t.flat {
		if n.isDir && n.expanded {
			out = append(out, n.Path)
		}
	}
	return out
}

// Restore opens the folders expanded (Expanded), and no other, and puts the
// cursor on the entry selected. What is gone since is left out.
func (t *Tree) Restore(expanded []string, selected string) {
	open := map[string]bool{}
	for _, p := range expanded {
		open[p] = true
	}
	var walk func(n *Node)
	walk = func(n *Node) {
		if n.outdated() {
			t.load(n)
		}
		for _, c := range n.children {
			if c.expanded = c.isDir && open[c.Path]; c.expanded {
				walk(c)
			}
		}
	}
	walk(t.root)
	t.flatten()
	t.sel = max(0, slices.IndexFunc(t.flat, func(n *Node) bool { return n.Path == selected }))
}

// TargetDir is where new files are created: the selected dir, or the
// selected file's parent.
func (t *Tree) TargetDir() string {
	n := t.Selected()
	if n == nil {
		return t.root.Path
	}
	if n.isDir {
		return n.Path
	}
	return filepath.Dir(n.Path)
}

// EnsureVisible scrolls the tree so the selected row is within h rows.
func (t *Tree) EnsureVisible(h int) {
	if t.sel < t.scroll {
		t.scroll = t.sel
	}
	if t.sel >= t.scroll+h {
		t.scroll = t.sel - h + 1
	}
	t.scroll = clamp(t.scroll, 0, max(0, len(t.flat)-h))
}

// IsIgnored reports whether n or one of its ancestors is matched by .gitignore.
func (t *Tree) IsIgnored(n *Node) bool {
	for ; n != nil; n = n.parent {
		if t.ignored[n.Path] {
			return true
		}
	}
	return false
}

// IsDir reports whether n is a directory.
func (n *Node) IsDir() bool { return n.isDir }

// Expanded reports whether the directory n shows what is in it.
func (n *Node) Expanded() bool { return n.expanded }

// Depth is how many directories n is under (0 for what is in the root).
func (n *Node) Depth() int { return n.depth }

// RootName is the name of the directory the tree shows.
func (t *Tree) RootName() string { return t.root.Name }

// clamp is v kept within [lo, hi].
func clamp(v, lo, hi int) int {
	if v < lo {
		return lo
	}
	if v > hi {
		return hi
	}
	return v
}
