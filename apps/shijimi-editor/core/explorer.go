package core

import (
	"os"
	"path/filepath"
	"reflect"
	"slices"
	"sort"
	"strings"
	"unicode/utf8"

	"github.com/mm1995tk/shijimi-editor/core/internal/base/ctl"
	"github.com/mm1995tk/shijimi-editor/core/internal/base/extcmd"
	"github.com/mm1995tk/shijimi-editor/core/internal/feature/gitdiff"
)

// Node is a file or directory in the file tree.
type Node struct {
	Name     string
	Path     string
	isDir    bool
	expanded bool
	loaded   bool
	depth    int
	parent   *Node
	children []*Node
}

// Explorer is the file tree shown in the sidebar.
type Explorer struct {
	root   *Node
	Flat   []*Node
	Sel    int
	Scroll int
	Git    map[string]string
	// ignored holds paths matched by .gitignore; the tree shows them dimmed.
	// A directory entry stands for everything under it.
	ignored map[string]bool
	Icons   bool // Nerd Font icons; off falls back to ▸/▾
	// report is the same status for a GUI (ctl.PrimaryFile.Git). It is a new
	// value only when the status changes, so that the one already told is
	// found equal without comparing it.
	report *ctl.PrimaryGit
}

// NewExplorer is the file tree of root, with root expanded.
func NewExplorer(root string) *Explorer {
	node := Node{
		Name:     filepath.Base(root),
		Path:     root,
		isDir:    true,
		expanded: true,
		depth:    -1,
		loaded:   false,
		parent:   nil,
		children: nil,
	}
	explorer := Explorer{
		root:    &node,
		Flat:    nil,
		Sel:     0,
		Scroll:  0,
		Git:     nil,
		ignored: nil,
		Icons:   false,
		report:  nil,
	}
	e := &explorer
	e.load(e.root)
	e.flatten()
	e.loadGitStatus()
	return e
}

var hiddenNames = map[string]bool{".git": true}

func (e *Explorer) load(n *Node) {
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

func (e *Explorer) flatten() {
	e.Flat = e.Flat[:0]
	var walk func(n *Node)
	walk = func(n *Node) {
		for _, c := range n.children {
			e.Flat = append(e.Flat, c)
			if c.isDir && c.expanded {
				walk(c)
			}
		}
	}
	walk(e.root)
	e.Sel = Clamp(e.Sel, 0, max(0, len(e.Flat)-1))
}

// Refresh reloads every expanded directory from disk.
func (e *Explorer) Refresh() {
	var selPath string
	if n := e.selected(); n != nil {
		selPath = n.Path
	}
	var walk func(n *Node)
	walk = func(n *Node) {
		if n.isDir && n.expanded {
			e.load(n)
			for _, c := range n.children {
				walk(c)
			}
		}
	}
	walk(e.root)
	e.flatten()
	for i, n := range e.Flat { // keep the cursor on the same entry when rows shift
		if n.Path == selPath {
			e.Sel = i
		}
	}
	e.Sel = Clamp(e.Sel, 0, max(0, len(e.Flat)-1))
	e.loadGitStatus()
}

func (e *Explorer) selected() *Node {
	if e.Sel < 0 || e.Sel >= len(e.Flat) {
		return nil
	}
	return e.Flat[e.Sel]
}

// Toggle expands or collapses the directory n.
func (e *Explorer) Toggle(n *Node) {
	if !n.isDir {
		return
	}
	n.expanded = !n.expanded
	if n.expanded && !n.loaded {
		e.load(n)
	}
	e.flatten()
}

// collapseOrParent collapses the selected dir, or moves to its parent.
func (e *Explorer) collapseOrParent() {
	n := e.selected()
	if n == nil {
		return
	}
	if n.isDir && n.expanded {
		e.Toggle(n)
		return
	}
	if n.parent != nil && n.parent != e.root {
		for i, f := range e.Flat {
			if f == n.parent {
				e.Sel = i
				return
			}
		}
	}
}

// Reveal expands parents of path and selects it.
func (e *Explorer) Reveal(path string) {
	rel, err := filepath.Rel(e.root.Path, path)
	if err != nil || strings.HasPrefix(rel, "..") {
		return
	}
	cur := e.root
	for part := range strings.SplitSeq(rel, string(filepath.Separator)) {
		if !cur.loaded {
			e.load(cur)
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
		if next.isDir {
			next.expanded = true
			if !next.loaded {
				e.load(next)
			}
		}
		cur = next
	}
	e.flatten()
	for i, f := range e.Flat {
		if f.Path == path {
			e.Sel = i
		}
	}
}

// targetDir is where new files are created: the selected dir, or the
// selected file's parent.
func (e *Explorer) targetDir() string {
	n := e.selected()
	if n == nil {
		return e.root.Path
	}
	if n.isDir {
		return n.Path
	}
	return filepath.Dir(n.Path)
}

// EnsureVisible scrolls the tree so the selected row is within h rows.
func (e *Explorer) EnsureVisible(h int) {
	if e.Sel < e.Scroll {
		e.Scroll = e.Sel
	}
	if e.Sel >= e.Scroll+h {
		e.Scroll = e.Sel - h + 1
	}
	e.Scroll = Clamp(e.Scroll, 0, max(0, len(e.Flat)-h))
}

// IsIgnored reports whether n or one of its ancestors is matched by .gitignore.
func (e *Explorer) IsIgnored(n *Node) bool {
	for ; n != nil; n = n.parent {
		if e.ignored[n.Path] {
			return true
		}
	}
	return false
}

// loadGitStatus records git status letters for files under the root,
// shown as VS Code-style decorations in the tree, and the paths that
// .gitignore matches.
func (e *Explorer) loadGitStatus() {
	e.Git = map[string]string{}
	e.ignored = map[string]bool{}
	var report *ctl.PrimaryGit
	defer func() { e.setReport(report) }()
	topDir, err := gitdiff.Top(e.root.Path)
	if err != nil {
		return
	}
	// --ignored=matching lists an ignored directory as one entry instead of
	// every file under it. Git before 2.18 lacks it; fall back to no ignores.
	out, err := extcmd.Run(e.root.Path, nil, "git", "status", "--porcelain", "--untracked-files=all", "--ignored=matching", "-z")
	if err != nil {
		out, err = extcmd.Run(e.root.Path, nil, "git", "status", "--porcelain", "--untracked-files=all", "-z")
		if err != nil {
			return
		}
	}
	primaryGit := ctl.PrimaryGit{Status: map[string]string{}, Ignored: nil}
	report = &primaryGit
	budget := maxGitBytes
	parts := strings.Split(string(out), "\x00")
	for i := 0; i < len(parts); i++ {
		p := parts[i]
		if len(p) < 4 {
			continue
		}
		xy, path := p[:2], p[3:]
		if xy[0] == 'R' || xy[0] == 'C' {
			i++ // the original path follows
		}
		if xy == "!!" {
			abs := filepath.Join(topDir, strings.TrimSuffix(path, "/"))
			e.ignored[abs] = true
			if n := jsonLen(abs); len(report.Ignored) < maxGitMarks && budget >= n {
				budget -= n
				report.Ignored = append(report.Ignored, abs)
			}
			continue
		}
		if abs := filepath.Join(topDir, path); len(report.Status) < maxGitMarks && budget >= jsonLen(abs) {
			budget -= jsonLen(abs)
			report.Status[abs] = xy
		}
		letter := "M"
		switch {
		case xy == "??":
			letter = "U"
		case xy[0] == 'A':
			letter = "A"
		case xy[0] == 'D' || xy[1] == 'D':
			letter = "D"
		case xy[0] == 'R':
			letter = "R"
		}
		abs := filepath.Join(topDir, path)
		e.Git[abs] = letter
		for d := filepath.Dir(abs); len(d) >= len(topDir) && d != filepath.Dir(d); d = filepath.Dir(d) {
			if _, ok := e.Git[d]; !ok {
				e.Git[d] = "•"
			}
		}
	}
}

// maxGitMarks is how many entries each part of ctl.PrimaryGit has at most,
// like maxDiffFiles for the list of changes.
const maxGitMarks = 5000

// maxGitBytes is how many bytes the paths of ctl.PrimaryGit take in JSON at
// most in all, so that the line stays far under its limit however long the
// paths are.
const maxGitBytes = 1 << 20

// jsonLen is at most how many bytes s takes as a JSON string: a byte that JSON
// escapes (a control character, ", \, <, > and &, or one that is not UTF-8)
// takes up to 6.
func jsonLen(s string) int {
	n := 2
	for i := 0; i < len(s); {
		r, size := utf8.DecodeRuneInString(s[i:])
		switch {
		case r == utf8.RuneError && size == 1, r < 0x20, r == '"', r == '\\', r == '<', r == '>', r == '&', r == 0x2028, r == 0x2029:
			n += 6
		default:
			n += size
		}
		i += size
	}
	return n
}

// setReport keeps the status for a GUI, and the value already kept when the
// status is the same.
func (e *Explorer) setReport(r *ctl.PrimaryGit) {
	if r != nil {
		slices.Sort(r.Ignored)
	}
	if !reflect.DeepEqual(r, e.report) {
		e.report = r
	}
}

// GitReport is the git status of the folder of the tree for a GUI, or nil when
// the folder is not in a git repository.
func (e *Explorer) GitReport() *ctl.PrimaryGit { return e.report }

// IsDir reports whether n is a directory.
func (n *Node) IsDir() bool { return n.isDir }

// Expanded reports whether the directory n shows what is in it.
func (n *Node) Expanded() bool { return n.expanded }

// Depth is how many directories n is under (0 for what is in the root).
func (n *Node) Depth() int { return n.depth }

// RootName is the name of the directory the tree shows.
func (e *Explorer) RootName() string { return e.root.Name }
