package core

import (
	"bytes"
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"sort"
	"strings"

	"github.com/alecthomas/chroma/v2"
	"github.com/alecthomas/chroma/v2/lexers"

	"github.com/mm1995tk/shijimi-editor/core/input"
	"github.com/mm1995tk/shijimi-editor/core/internal/buffer"
	"github.com/mm1995tk/shijimi-editor/core/internal/diff"
	"github.com/mm1995tk/shijimi-editor/core/internal/prhost"
	"github.com/mm1995tk/shijimi-editor/core/internal/regular"
	"github.com/mm1995tk/shijimi-editor/core/internal/trust"
	"github.com/mm1995tk/shijimi-editor/core/msg"
	"github.com/mm1995tk/shijimi-editor/core/screen"
)

// Diff mode: the whole editor switches to showing changes between two sides.
// The left (before) is HEAD or the base of a pull request, the right (after)
// is the working tree or HEAD; the pairs are in sideCycle, and Space g x (x in
// CHANGES) goes round them. Space g h opens HEAD <- working tree, Space g p the
// pull request's base <- working tree. A header line names the two sides, the
// sidebar gains a CHANGES tree below the file tree, a changed file opens as a
// full-file diff whose right side is the live (editable) buffer, or the file
// as HEAD has it (read-only, diffhead.go) when the right side is HEAD, and a help
// line lists the keys.

// emptyTree is the object id of git's empty tree, used as the base of a
// repository without commits.
const emptyTree = "4b825dc642cb6eb9a060e54bf8d69288fbee4904"

// The left side of diff mode (gitDiff.Base).
const (
	BaseHead = "HEAD"
	BasePR   = "PR"
)

// The right side of diff mode (gitDiff.Right).
const (
	RightWork = "WORK" // the working tree: the files, editable
	RightHead = "HEAD" // the commit HEAD, read-only
)

// Sides is a pair of sides diff mode compares: Left (Base*) <- Right (Right*).
type Sides struct{ Left, Right string }

// sideCycle is the pairs Space g x goes round, in order. Both sides HEAD is no
// pair; the pairs with the pull request's base need a pull request.
var sideCycle = []Sides{
	{Left: BasePR, Right: RightWork},   // what the pull request becomes once everything here is pushed
	{Left: BasePR, Right: RightHead},   // the pull request as a reviewer sees it (when pushed)
	{Left: BaseHead, Right: RightWork}, // the changes not committed yet
}

// gitDiff is the state of diff mode.
type gitDiff struct {
	On      bool
	Base    string       // the left side: BaseHead or BasePR
	Right   string       // the right side: RightWork (also when empty) or RightHead
	head    string       // the commit HEAD was when the list was read (RightHead shows it)
	rev     string       // revision of the left side
	Pr      *prhost.Info // the pull request whose base is compared with (BasePR)
	Split   bool
	Left    bool         // the cursor is on the left side (see diffleft.go)
	Files   []*diff.File // in the order of the CHANGES tree
	Rows    []changeRow
	ByAbs   map[string]*diff.File
	Sel     int             // index into files
	selDir  string          // path of the selected folder row; "" when a file is selected
	closed  map[string]bool // folder paths (see changeRow.path) that are collapsed
	scroll  int             // first row of rows shown
	Loading bool
	err     msg.Msg
	Gen     int
	ticks   int
	PrSeq   int // bumped when the mode changes; older PR lookups are dropped

	// files (paths from the repository top) whose working tree differs from
	// the pull request's head commit; staleAll when that commit is missing
	stale    map[string]bool
	staleAll bool
	drift    HeadDrift // HEAD against its remote; read only while a side is HEAD
	Rv       prReview
}

// HeadDrift is how the local HEAD stands against its remote: the branch's
// upstream or, for a pull request whose branch is not the one checked out,
// the pull request's head commit. Nothing is fetched; it is the remote as
// this repository last saw it.
type HeadDrift struct {
	Ref  string      // the remote, as the band names it ("origin/feature", "PR #7")
	PR   bool        // Ref is a pull request's head, which only checking out its branch brings HEAD to
	Sync prhost.Sync // Known is false without a remote (no upstream): not drifted
}

// Drifted reports whether HEAD and the remote are on different commits (HEAD
// ahead, behind or both).
func (d HeadDrift) Drifted() bool { return d.Sync.Known && (d.Sync.Ahead > 0 || d.Sync.Behind > 0) }

// text is the reason the band gives, or the zero Msg when HEAD agrees.
func (d HeadDrift) text() msg.Msg {
	switch {
	case !d.Drifted():
		return msg.Msg{Key: "", Args: nil}
	case d.PR:
		return msg.T("gd.drift.pr", d.Ref, d.Sync.Ahead, d.Sync.Behind)
	case d.Sync.Ahead > 0 && d.Sync.Behind > 0:
		return msg.T("gd.drift.diverged", d.Ref, d.Sync.Ahead, d.Sync.Behind)
	case d.Sync.Behind > 0:
		return msg.T("gd.drift.behind", d.Ref, d.Sync.Behind)
	}
	return msg.T("gd.drift.ahead", d.Ref, d.Sync.Ahead)
}

// headDriftOf finds how HEAD stands against its remote. Without a pull
// request the remote is the upstream of the branch checked out; with one it
// is that too while the pull request's branch is the one checked out (so a
// push shows at once), and otherwise the pull request's head commit. A branch
// without an upstream has no remote to differ from.
func headDriftOf(root string, pr *prhost.Info) HeadDrift {
	if pr != nil {
		cur, _ := trust.Run(root, nil, "git", "rev-parse", "--abbrev-ref", "HEAD")
		if strings.TrimSpace(string(cur)) != pr.HeadRefName {
			return HeadDrift{Ref: fmt.Sprintf("PR #%d", pr.Number), PR: true, Sync: prhost.SyncWith(root, pr.HeadRefOid)}
		}
	}
	out, err := trust.Run(root, nil, "git", "rev-parse", "--abbrev-ref", "@{upstream}")
	if err != nil {
		return HeadDrift{
			Ref: "",
			PR:  false,
			Sync: prhost.Sync{
				Known:      false,
				Ahead:      0,
				Behind:     0,
				NotFetched: false,
			},
		}
	}
	ref := strings.TrimSpace(string(out))
	return HeadDrift{Ref: ref, Sync: prhost.SyncWith(root, ref), PR: false}
}

// DriftSides tells which sides of diff mode are HEAD while HEAD has drifted
// from its remote (left: the pair's left side, right: its right side) and
// the reason. Neither is set when neither side is HEAD ("PR's base <-
// working tree"), whatever the drift.
func (g *gitDiff) DriftSides() (left, right bool, note msg.Msg) {
	if !g.On || !g.drift.Drifted() {
		return false, false, msg.Msg{Key: "", Args: nil}
	}
	left, right = g.Base == BaseHead, g.RightSide() == RightHead
	if !left && !right {
		return false, false, msg.Msg{Key: "", Args: nil}
	}
	return left, right, g.drift.text()
}

// DiffBandRows is the rows the band over diff mode takes: 1 while a side that
// is HEAD has drifted from its remote, otherwise 0.
func (a *Core) DiffBandRows() int {
	if _, _, note := a.Gd.DriftSides(); !note.IsZero() {
		return 1
	}
	return 0
}

// ChangesLoadedMsg carries the changed files LoadChanges found.
type ChangesLoadedMsg struct {
	gen      int
	base     string
	right    string
	head     string
	rev      string
	pr       *prhost.Info
	files    []*diff.File
	stale    map[string]bool
	staleAll bool
	drift    HeadDrift
	err      error
}

// PrFoundMsg reports the pull request looked up to compare with. num is the
// number asked for, 0 for the current branch's. refresh is set for r, which
// reloads the pull request shown without switching branches.
// Right is the right side to open it with (RightWork, also when empty, or
// RightHead).
type PrFoundMsg struct {
	Seq     int
	Num     int
	Refresh bool
	Right   string
	Pr      *prhost.Info
	err     error
}

// branchPRsMsg reports the open pull requests of the current branch.
type branchPRsMsg struct {
	seq   int
	prs   []prhost.Summary
	err   error
	right string // the right side to open the pull request with
	quiet bool   // the branch having none is only told
}

// ---- loading ----

// gitTop returns the top of the git work tree that holds dir. git prints the
// top with symbolic links resolved (on macOS /var/... becomes /private/var/...),
// but the tree and the buffers keep the paths as the project was opened, so
// the top is written in dir's spelling whenever dir lies under it through
// links. When it does not (a link into the middle of a repository), the
// resolved top is returned.
func gitTop(dir string) (string, error) {
	out, err := trust.Run(dir, nil, "git", "rev-parse", "--show-toplevel")
	if err != nil {
		return "", err
	}
	top := strings.TrimSpace(string(out))
	realTop, err1 := filepath.EvalSymlinks(top)
	realDir, err2 := filepath.EvalSymlinks(dir)
	if err1 != nil || err2 != nil {
		return top, nil
	}
	rel, err := filepath.Rel(realTop, realDir)
	if err != nil || rel == ".." || strings.HasPrefix(rel, ".."+string(filepath.Separator)) {
		return top, nil
	}
	cand := filepath.Clean(dir)
	if rel != "." {
		for range strings.SplitSeq(rel, string(filepath.Separator)) {
			cand = filepath.Dir(cand)
		}
	}
	if r, err := filepath.EvalSymlinks(cand); err == nil && r == realTop {
		return cand, nil
	}
	return top, nil
}

// GitTopDir is the top of the git repository, or the project root outside one.
func (a *Core) GitTopDir() string {
	if a.GitTop != "" {
		return a.GitTop
	}
	return a.Root
}

// ReloadChanges recomputes the CHANGES list for the current sides. The list
// on screen stays as it is until the result arrives; only ShowDiff marks it
// as loading.
func (a *Core) ReloadChanges() []Effect {
	a.Gd.Gen++
	gen, root, base, right, pr := a.Gd.Gen, a.Root, a.Gd.Base, a.Gd.Right, a.Gd.Pr
	return async(func() Event { return LoadSides(gen, root, base, right, pr) })
}

// LoadChanges lists the files of the working tree changed against base (or
// the pull request pr), for the diff mode of generation gen.
func LoadChanges(gen int, root, base string, pr *prhost.Info) Event {
	return LoadSides(gen, root, base, RightWork, pr)
}

// LoadSides lists the files changed from base (or the base of the pull
// request pr) to right (the working tree, or HEAD), for the diff mode of
// generation gen. Files git does not track are changes of the working tree
// only.
func LoadSides(gen int, root, base, right string, pr *prhost.Info) Event {
	rev := emptyTree
	if out, err := trust.Run(root, nil, "git", "rev-parse", "--verify", "-q", "HEAD"); err == nil {
		rev = strings.TrimSpace(string(out))
	}
	headRev := rev
	var shownPR *prhost.Info
	var stale map[string]bool
	staleAll := false
	drift := HeadDrift{Ref: "", PR: false, Sync: prhost.Sync{Known: false, Ahead: 0, Behind: 0, NotFetched: false}}
	// msgOf is what was found so far, with err when the listing stopped
	msgOf := func(files []*diff.File, err error) ChangesLoadedMsg {
		return ChangesLoadedMsg{
			gen:      gen,
			base:     base,
			right:    right,
			head:     headRev,
			rev:      rev,
			pr:       shownPR,
			files:    files,
			stale:    stale,
			staleAll: staleAll,
			drift:    drift,
			err:      err,
		}
	}
	head := right == RightHead
	if head && base != BasePR {
		return msgOf(nil, msg.Err("gd.nopr")) // HEAD <- HEAD is no pair
	}
	if base == BasePR {
		if pr == nil {
			return msgOf(nil, msg.Err("gd.nopr"))
		}
		ref := "origin/" + pr.BaseRefName
		if _, err := trust.Run(root, nil, "git", "rev-parse", "--verify", "-q", ref); err != nil {
			ref = pr.BaseRefName
		}
		mb, err := trust.Run(root, nil, "git", "merge-base", ref, "HEAD")
		if err != nil {
			return msgOf(nil, err)
		}
		shownPR, rev = pr, strings.TrimSpace(string(mb))
	}
	args := []string{"diff", rev}
	if head {
		args = append(args, headRev)
	}
	out, err := trust.Run(root, nil, "git", append(args, "--no-color", "--no-ext-diff", "-M")...)
	if err != nil {
		return msgOf(nil, err)
	}
	files := diff.Parse(string(out))
	topDir, _ := gitTop(root)
	if base == BasePR {
		// the files whose right side differs from the pull request's head commit
		stale = map[string]bool{}
		args := []string{"diff", "--name-only", "--no-renames", "-z", pr.HeadRefOid}
		if head {
			args = append(args, headRev)
		}
		if names, err := trust.Run(root, nil, "git", args...); err == nil {
			for p := range strings.SplitSeq(string(names), "\x00") {
				if p != "" {
					stale[p] = true
				}
			}
		} else {
			staleAll = true // the head commit is not here (yet)
		}
	}
	if !head {
		if untracked, err := trust.Run(root, nil, "git", "ls-files", "--others", "--exclude-standard", "--full-name", "-z", ":/"); err == nil {
			for p := range strings.SplitSeq(string(untracked), "\x00") {
				if p == "" {
					continue
				}
				if f := untrackedFile(filepath.Join(topDir, p), p); f != nil {
					files = append(files, f)
					if stale != nil {
						stale[p] = true
					}
				}
			}
		}
	}
	if base == BaseHead || head {
		drift = headDriftOf(root, shownPR)
	}
	return msgOf(files, nil)
}

// ApplyChanges shows the changed files of m, unless the diff mode moved on
// since it was asked for.
func (a *Core) ApplyChanges(m ChangesLoadedMsg) {
	if m.gen != a.Gd.Gen {
		return
	}
	a.Gd.Loading = false
	if m.err != nil {
		a.Gd.err = msg.Of(m.err)
		if m.base == BasePR {
			// fall back to HEAD <- working tree so the mode stays usable
			a.Gd.Base, a.Gd.Right, a.Gd.Pr = BaseHead, RightWork, nil
			a.Status.Fail(m.err)
			a.Gd.err = msg.Msg{Key: "", Args: nil}
		}
		return
	}
	a.Gd.err = msg.Msg{Key: "", Args: nil}
	a.Gd.rev, a.Gd.head = m.rev, m.head
	if m.pr != nil {
		a.Gd.Pr = m.pr
	}
	a.Gd.stale, a.Gd.staleAll, a.Gd.drift = m.stale, m.staleAll, m.drift
	sel, selDir := "", a.Gd.selDir
	if f := a.Gd.File(); f != nil {
		sel = f.Path()
	}
	a.Gd.Files, a.Gd.Rows = changeTree(m.files)
	if !a.Gd.hasFolder(selDir) {
		selDir = ""
	}
	a.Gd.selDir = selDir
	a.Gd.ByAbs = map[string]*diff.File{}
	top := a.GitTopDir()
	for i, f := range a.Gd.Files {
		a.Gd.ByAbs[filepath.Join(top, f.Path())] = f
		if f.Path() == sel && selDir == "" {
			a.Gd.Sel = i
		}
	}
	a.Gd.Sel = Clamp(a.Gd.Sel, 0, max(0, len(a.Gd.Files)-1))
	// a selection that fell into a collapsed folder moves to the folder
	if vis := a.Gd.vis(); len(vis) > 0 {
		a.Gd.selectRow(vis[visPos(vis, a.Gd.selRow())])
	}
}

func (g *gitDiff) File() *diff.File {
	if g.selDir != "" || g.Sel < 0 || g.Sel >= len(g.Files) {
		return nil
	}
	return g.Files[g.Sel]
}

// ---- the CHANGES tree ----

// changeRow is one row of the CHANGES tree: a folder, or a changed file.
type changeRow struct {
	depth int
	name  string // folder path (single-child folders joined) or file name
	path  string // folder path from the repository top; "" for a file
	file  int    // index into gitDiff.files; -1 for a folder
}

// changeTree orders files as a folder tree (folders first, then files, each
// sorted by name) and returns them with the rows that show the tree. A folder
// whose only child is a folder shares its row, as in "core/config".
func changeTree(files []*diff.File) ([]*diff.File, []changeRow) {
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
	var rows []changeRow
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
			rows = append(rows, changeRow{depth: depth, name: name, path: path, file: -1})
			walk(c, depth+1, path+"/")
		}
		sort.SliceStable(n.files, func(i, j int) bool { return n.files[i].Path() < n.files[j].Path() })
		for _, f := range n.files {
			rows = append(rows, changeRow{
				depth: depth,
				name:  filepath.Base(f.Path()),
				file:  len(ordered),
				path:  "",
			})
			ordered = append(ordered, f)
		}
	}
	walk(root, 0, "")
	return ordered, rows
}

// rowOf returns the row that shows file i.
func (g *gitDiff) rowOf(i int) int {
	for r, row := range g.Rows {
		if row.file == i {
			return r
		}
	}
	return 0
}

// hasFolder reports whether a folder row has the path.
func (g *gitDiff) hasFolder(path string) bool {
	return path != "" && g.folderRow(path) >= 0
}

func (g *gitDiff) folderRow(path string) int {
	for r, row := range g.Rows {
		if row.file < 0 && row.path == path {
			return r
		}
	}
	return -1
}

// vis returns the rows shown: all rows except those inside a collapsed
// folder.
func (g *gitDiff) vis() []int {
	out := make([]int, 0, len(g.Rows))
	hide := -1 // depth of the collapsed folder being skipped
	for r, row := range g.Rows {
		if hide >= 0 {
			if row.depth > hide {
				continue
			}
			hide = -1
		}
		out = append(out, r)
		if row.file < 0 && g.closed[row.path] {
			hide = row.depth
		}
	}
	return out
}

// selRow is the row of the selection.
func (g *gitDiff) selRow() int {
	if g.selDir != "" {
		if r := g.folderRow(g.selDir); r >= 0 {
			return r
		}
	}
	return g.rowOf(g.Sel)
}

// selectRow moves the selection onto row r.
func (g *gitDiff) selectRow(r int) {
	if row := g.Rows[r]; row.file >= 0 {
		g.Sel, g.selDir = row.file, ""
	} else {
		g.selDir = row.path
	}
}

// visPos is the position in vis of row r, or of the nearest shown row above.
func visPos(vis []int, r int) int {
	p := 0
	for i, v := range vis {
		if v <= r {
			p = i
		}
	}
	return p
}

// move moves the selection by d shown rows.
func (g *gitDiff) move(d int) {
	vis := g.vis()
	if len(vis) == 0 {
		return
	}
	g.selectRow(vis[Clamp(visPos(vis, g.selRow())+d, 0, len(vis)-1)])
}

// setFolder opens or closes the folder at row r. When the selection was
// inside the folder just closed, it moves to the folder.
func (g *gitDiff) setFolder(r int, open bool) {
	if g.closed == nil {
		g.closed = map[string]bool{}
	}
	if open {
		delete(g.closed, g.Rows[r].path)
		return
	}
	g.closed[g.Rows[r].path] = true
	for i := r + 1; i < len(g.Rows) && g.Rows[i].depth > g.Rows[r].depth; i++ {
		if i == g.selRow() {
			g.selectRow(r)
			return
		}
	}
}

// parentRow is the folder row that holds row r, or -1.
func (g *gitDiff) parentRow(r int) int {
	for i := r - 1; i >= 0; i-- {
		if g.Rows[i].file < 0 && g.Rows[i].depth < g.Rows[r].depth {
			return i
		}
	}
	return -1
}

// keepSelVisible moves the selection onto a row inside the h rows shown from
// scroll, after the list was scrolled.
func (g *gitDiff) keepSelVisible(h int) {
	vis := g.vis()
	if len(vis) == 0 {
		return
	}
	p := visPos(vis, g.selRow())
	if p >= g.scroll && p < g.scroll+h {
		return
	}
	g.selectRow(vis[Clamp(g.scroll+h-1, 0, len(vis)-1)])
	if p < g.scroll {
		g.selectRow(vis[Clamp(g.scroll, 0, len(vis)-1)])
	}
}

// ---- mode switch ----

// OpenDiff handles Space g h (base HEAD) and Space g p (base PR): it opens diff
// mode, HEAD <- working tree or the pull request's base <- working tree. It
// reloads the list when the left side already is base (Space g q closes the
// mode), and otherwise switches to that pair.
func (a *Core) OpenDiff(base string) []Effect {
	if a.single {
		return nil
	}
	if a.Gd.On && a.Gd.Base == base {
		return a.ReloadChanges()
	}
	if base == BasePR {
		return a.branchPR(RightWork, false)
	}
	return a.ShowDiff(BaseHead, nil)
}

// RightSide is the right side of diff mode: RightWork or RightHead.
func (g *gitDiff) RightSide() string { return normRight(g.Right) }

// normRight is r as a right side: RightHead, or RightWork for anything else.
func normRight(r string) string {
	if r == RightHead {
		return RightHead
	}
	return RightWork
}

// Sides is the pair diff mode compares now.
func (g *gitDiff) Sides() Sides { return Sides{Left: g.Base, Right: g.RightSide()} }

// CycleSides is Space g x (x in CHANGES): diff mode moves on to the next pair
// of sideCycle. From HEAD <- working tree it looks up the branch's pull
// request first, and stays where it is when the branch has none.
func (a *Core) CycleSides() []Effect {
	if a.single || !a.Gd.On {
		return nil
	}
	i := slices.Index(sideCycle, a.Gd.Sides())
	return a.openSides(sideCycle[(i+1)%len(sideCycle)], true)
}

// openSides opens diff mode with the pair s. A pair with the pull request's
// base keeps the pull request shown; otherwise it looks up the branch's, and
// when the branch has none it says so when quiet, or lists every open pull
// request to pick from.
func (a *Core) openSides(s Sides, quiet bool) []Effect {
	if a.single {
		return nil
	}
	if s.Left != BasePR {
		return a.ShowDiff(BaseHead, nil)
	}
	if g := &a.Gd; g.On && g.Base == BasePR && g.Pr != nil {
		return a.showSides(BasePR, s.Right, g.Pr) // the review stays loaded
	}
	return a.branchPR(s.Right, quiet)
}

// diffWithHead opens diff mode against HEAD, or refreshes it when it is
// already showing HEAD.
func (a *Core) diffWithHead() []Effect {
	if a.Gd.On && a.Gd.Base == BaseHead {
		return a.ReloadChanges()
	}
	return a.ShowDiff(BaseHead, nil)
}

// ToggleGitDiff opens diff mode against HEAD, or closes it.
func (a *Core) ToggleGitDiff() []Effect {
	if a.Gd.On {
		return a.closeDiff()
	}
	return a.ShowDiff(BaseHead, nil)
}

// ShowDiff opens the diff mode of the working tree against base (or the pull
// request pr).
func (a *Core) ShowDiff(base string, pr *prhost.Info) []Effect {
	return a.showSides(base, RightWork, pr)
}

// showSides opens the diff mode of right (RightWork or RightHead) against
// base (or the pull request pr).
func (a *Core) showSides(base, right string, pr *prhost.Info) []Effect {
	a.Gd.PrSeq++
	a.Gd.On = true
	a.Card = nil
	if pr != nil && a.Gd.Rv.num != pr.Number {
		// another pull request: what was read or written for the last one goes.
		// Comparing with HEAD keeps it for coming back.
		a.Gd.Rv = prReview{
			num:     pr.Number,
			Threads: nil,
			Pending: nil,
			Viewed:  nil,
			Sync: prhost.Sync{
				Known:      false,
				Ahead:      0,
				Behind:     0,
				NotFetched: false,
			},
			seq: 0,
		}
	}
	a.Gd.Base, a.Gd.Right, a.Gd.Pr = base, right, pr
	a.Gd.stale, a.Gd.staleAll, a.Gd.drift = nil, false, HeadDrift{
		Ref: "",
		PR:  false,
		Sync: prhost.Sync{
			Known:      false,
			Ahead:      0,
			Behind:     0,
			NotFetched: false,
		},
	}
	if a.Focus == FocusChanges && !a.ChangesListShown() {
		a.Focus = FocusEditor // the list went to the GUI
	}
	a.SetSide(true)
	a.Follow = true
	cmd := a.ReloadChanges()
	a.Gd.Loading = true // just opened or switched: nothing trustworthy to show yet
	return cmd
}

func (a *Core) closeDiff() []Effect {
	a.Gd.PrSeq++
	a.Gd.On = false
	a.Gd.Left = false
	a.Card = nil
	if a.Focus == FocusChanges {
		a.Focus = a.explorerFocus()
	}
	a.Follow = true
	a.Status.InfoText(msg.T("gd.closed"))
	return nil
}

// branchPR opens the current branch's pull request with right as the right
// side: the only one at once, a list of them when there are several, or,
// when there is none, the list of every open pull request (quiet: only a
// word that there is none).
func (a *Core) branchPR(right string, quiet bool) []Effect {
	a.Status.InfoText(msg.T("gd.findingpr"))
	a.Gd.PrSeq++
	root, seq, branch := a.Root, a.Gd.PrSeq, a.Branch
	return async(func() Event {
		prs, err := prhost.OfBranch(root, branch)
		return branchPRsMsg{seq: seq, prs: prs, err: err, right: right, quiet: quiet}
	})
}

func (a *Core) handleBranchPRs(m branchPRsMsg) []Effect {
	if m.seq != a.Gd.PrSeq {
		return nil
	}
	switch {
	case m.err != nil:
		a.Status.Fail(m.err)
		return nil
	case len(m.prs) == 1:
		return a.findPR(m.prs[0].Number, m.right)
	case len(m.prs) > 1:
		return a.showPRList(prListMsg{prs: m.prs, right: m.right, err: nil})
	}
	if m.quiet {
		a.Status.InfoText(msg.T("gd.nobranchprhead"))
		return nil
	}
	a.Status.InfoText(msg.T("gd.nobranchpr"))
	return listPRs(a.Root, m.right)
}

// findPR looks up pull request num to compare right (RightWork or RightHead)
// with its base.
func (a *Core) findPR(num int, right string) []Effect { return a.lookupPR(num, false, right) }

// refreshPR looks up the pull request shown again (r).
func (a *Core) refreshPR() []Effect { return a.lookupPR(a.Gd.Pr.Number, true, a.Gd.RightSide()) }

func (a *Core) lookupPR(num int, refresh bool, right string) []Effect {
	a.Status.InfoText(msg.T("gd.findingpr"))
	a.Gd.PrSeq++
	root, seq := a.Root, a.Gd.PrSeq
	return async(func() Event {
		pr, err := prhost.View(root, num)
		return PrFoundMsg{Seq: seq, Num: num, Refresh: refresh, Right: right, Pr: pr, err: err}
	})
}

// HandlePRFound takes the pull request found for the branch.
func (a *Core) HandlePRFound(m PrFoundMsg) []Effect {
	if m.Seq != a.Gd.PrSeq {
		return nil // the mode was closed or switched meanwhile
	}
	if m.err != nil {
		a.Status.Fail(m.err)
		if g := &a.Gd; m.Refresh && g.On && g.Base == BasePR && g.Pr != nil && g.Pr.Number == m.Num {
			return a.ReloadChanges() // r: the list still updates without gh
		}
		return nil
	}
	a.Status.Msg = msg.Msg{Key: "", Args: nil}
	pr := m.Pr
	open := func() []Effect {
		if !m.Refresh && pr.HeadRefName != a.Branch {
			return a.switchToPR(pr, m.Right)
		}
		if g := &a.Gd; m.Refresh && g.On && g.Base == BasePR && g.Pr != nil && g.Pr.Number == pr.Number {
			// r on the pull request already shown: keep the list on screen
			g.Pr = pr
			return Batch(a.ReloadChanges(), a.loadReview())
		}
		return a.openPR(pr, m.Right)
	}
	// opening it fetches the pull request (or checks out its branch), and git
	// fetch runs as the folder's .git/config says: a folder that is not
	// trusted is asked about first. Not trusted, it opens without fetching.
	proceed := func() []Effect {
		if !a.gitRestricted() || a.Trust.prFetchDeclined {
			return open()
		}
		a.Trust.askForPR(open, open, a.Gd.PrSeq)
		return nil
	}
	if rv := a.Gd.Rv; len(rv.Pending) > 0 && rv.num != pr.Number {
		yesNo := YesNo{
			Prompt: msg.T("gd.discardcomments", rv.num, len(rv.Pending), pr.Number),
			yes:    proceed,
			no:     func() []Effect { a.Status.Info("gd.cancelopen", pr.Number); return nil },
		}
		a.Confirm = &yesNo
		return nil
	}
	return proceed()
}

// openPR compares right (RightWork or RightHead) with the base of pr, whose
// branch is checked out, and loads its review.
func (a *Core) openPR(pr *prhost.Info, right string) []Effect {
	return Batch(a.showSides(BasePR, normRight(right), pr), a.loadReview())
}

// switchToPR checks out the branch of pr with `gh pr checkout`, first asking
// to stash uncommitted changes, then opens it.
func (a *Core) switchToPR(pr *prhost.Info, right string) []Effect {
	if a.gitRestricted() {
		a.Status.Fail(msg.Err("gd.untrustedswitch", pr.Number))
		return nil
	}
	if n := a.dirtyCount(); n > 0 {
		a.Status.Fail(msg.Err("gd.saveswitch", n, pr.Number))
		return nil
	}
	out, err := trust.Run(a.Root, nil, "git", "status", "--porcelain")
	if err != nil {
		a.Status.Fail(err)
		return nil
	}
	if strings.TrimSpace(string(out)) == "" {
		return a.CheckoutPR(pr, false, right)
	}
	yesNo := YesNo{
		Prompt: msg.T("gd.askstash"),
		yes:    func() []Effect { return a.CheckoutPR(pr, true, right) },
		no:     func() []Effect { a.Status.Info("gd.cancelswitch", pr.Number); return nil },
	}
	a.Confirm = &yesNo
	return nil
}

// PrCheckedOutMsg reports the end of switching to a pull request's branch.
type PrCheckedOutMsg struct {
	seq   int
	pr    *prhost.Info
	right string
	Err   error
}

// CheckoutPR checks out the branch of pr, stashing the changes first when stash
// is set, to open it with right as the right side.
func (a *Core) CheckoutPR(pr *prhost.Info, stash bool, right string) []Effect {
	if a.gitRestricted() {
		// neither the stash nor the checkout would run
		a.Status.Fail(msg.Err("gd.untrustedswitch", pr.Number))
		return nil
	}
	a.Status.Info("gd.checkout", pr.Number)
	a.Gd.PrSeq++
	root, seq := a.Root, a.Gd.PrSeq
	return async(func() Event {
		head := func() string {
			out, _ := trust.Run(root, nil, "git", "rev-parse", "HEAD")
			return string(out)
		}
		before := head()
		if stash {
			in := a.text(msg.T("gd.stashmsg", pr.Number))
			if _, err := trust.Run(root, nil, "git", "stash", "push", "-u", "-m", in); err != nil {
				return PrCheckedOutMsg{seq: seq, pr: pr, right: right, Err: err}
			}
		}
		err := prhost.Checkout(root, pr)
		if err != nil && stash {
			// put the changes back where they were, if still there
			popped := false
			if head() == before {
				_, perr := trust.Run(root, nil, "git", "stash", "pop")
				popped = perr == nil
			}
			if !popped {
				err = msg.Err("gd.stashed", err, pr.Number)
			}
		}
		return PrCheckedOutMsg{seq: seq, pr: pr, right: right, Err: err}
	})
}

// HandlePRCheckedOut takes the result of CheckoutPR.
func (a *Core) HandlePRCheckedOut(m PrCheckedOutMsg) []Effect {
	if m.seq != a.Gd.PrSeq {
		return nil
	}
	a.refreshBranch()
	if m.Err != nil {
		a.Status.Fail(m.Err)
		return nil
	}
	cmd := a.openPR(m.pr, m.right)
	a.Status.Info("gd.switched", m.pr.Number, a.Branch)
	return cmd
}

// refreshBranch rereads the branch name and what depends on the checkout.
func (a *Core) refreshBranch() {
	if out, err := trust.Run(a.Root, nil, "git", "rev-parse", "--abbrev-ref", "HEAD"); err == nil {
		a.Branch = strings.TrimSpace(string(out))
	}
	// the checkout rewrote files: reload the tabs without unsaved edits, even
	// when watching files is off
	for _, t := range a.Tabs {
		if t.Kind == TabText && !t.dirty() && t.Buf.DiskChanged() {
			if err := t.reload(); err != nil {
				a.Status.Fail(err)
			}
		}
	}
	a.Explorer.Refresh()
	a.Explorer.loadGitStatus()
}

// prPulledMsg reports the end of `git pull` for r.
type prPulledMsg struct {
	seq int
	err error
}

// ReloadPR handles r with a pull request shown: it pulls first when only
// the pull request has moved on. In a folder that is not trusted it does not
// pull (git pull runs as the repository's config says).
func (a *Core) ReloadPR() []Effect {
	s := a.Gd.Rv.Sync
	if !(s.Known && s.Behind > 0 && s.Ahead == 0) || a.gitRestricted() {
		return a.refreshPR() // also refreshes the title, state and comments
	}
	a.Status.InfoText(msg.T("gd.pulling"))
	a.Gd.PrSeq++
	root, seq := a.Root, a.Gd.PrSeq
	return async(func() Event {
		_, err := trust.Run(root, nil, "git", "pull", "--ff-only")
		return prPulledMsg{seq: seq, err: err}
	})
}

func (a *Core) handlePRPulled(m prPulledMsg) []Effect {
	if m.seq != a.Gd.PrSeq {
		return nil
	}
	if m.err != nil {
		a.Status.Fail(m.err)
		return nil
	}
	a.refreshBranch()
	return a.refreshPR()
}

// prPicker lists the repository's pull requests to compare with.
func (a *Core) prPicker() []Effect {
	a.Status.InfoText(msg.T("gd.fetchingprs"))
	return listPRs(a.Root, RightWork)
}

func (a *Core) showPRList(m prListMsg) []Effect {
	if m.err != nil {
		a.Status.Fail(m.err)
		return nil
	}
	if len(m.prs) == 0 {
		a.Status.InfoText(msg.T("gd.noopenprs"))
		return nil
	}
	a.Status.Msg = msg.Msg{Key: "", Args: nil}
	items := make([]PaletteItem, len(m.prs))
	for i, p := range m.prs {
		draft := ""
		if p.IsDraft {
			draft = " [draft]"
		}
		items[i] = PaletteItem{
			Label:   msg.S(fmt.Sprintf("#%d %s%s", p.Number, p.Title, draft)),
			Detail:  msg.S("@" + p.Author.Login + "  " + p.HeadRefName),
			matched: nil,
			index:   0,
		}
	}
	return a.Pal.Pick(msg.T("gd.prs"), items, func(i int) []Effect { return a.findPR(m.prs[i].Number, m.right) })
}

// ToggleSplit switches the diff view between side by side and unified.
func (a *Core) ToggleSplit() {
	a.Gd.Split = !a.Gd.Split
	a.Gd.Left = false // the unified diff has no left side
	a.Follow = true
}

// gitDiffCommand handles ":gitdiff [on|off|head|pr|pr-head|cycle|split|unified]".
// head (on), pr and pr-head open the pair they name (HEAD <- working tree,
// the pull request's base <- working tree, the pull request's base <- HEAD),
// or reload it when it is already shown; cycle is Space g x.
func (a *Core) gitDiffCommand(arg string) []Effect {
	f := strings.Fields(arg)
	if len(f) == 0 {
		return a.OpenDiff(BaseHead)
	}
	switch f[0] {
	case "on", "head":
		return a.diffWithHead()
	case "pr", "pr-head":
		right := RightWork
		if f[0] == "pr-head" {
			right = RightHead
		}
		s := Sides{Left: BasePR, Right: right}
		if a.Gd.On && a.Gd.Sides() == s {
			return a.ReloadChanges()
		}
		return a.openSides(s, true)
	case "cycle":
		return a.CycleSides()
	case "off":
		if a.Gd.On {
			return a.closeDiff()
		}
	case "split":
		a.Gd.Split = true
		a.Follow = true
	case "unified":
		a.Gd.Split = false
		a.Follow = true
	default:
		a.Status.Fail(msg.Err("gd.usage"))
	}
	return nil
}

// ---- opening files from the list ----

// OpenChange opens the changed file f in the diff view.
func (a *Core) OpenChange(f *diff.File) []Effect {
	abs := filepath.Join(a.GitTopDir(), f.Path())
	if f.Status == "deleted" {
		a.Status.Info("gd.deleted", f.Path())
		return nil
	}
	n := len(a.Tabs)
	a.Gd.Left = false
	if !a.OpenFile(abs) {
		return nil
	}
	if len(a.Tabs) > n {
		// a file already open keeps where the cursor was
		a.showFirstChange(a.CurText())
	}
	return a.SetFocus(FocusEditor)
}

// showFirstChange puts the cursor on the first change of t, with a few rows
// above it on screen. A change that only deletes lines puts the cursor on
// the line after it.
func (a *Core) showFirstChange(t *Tab) {
	dv := a.DiffFor(t)
	if dv == nil {
		return
	}
	first := slices.IndexFunc(dv.Rows, func(r dispRow) bool { return r.changed })
	if first < 0 {
		return
	}
	row := len(dv.NewIdx) - 1
	if j := slices.IndexFunc(dv.Rows[first:], func(r dispRow) bool { return r.New >= 0 }); j >= 0 {
		row = dv.Rows[first+j].New
	}
	b := t.Buf
	b.Anchor = nil
	b.Cur = b.ClampPos(buffer.Pos{Row: row, Col: 0})
	b.ScrollRow = min(dv.scrollFor(first-3), a.maxScrollRow(t, a.EditRows()))
	a.Follow = true
}

func (a *Core) handleChangesKey(msg input.Key) []Effect {
	key := msg.String()
	if a.Helix.InSpaceTree() {
		return a.spaceKey(key)
	}
	effs, _ := a.areaKey(AreaChanges, key)
	return effs
}

// ---- sidebar ----

// BodyH is the number of rows between the diff mode header and the help and
// status lines.
func (a *Core) BodyH() int {
	if a.Gd.On {
		return max(0, a.ScreenH()-3-a.DiffBandRows())
	}
	return max(0, a.ScreenH()-1)
}

// ExplorerH is the height of the file tree: the user's share of the sidebar
// (7/10 by default) in diff mode, all of it otherwise. The tree and CHANGES
// each keep at least MinSideSectionH rows. Without a tree
// (SetTreeHidden) it is 0, and CHANGES has the whole sidebar.
func (a *Core) ExplorerH() int {
	if a.GUI.treeHidden {
		return 0
	}
	if a.Gd.On {
		body := a.BodyH()
		if a.ExplorerShare() <= 0 {
			return body * 7 / 10
		}
		return Clamp(body*a.ExplorerShare()/100, MinSideSectionH, max(MinSideSectionH, body-MinSideSectionH))
	}
	return a.BodyH()
}

// Fit scrolls the list so that the selected row is in view, in a list
// whose body is body rows high. It is the part of drawing the list that
// changes state, so it runs before drawing (fit).
func (g *gitDiff) Fit(body int) {
	vis := g.vis()
	if p := visPos(vis, g.selRow()); len(g.Rows) > 0 {
		if p < g.scroll {
			g.scroll = p
		}
		if p >= g.scroll+body {
			g.scroll = p - body + 1
		}
	}
	g.scroll = Clamp(g.scroll, 0, max(0, len(vis)-body))
}

// ---- header and help lines ----

// CompareBase is the branch checked out, the pull request whose base is the
// left side of diff mode (nil when the left side is HEAD) and the right side
// (RightWork or RightHead).
func (a *Core) CompareBase() (branch string, pr *prhost.Info, right string) {
	if a.Gd.Base == BasePR {
		pr = a.Gd.Pr
	}
	return a.Branch, pr, a.Gd.RightSide()
}

// DiffHelp lists the keys usable in diff mode right now: the keys of the
// marks while the cursor is on a line with one (MarkHint).
func (a *Core) DiffHelp() msg.Msg {
	if h := a.MarkHint(); !h.IsZero() {
		return h
	}
	bases := msg.T("gd.bar.pr")
	if a.Gd.Base == BasePR {
		bases = msg.T("gd.bar.prreview")
	}
	if a.Focus == FocusChanges {
		return bases.Add(msg.T("gd.bar.list"))
	}
	if a.Gd.RightSide() == RightHead {
		return bases.Add(msg.T("gd.side.readonly"), msg.T("gd.bar.click"))
	}
	return bases.Add(msg.T("gd.side.editable"), msg.T("gd.bar.click"))
}

// ---- per-tab diff view ----

// hunkKind is the kind of change a display row belongs to.
type hunkKind byte

const (
	hunkNone hunkKind = iota
	hunkAdd           // lines only added
	hunkDel           // lines only deleted
	hunkMod           // lines on both sides
)

// dispRow is one screen row of a diff view. old/new are line indexes into the
// base and the buffer, or -1 when that side has no line on this row. A note
// row (note) has no line on either side: it shows the note of the mark
// (shj mark) on buffer line noteOf, right under that line.
type dispRow struct {
	old, New int
	changed  bool
	hunk     hunkKind
	note     bool
	noteOf   int
}

// inlineBudget is how many bytes of changed line pairs one build compares
// afresh; pairs past it are marked as whole lines until a later build.
const inlineBudget = 256 << 10

// inlinePair is the result of comparing one changed line pair rune by rune.
type inlinePair struct {
	old, cur []diff.Span
	ok       bool
}

// DiffView caches the comparison of one tab's buffer with its base.
type DiffView struct {
	rev   string
	path  string // base path
	old   []string
	lexer chroma.Lexer

	Single  bool // a new file shown in one pane, with no line marked
	ver     int
	split   bool
	marks   int // Core.markGen the note rows were placed with
	valid   bool
	Rows    []dispRow
	NewIdx  []int  // display row of every buffer line
	OldIdx  []int  // display row of every base line (none for a new file)
	Changed []bool // buffer lines that are part of a change

	// changed parts of the lines paired up in a hunk, by line index
	oldSpans, newSpans map[int][]diff.Span
	inline             map[[2]string]inlinePair // reused across builds

	Hunks []screen.Hunk // runs of rows of one kind of change, for the change bar

	// Left is the base as a read-only tab, the one the keys act on while the
	// cursor is on the left side. It is made when that side first takes the
	// cursor (diffleft.go).
	Left *Tab
	// the view starts sub rows below the display row of buffer line subRow,
	// to reach base rows that lie between two buffer lines (diffleft.go)
	sub, subRow int
}

// FileOf returns the changed file shown by tab t in diff mode, or nil
// when t is shown as a plain editor.
func (g *gitDiff) FileOf(t *Tab) *diff.File {
	if !g.On || t == nil || t.Kind != TabText || t.Buf.Path == "" || t.leftOf != nil {
		return nil
	}
	f := g.ByAbs[t.Buf.Path]
	if f == nil || f.Status == "binary" || f.Status == "deleted" {
		return nil
	}
	return f
}

// DiffSingle reports whether f is shown in one pane: a file that is not in
// the base (HEAD or a pull request's base) has nothing to put on the left.
func (a *Core) DiffSingle(f *diff.File) bool {
	return f != nil && f.Status == "added"
}

// SplitShown reports whether the current tab's diff has a base pane.
func (a *Core) SplitShown() bool {
	return a.Gd.Split && !a.DiffSingle(a.Gd.FileOf(a.CurText()))
}

// DiffFor returns the up-to-date diff view of t, or nil outside diff mode. It
// keeps the view on t (t.Dv), made again when it is out of date: the front
// end calls it before drawing (fit) and on keys; drawing reads DiffOf.
func (a *Core) DiffFor(t *Tab) *DiffView {
	f := a.Gd.FileOf(t)
	if f == nil {
		return nil
	}
	if !a.diffBaseFresh(t.Dv, f) {
		t.Dv = a.newDiffView(f)
	}
	dv := t.Dv
	if !a.diffBuilt(dv, t) {
		dv.build(t, a.Gd.Split, a.marksOn(t), a.marks.gen)
	}
	if a.Gd.Left && dv.Left == nil && a.Gd.Split && !dv.Single {
		dv.Left = newLeftTab(dv, t)
	}
	return dv
}

// DiffOf is DiffFor that changes nothing, for drawing: the view kept on t
// when it is up to date (DiffFor made it so before the frame), otherwise one
// made for this call alone. nil outside diff mode.
func (a *Core) DiffOf(t *Tab) *DiffView {
	f := a.Gd.FileOf(t)
	if f == nil {
		return nil
	}
	if dv := t.Dv; a.diffBaseFresh(dv, f) && a.diffBuilt(dv, t) {
		return dv
	}
	dv := a.newDiffView(f)
	dv.build(t, a.Gd.Split, a.marksOn(t), a.marks.gen)
	return dv
}

// diffBaseFresh reports whether dv (nil: none) compares against the base of
// the changed file f as diff mode has it now.
func (a *Core) diffBaseFresh(dv *DiffView, f *diff.File) bool {
	return dv != nil && dv.rev == a.Gd.rev && dv.Single == a.DiffSingle(f)
}

// diffBuilt reports whether dv's rows are built from t's buffer as it is, for
// the layout (split or unified) diff mode has now and with the marks as they
// are.
func (a *Core) diffBuilt(dv *DiffView, t *Tab) bool {
	a.markList() // reads the marks when they were not yet, which moves markGen
	return dv.valid && dv.ver == t.Buf.Version && dv.split == a.Gd.Split && dv.marks == a.marks.gen
}

// newDiffView is the diff view of the changed file f against the compared
// revision, not built yet.
func (a *Core) newDiffView(f *diff.File) *DiffView {
	diffView := DiffView{
		rev:      a.Gd.rev,
		Single:   a.DiffSingle(f),
		path:     "",
		old:      nil,
		lexer:    nil,
		ver:      0,
		split:    false,
		marks:    0,
		valid:    false,
		Rows:     nil,
		NewIdx:   nil,
		OldIdx:   nil,
		Changed:  nil,
		oldSpans: nil,
		newSpans: nil,
		inline:   nil,
		Hunks:    nil,
		Left:     nil,
		sub:      0,
		subRow:   0,
	}
	dv := &diffView
	dv.path = f.OldPath
	if dv.path == "" {
		dv.path = f.Path()
	}
	if f.Status != "added" {
		if out, err := trust.Run(a.GitTopDir(), nil, "git", "show", a.Gd.rev+":"+dv.path); err == nil {
			dv.old = splitText(string(out))
		}
	}
	if m := lexers.Match(filepath.Base(f.Path())); m != nil {
		dv.lexer = chroma.Coalesce(m)
	}
	return dv
}

func splitText(s string) []string {
	return strings.Split(strings.ReplaceAll(s, "\r\n", "\n"), "\n")
}

// build compares t's buffer with the base into display rows, split (the two
// sides side by side) or not, with a note row under each line of notes (the
// marks, shj mark; gen is Core.markGen they are of).
func (dv *DiffView) build(t *Tab, split bool, notes map[int]string, gen int) {
	lines := make([]string, len(t.Buf.Lines))
	for i, l := range t.Buf.Lines {
		lines[i] = string(l)
	}
	dv.ver, dv.split, dv.marks, dv.valid = t.Buf.Version, split, gen, true
	defer func() { dv.Hunks = hunksOf(dv.Rows) }()
	dv.Rows = dv.Rows[:0]
	dv.NewIdx = make([]int, len(lines))
	dv.OldIdx = make([]int, len(dv.old))
	dv.Changed = make([]bool, len(lines))
	dv.oldSpans, dv.newSpans = map[int][]diff.Span{}, map[int][]diff.Span{}
	prevInline := dv.inline
	dv.inline = map[[2]string]inlinePair{}
	budget := inlineBudget
	oi, ni := 0, 0
	// push adds row r, and the note row under it when its buffer line has a
	// mark; the note row belongs to the same change as the line, so that the
	// change bar does not break there.
	push := func(r dispRow) {
		dv.Rows = append(dv.Rows, r)
		if _, ok := notes[r.New]; ok && r.New >= 0 {
			dv.Rows = append(dv.Rows, dispRow{
				old:     -1,
				New:     -1,
				hunk:    r.hunk,
				note:    true,
				noteOf:  r.New,
				changed: false,
			})
		}
	}
	ctx := func(n int) {
		for ; n > 0; n-- {
			dv.NewIdx[ni] = len(dv.Rows)
			if oi < len(dv.OldIdx) {
				dv.OldIdx[oi] = len(dv.Rows)
			}
			push(dispRow{
				old:     oi,
				New:     ni,
				changed: false,
				hunk:    0,
				note:    false,
				noteOf:  0,
			})
			oi++
			ni++
		}
	}
	if dv.Single {
		// the whole file is an addition: the bar shows it, the lines are not marked
		ctx(len(lines))
		for i := range dv.Rows {
			dv.Rows[i].hunk = hunkAdd
		}
		return
	}
	for _, b := range diff.Lines(dv.old, lines) {
		ctx(b.OldStart - oi)
		dels, adds := b.OldEnd-b.OldStart, b.NewEnd-b.NewStart
		kind := hunkMod
		switch {
		case dels == 0:
			kind = hunkAdd
		case adds == 0:
			kind = hunkDel
		}
		add := func(o, n int) {
			if n >= 0 {
				dv.NewIdx[n] = len(dv.Rows)
				dv.Changed[n] = true
			}
			if o >= 0 {
				dv.OldIdx[o] = len(dv.Rows)
			}
			push(dispRow{
				old:     o,
				New:     n,
				changed: true,
				hunk:    kind,
				note:    false,
				noteOf:  0,
			})
		}
		// the k-th deleted line pairs with the k-th added line, as split
		// view shows them side by side
		for k := 0; k < min(dels, adds); k++ {
			o, n := b.OldStart+k, b.NewStart+k
			key := [2]string{dv.old[o], lines[n]}
			p, seen := prevInline[key]
			if !seen {
				if budget -= len(key[0]) + len(key[1]); budget < 0 {
					continue // too much to compare; whole lines are marked
				}
				p.old, p.cur, p.ok = diff.Inline(key[0], key[1])
			}
			dv.inline[key] = p
			if p.ok && len(p.old) > 0 {
				dv.oldSpans[o] = p.old
			}
			if p.ok && len(p.cur) > 0 {
				dv.newSpans[n] = p.cur
			}
		}
		if split {
			for k := 0; k < max(dels, adds); k++ {
				o, n := -1, -1
				if k < dels {
					o = b.OldStart + k
				}
				if k < adds {
					n = b.NewStart + k
				}
				add(o, n)
			}
		} else {
			for k := range dels {
				add(b.OldStart+k, -1)
			}
			for k := range adds {
				add(-1, b.NewStart+k)
			}
		}
		oi, ni = b.OldEnd, b.NewEnd
	}
	ctx(len(lines) - ni)
}

// dropStaleSub forgets the rows below buffer line subRow that the view
// started at (setTop) once the buffer's scroll is on another line: the ways
// of scrolling that move the buffer's scroll alone (half a page, a held key)
// leave sub as it was, and the view would start sub rows too low when the
// scroll came back to subRow.
func (dv *DiffView) dropStaleSub(scrollRow int) {
	if scrollRow != dv.subRow {
		dv.sub = 0
	}
}

// Start is the display row at the top of the view for the buffer's scroll.
func (dv *DiffView) Start(scrollRow int) int {
	base := 0
	if scrollRow > 0 && len(dv.NewIdx) > 0 {
		base = dv.NewIdx[min(scrollRow, len(dv.NewIdx)-1)]
	}
	if dv.sub > 0 && scrollRow == dv.subRow {
		base += dv.sub
	}
	return min(base, max(0, len(dv.Rows)-1))
}

// scrollFor is the buffer scroll that puts display row r at the top, or
// as close to it as the rows that only exist on the base side allow.
func (dv *DiffView) scrollFor(r int) int {
	for i, idx := range dv.NewIdx {
		if idx >= r {
			return i
		}
	}
	return max(0, len(dv.NewIdx)-1)
}

// maxScroll is the last buffer scroll of a view h display rows high: the
// first one that has the last display row on screen, so the view stops when
// that row is on the bottom row. The scroll moves by buffer lines, so when
// deleted rows lie where the bottom row would be it stops a few rows lower
// instead, never at one that hides the last line from the cursor.
func (dv *DiffView) maxScroll(h int) int {
	return dv.scrollFor(max(0, len(dv.Rows)-max(1, h)))
}

// ensureDiffVisible scrolls so the cursor is on screen, counting the rows
// that exist only on the base side.
func (a *Core) ensureDiffVisible(t *Tab, dv *DiffView, w, h int) {
	b := t.Buf
	EnsureCursorVisible(b, w, h)
	if h <= 0 || len(dv.NewIdx) == 0 {
		return
	}
	margin := min(3, (h-1)/2)
	cur := dv.NewIdx[min(b.Cur.Row, len(dv.NewIdx)-1)]
	for b.ScrollRow < b.Cur.Row && cur-dv.Start(b.ScrollRow) >= h-margin {
		b.ScrollRow++
	}
}

// ---- the change bar ----

// BarRange returns the display rows [lo, hi) that cell i of a bar h cells
// high stands for: the n rows of the whole file spread over the bar, one row
// per cell when they fit.
func BarRange(i, h, n int) (lo, hi int) {
	if h <= 0 || n <= 0 {
		return 0, 0
	}
	if n <= h {
		return min(i, n), min(i+1, n)
	}
	lo, hi = i*n/h, (i+1)*n/h
	if hi <= lo {
		hi = lo + 1
	}
	return min(lo, n), min(hi, n)
}

// BarKinds returns the kind of change in every cell of a bar h cells high
// over total display rows ("" = none). A cell holding several kinds counts
// as a rewrite.
func BarKinds(total, h int, hunks []screen.Hunk) []screen.MarkKind {
	kinds := make([]screen.MarkKind, h)
	for i := range kinds {
		lo, hi := BarRange(i, h, total)
		for j := sort.Search(len(hunks), func(j int) bool { return hunks[j].End > lo }); j < len(hunks) && hunks[j].Start < hi; j++ {
			switch {
			case kinds[i] == "":
				kinds[i] = hunks[j].Kind
			case kinds[i] != hunks[j].Kind:
				kinds[i] = screen.MarkModified
			}
		}
	}
	return kinds
}

// hunksOf is the runs of rows of one kind of change, as the Pane tells them.
func hunksOf(rows []dispRow) []screen.Hunk {
	var out []screen.Hunk
	for i, r := range rows {
		if r.hunk == hunkNone {
			continue
		}
		k := hunkMark(r.hunk)
		if n := len(out); n > 0 && out[n-1].End == i && out[n-1].Kind == k {
			out[n-1].End++
			continue
		}
		out = append(out, screen.Hunk{Start: i, End: i + 1, Kind: k})
	}
	return out
}

func hunkMark(k hunkKind) screen.MarkKind {
	switch k {
	case hunkAdd:
		return screen.MarkAdded
	case hunkDel:
		return screen.MarkDeleted
	case hunkNone, hunkMod:
		// handled after the switch
	}
	return screen.MarkModified
}

// DiffBarClick scrolls the diff view to the part of the file that the bar
// cell at row y stands for.
func (a *Core) DiffBarClick(t *Tab, dv *DiffView, g DiffGeom, y int) {
	if y < g.Top || y >= g.Top+g.H {
		return
	}
	dv.setTop(t.Buf, BarTarget(y-g.Top, g.H, len(dv.Rows)), g.H) // g.H is the rows of the diff; the top may lie in a deletion
}

// BarTarget is the first row to show when cell i of a bar h cells high, over
// n rows, is clicked: the one that puts the rows the cell stands for in the
// middle of the view. The diff view, plain editor and Markdown preview share it.
func BarTarget(i, h, n int) int {
	lo, _ := BarRange(i, h, n)
	return max(0, lo-h/2)
}

// TextBarClick scrolls the plain editor of t, h rows high, to the part of the
// file that the scroll bar cell i stands for. The bar counts the rows of the
// editor, the note rows among them (TextBarRows).
func (a *Core) TextBarClick(t *Tab, h, i int) {
	if i < 0 || i >= h {
		return
	}
	total, _ := a.TextBarRows(t)
	t.Buf.ScrollRow = min(lineOfRow(a.marksOn(t), len(t.Buf.Lines), BarTarget(i, h, total)), a.maxScrollRow(t, h))
}

// TextBarRows is the rows the scroll bar of the plain editor of t stands
// for: all the rows of the file, its lines and the note rows under them, and
// the row of them at the top of the view.
func (a *Core) TextBarRows(t *Tab) (total, top int) {
	notes := a.marksOn(t)
	n := len(t.Buf.Lines)
	return n + notesIn(notes, 0, n), t.Buf.ScrollRow + notesIn(notes, 0, t.Buf.ScrollRow)
}

// lineOfRow is the line of a file of n lines that row r of all its rows
// (the lines and the note rows under those in notes) belongs to.
func lineOfRow(notes map[int]string, n, r int) int {
	row := 0
	for l := range n {
		row++
		if _, ok := notes[l]; ok {
			row++
		}
		if row > r {
			return l
		}
	}
	return max(0, n-1)
}

// ---- the diff Panes ----

// BuildDiffPanes makes the Panes of the diff view of t that g lays out: the
// base and the buffer side by side when the diff is split (rows that have no
// line on one side are a Blank line there), otherwise one Pane with the
// deleted lines between the current ones. It changes nothing.
func (a *Core) BuildDiffPanes(t *Tab, dv *DiffView, g DiffGeom, o PaneOpts) []screen.Pane {
	b := t.Buf
	two := dv.split && !dv.Single
	start := dv.Start(b.ScrollRow)
	info := func(side screen.DiffSide) *screen.DiffInfo {
		diffInfo := screen.DiffInfo{Side: side, Top: start, Rows: len(dv.Rows), Hunks: dv.Hunks}
		return &diffInfo
	}

	right := textPaneHead(t, g.RightW, g.H, o)
	right.Kind = screen.KindDiff
	right.Title = screen.Title{
		Text:     a.Rel(b.Path),
		Dirty:    t.dirty(),
		Copy:     b.Path != "",
		Copied:   a.copied.justCopied(b.Path),
		ReadOnly: b.ReadOnly,
		Peer:     "",
		Added:    0,
		Deleted:  0,
		Note:     msg.Msg{Key: "", Args: nil},
		NoteWarn: false,
	}
	if f := a.Gd.FileOf(t); f != nil {
		right.Title.Added, right.Title.Deleted = f.Added, f.Deleted
	}
	right.Title.Note = a.reviewNote(t)
	right.Title.NoteWarn = a.Gd.PrShown() && a.Gd.IsStale(a.RepoPath(b.Path))
	right.Diff = info(screen.SideUnified)
	if two {
		right.Diff.Side = screen.SideNew
	}
	var leftLines []screen.Line
	leftTop := 0

	colors := t.Hl.Colors(b)
	unit := guideUnit(b, o)
	notes := a.marksOn(t)
	topOld := true
	for i := 0; i < g.H && start+i < len(dv.Rows); i++ {
		r := dv.Rows[start+i]
		if topOld && r.old >= 0 {
			leftTop, topOld = r.old, false
		}
		switch {
		case r.note:
			right.Lines = append(right.Lines, noteLine(r.noteOf, notes[r.noteOf]))
		case r.New >= 0:
			ln := textLine(b, colors, r.New, o, unit)
			if r.changed {
				kind := hunkMark(r.hunk)
				style := screen.StyleDiffAddSign
				if kind == screen.MarkModified {
					style = screen.StyleDiffModSign
				}
				m := screen.Mark{Kind: kind, Style: style}
				ln.Marks = append(ln.Marks, m)
				ln.Words = ColsOf(dv.newSpans[r.New])
			}
			right.Lines = append(right.Lines, ln)
		case two:
			right.Lines = append(right.Lines, screen.Line{
				No:     -1,
				Blank:  true,
				Spans:  nil,
				Marks:  nil,
				Diag:   nil,
				Guides: nil,
				Words:  nil,
				Indent: 0,
				Band:   "",
				Dim:    false,
				Rule:   false,
				Point:  false,
				Note:   "",
				Head:   nil,
			})
		default:
			right.Lines = append(right.Lines, dv.oldLine(r, o, unit))
		}
		if two {
			if r.old >= 0 {
				leftLines = append(leftLines, dv.oldLine(r, o, unit))
			} else {
				leftLines = append(leftLines, screen.Line{
					No:     -1,
					Blank:  true,
					Spans:  nil,
					Marks:  nil,
					Diag:   nil,
					Guides: nil,
					Words:  nil,
					Indent: 0,
					Band:   "",
					Dim:    false,
					Rule:   false,
					Point:  false,
					Note:   "",
					Head:   nil,
				})
			}
		}
	}
	// HEAD has drifted from its remote: the lines that come from HEAD are drawn gray
	dl, dr, _ := a.Gd.DriftSides()
	right.Dim = dr
	for i := range right.Lines {
		if ln := &right.Lines[i]; !ln.Blank {
			ln.Dim = dr || (dl && !two && ln.HasMark(screen.MarkDeleted))
		}
	}
	if two {
		for i := range leftLines {
			leftLines[i].Dim = dl && !leftLines[i].Blank
		}
		return []screen.Pane{a.diffLeftPane(t, dv, g, info(screen.SideOld), leftLines, leftTop, dl), right}
	}
	return []screen.Pane{right}
}

// diffLeftPane is the base side of the split diff view of t: lines from the
// row of the base at top, gray when dim.
func (a *Core) diffLeftPane(t *Tab, dv *DiffView, g DiffGeom, info *screen.DiffInfo, lines []screen.Line, top int, dim bool) screen.Pane {
	b := t.Buf
	var curLine int
	var cursors []screen.Pos
	var selections []screen.Range
	if lt := dv.Left; lt != nil { // the cursor and selection of the left side
		lp := textPaneHead(lt, g.LeftW, g.H, a.EditorOpts(lt, false).PaneOpts)
		curLine, cursors, selections = lp.CurLine, lp.Cursors, lp.Selections
	}
	return screen.Pane{
		ID: basePaneID(b.Path), Kind: screen.KindDiff,
		Title: screen.Title{
			Text:     dv.path,
			ReadOnly: true,
			Dirty:    false,
			Peer:     "",
			Copy:     false,
			Copied:   false,
			Added:    0,
			Deleted:  0,
			Note:     msg.Msg{Key: "", Args: nil},
			NoteWarn: false,
		},
		Viewport: screen.Viewport{
			Rows:  g.H,
			Cols:  max(0, g.LeftW-GutterWidthFor(len(dv.old))),
			Left:  b.ScrollCol,
			Total: len(dv.old),
			Top:   top,
		},
		Diff:       info,
		Lines:      lines,
		CurLine:    curLine,
		Cursors:    cursors,
		Selections: selections,
		Image:      nil,
		Caption:    msg.Msg{Key: "", Args: nil},
		Preview:    nil,
		Dim:        dim,
	}
}

// oldLine is the line of the base that row r shows: sourceLine, as a line
// of the buffer's side is made, with the changed parts of the line and
// marked deleted when it is part of a change.
func (dv *DiffView) oldLine(r dispRow, o PaneOpts, unit int) screen.Line {
	line := func(i int) []rune { return []rune(dv.old[i]) }
	ln := sourceLine(len(dv.old), line, lexLine(dv.old[r.old], dv.lexer), r.old, o, unit)
	ln.Words = ColsOf(dv.oldSpans[r.old])
	if r.changed {
		ln.Marks = []screen.Mark{{Kind: screen.MarkDeleted, Style: screen.StyleDiffDelSign}}
	}
	return ln
}

// ColsOf is spans as the column ranges of a screen.Line.
func ColsOf(spans []diff.Span) []screen.Cols {
	var out []screen.Cols
	for _, s := range spans {
		out = append(out, screen.Cols{Start: s.Start, End: s.End})
	}
	return out
}

// LexSpans splits text, one line, into runs of one syntax color, colored by
// LexColors as a line of a tab is. With no lexer (or when lexing fails) it is
// one run of the plain text color.
func LexSpans(text string, lex chroma.Lexer) []screen.Span {
	if lc := lexLine(text, lex); lc != nil {
		return spansOf([]rune(text), lc)
	}
	return []screen.Span{{
		Text:      text,
		Style:     "",
		Bg:        "",
		Bold:      false,
		Italic:    false,
		Underline: false,
		Strike:    false,
		Link:      "",
	}}
}

// lexLine is the per-rune colors of text, one line, lexed alone by lex; nil
// with no lexer or when lexing fails.
func lexLine(text string, lex chroma.Lexer) []string {
	if lex == nil {
		return nil
	}
	if c := LexColors(lex, ChromaStyle, []string{text}); c != nil {
		return c[0]
	}
	return nil
}

// ---- rendering ----

// afterSave refreshes what depends on the files on disk.
func (a *Core) afterSave() []Effect {
	if a.Gd.On {
		return a.ReloadChanges()
	}
	return nil
}

func (a *Core) focusChangesList() []Effect {
	if !a.Gd.On {
		return a.ToggleGitDiff()
	}
	if a.ChangesListInGUI() {
		// The list is the GUI's: ask it for the focus. When it cannot (a kisui from
		// before the request), there is no list of ours to move to.
		if a.GUI.focusChanges != nil {
			_ = a.GUI.focusChanges()
		}
		return nil
	}
	a.SetSide(true)
	return a.SetFocus(FocusChanges)
}

type prListMsg struct {
	prs   []prhost.Summary
	right string // the right side to open the pull request picked with
	err   error
}

func listPRs(root, right string) []Effect {
	return async(func() Event {
		prs, err := prhost.List(root)
		return prListMsg{prs: prs, right: right, err: err}
	})
}

// untrackedFile returns the diff of an untracked file: every line added.
func untrackedFile(abs, rel string) *diff.File {
	file := diff.File{
		NewPath: rel,
		Status:  "added",
		OldPath: "",
		Hunks:   nil,
		Added:   0,
		Deleted: 0,
	}
	f := &file
	// a symlink is not followed: git keeps the path it points to as its content
	st, err := os.Lstat(abs)
	if err != nil || st.IsDir() {
		return nil
	}
	var data []byte
	switch {
	case st.Mode()&os.ModeSymlink != 0:
		target, err := os.Readlink(abs)
		if err != nil {
			return nil
		}
		data = []byte(target)
	case !st.Mode().IsRegular():
		return nil
	default:
		const limit = 1 << 20
		if st.Size() > limit {
			f.Status = "binary"
			return f
		}
		b, ok := regular.Read(abs, limit)
		if !ok {
			// it grew past the limit, or is no longer a regular file
			f.Status = "binary"
			return f
		}
		data = b
	}
	if bytes.IndexByte(data, 0) >= 0 {
		f.Status = "binary"
		return f
	}
	text := strings.TrimSuffix(string(data), "\n")
	lines := strings.Split(text, "\n")
	var added []diff.Line
	for i, l := range lines {
		added = append(added, diff.Line{
			Kind:  diff.Add,
			Text:  l,
			NewNo: i + 1,
			OldNo: 0,
		})
	}
	f.Hunks = []diff.Hunk{{Header: fmt.Sprintf("@@ -0,0 +1,%d @@", len(lines)), Lines: added}}
	f.Added = len(lines)
	return f
}
