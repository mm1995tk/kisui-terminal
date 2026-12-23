package core

import (
	"fmt"
	"path/filepath"
	"slices"
	"strings"

	"github.com/alecthomas/chroma/v2"

	"github.com/mm1995tk/shijimi-editor/core/input"
	"github.com/mm1995tk/shijimi-editor/core/internal/base/buffer"
	"github.com/mm1995tk/shijimi-editor/core/internal/base/diff"
	"github.com/mm1995tk/shijimi-editor/core/internal/base/extcmd"
	"github.com/mm1995tk/shijimi-editor/core/internal/feature/agent"
	"github.com/mm1995tk/shijimi-editor/core/internal/feature/gitdiff"
	"github.com/mm1995tk/shijimi-editor/core/internal/port/prhost"
	"github.com/mm1995tk/shijimi-editor/core/msg"
	"github.com/mm1995tk/shijimi-editor/core/screen"
)

// Diff mode: the whole editor switches to showing changes between two sides.
// The left (before) is HEAD or the base of a pull request, the right (after)
// is the working tree or HEAD; the pairs are in gitdiff.SideCycle, and Space g x (x in
// CHANGES) goes round them. Space g h opens HEAD <- working tree, Space g p the
// pull request's base <- working tree. A header line names the two sides, the
// sidebar gains a CHANGES tree below the file tree, a changed file opens as a
// full-file diff whose right side is the live (editable) buffer, or the file
// as HEAD has it (read-only, diffhead.go) when the right side is HEAD, and a help
// line lists the keys.

// gitDiff is the state of diff mode (Core.Gd).
type gitDiff struct{ gitdiff.State }

// DiffView caches the comparison of one tab's buffer with its base.
type DiffView struct {
	gitdiff.View

	// Left is the base as a read-only tab, the one the keys act on while the
	// cursor is on the left side. It is made when that side first takes the
	// cursor (diffleft.go).
	Left *Tab
}

// ChangesLoadedMsg carries the changed files LoadChanges found.
type ChangesLoadedMsg struct{ gitdiff.Loaded }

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
	return ChangesLoadedMsg{Loaded: gitdiff.Load(gen, root, base, right, pr)}
}

// ApplyChanges shows the changed files of m, unless the diff mode moved on
// since it was asked for.
func (a *Core) ApplyChanges(m ChangesLoadedMsg) {
	if err := a.Gd.Apply(m.Loaded, a.GitTopDir()); err != nil {
		a.Status.Fail(err)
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

// CycleSides is Space g x (x in CHANGES): diff mode moves on to the next pair
// of gitdiff.SideCycle. From HEAD <- working tree it looks up the branch's pull
// request first, and stays where it is when the branch has none.
func (a *Core) CycleSides() []Effect {
	if a.single || !a.Gd.On {
		return nil
	}
	i := slices.Index(gitdiff.SideCycle, a.Gd.Sides())
	return a.openSides(gitdiff.SideCycle[(i+1)%len(gitdiff.SideCycle)], true)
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
	if pr != nil && a.Gd.Rv.Num != pr.Number {
		// another pull request: what was read or written for the last one goes.
		// Comparing with HEAD keeps it for coming back.
		a.Gd.Rv = gitdiff.Review{
			Num:     pr.Number,
			Threads: nil,
			Pending: nil,
			Viewed:  nil,
			Sync: prhost.Sync{
				Known:      false,
				Ahead:      0,
				Behind:     0,
				NotFetched: false,
			},
			Seq: 0,
		}
	}
	a.Gd.Base, a.Gd.Right, a.Gd.Pr = base, right, pr
	a.Gd.Stale, a.Gd.StaleAll, a.Gd.Drift = nil, false, HeadDrift{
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
	if rv := a.Gd.Rv; len(rv.Pending) > 0 && rv.Num != pr.Number {
		yesNo := YesNo{
			Prompt: msg.T("gd.discardcomments", rv.Num, len(rv.Pending), pr.Number),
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
	return Batch(a.showSides(BasePR, gitdiff.NormRight(right), pr), a.loadReview())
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
	out, err := extcmd.Run(a.Root, nil, "git", "status", "--porcelain")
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
			out, _ := extcmd.Run(root, nil, "git", "rev-parse", "HEAD")
			return string(out)
		}
		before := head()
		if stash {
			in := a.text(msg.T("gd.stashmsg", pr.Number))
			if _, err := extcmd.Run(root, nil, "git", "stash", "push", "-u", "-m", in); err != nil {
				return PrCheckedOutMsg{seq: seq, pr: pr, right: right, Err: err}
			}
		}
		err := prhost.Checkout(root, pr)
		if err != nil && stash {
			// put the changes back where they were, if still there
			popped := false
			if head() == before {
				_, perr := extcmd.Run(root, nil, "git", "stash", "pop")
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
	if out, err := extcmd.Run(a.Root, nil, "git", "rev-parse", "--abbrev-ref", "HEAD"); err == nil {
		a.Branch = strings.TrimSpace(string(out))
	}
	// the checkout rewrote files: reload the tabs without unsaved edits, even
	// when watching files is off
	for _, t := range a.Tabs {
		if t.Kind() == TabText && !t.dirty() && t.Buf.DiskChanged() {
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
		_, err := extcmd.Run(root, nil, "git", "pull", "--ff-only")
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
	first := slices.IndexFunc(dv.Rows, func(r gitdiff.Row) bool { return r.Changed })
	if first < 0 {
		return
	}
	row := len(dv.NewIdx) - 1
	if j := slices.IndexFunc(dv.Rows[first:], func(r gitdiff.Row) bool { return r.New >= 0 }); j >= 0 {
		row = dv.Rows[first+j].New
	}
	b := t.Buf
	b.Anchor = nil
	b.Cur = b.ClampPos(buffer.Pos{Row: row, Col: 0})
	b.ScrollRow = min(dv.ScrollFor(first-3), a.maxScrollRow(t, a.EditRows()))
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
		return max(0, a.ScreenH()-3-a.Gd.BandRows())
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

// FileOf returns the changed file shown by tab t in diff mode, or nil
// when t is shown as a plain editor.
func (g *gitDiff) FileOf(t *Tab) *diff.File {
	if !g.On || t == nil || t.Kind() != TabText || t.Buf.Path == "" || t.leftOf != nil {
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
func DiffSingle(f *diff.File) bool { return gitdiff.Single(f) }

// SplitShown reports whether the current tab's diff has a base pane.
func (a *Core) SplitShown() bool {
	return a.Gd.Split && !DiffSingle(a.Gd.FileOf(a.CurText()))
}

// DiffFor returns the up-to-date diff view of t, or nil outside diff mode. It
// keeps the view on t (t.Dv), made again when it is out of date: the front
// end calls it before drawing (fit) and on keys; drawing reads DiffOf.
func (a *Core) DiffFor(t *Tab) *DiffView {
	f := a.Gd.FileOf(t)
	if f == nil {
		return nil
	}
	if !a.Gd.baseFresh(t.Dv, f) {
		t.Dv = a.newDiffView(f)
	}
	dv := t.Dv
	if !a.diffBuilt(dv, t) {
		dv.Build(t.Buf, a.Gd.Split, a.under(t), a.marks.Gen())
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
	if dv := t.Dv; a.Gd.baseFresh(dv, f) && a.diffBuilt(dv, t) {
		return dv
	}
	dv := a.newDiffView(f)
	dv.Build(t.Buf, a.Gd.Split, a.under(t), a.marks.Gen())
	return dv
}

// baseFresh reports whether dv (nil: none) compares against the base of
// the changed file f as diff mode has it now.
func (g *gitDiff) baseFresh(dv *DiffView, f *diff.File) bool {
	return dv != nil && dv.Rev == g.Rev && dv.Single == DiffSingle(f)
}

// diffBuilt reports whether dv's rows are built from t's buffer as it is, for
// the layout (split or unified) diff mode has now and with the marks and the
// bubble of the pointing as they are.
func (a *Core) diffBuilt(dv *DiffView, t *Tab) bool {
	a.markList() // reads the marks when they were not yet, which moves markGen
	return dv.Built(t.Buf.Version, a.Gd.Split, a.marks.Gen(), a.bubbleRoom(t))
}

// newDiffView is the diff view of the changed file f against the compared
// revision, not built yet.
func (a *Core) newDiffView(f *diff.File) *DiffView {
	dv := DiffView{View: gitdiff.NewView(f, a.Gd.Rev, a.GitTopDir()), Left: nil}
	return &dv
}

// ensureVisible scrolls b, the buffer of the file, so the cursor is on screen, counting the rows
// that exist only on the base side.
func (dv *DiffView) ensureVisible(b *buffer.Buffer, w, h int) {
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

// BarClick scrolls the diff view, laid out by g, of the buffer b to the part
// of the file that the bar cell at row y stands for.
func (dv *DiffView) BarClick(b *buffer.Buffer, g DiffGeom, y int) {
	if y < g.Top || y >= g.Top+g.H {
		return
	}
	dv.SetTop(b, BarTarget(y-g.Top, g.H, len(dv.Rows)), g.H) // g.H is the rows of the diff; the top may lie in a deletion
}

// TextBarClick scrolls the plain editor of t, h rows high, to the part of the
// file that the scroll bar cell i stands for. The bar counts the rows of the
// editor, those that hang under its lines among them (TextBarRows).
func (a *Core) TextBarClick(t *Tab, h, i int) {
	if i < 0 || i >= h {
		return
	}
	total, _ := a.TextBarRows(t)
	t.Buf.ScrollRow = min(lineOfRow(a.under(t), len(t.Buf.Lines), BarTarget(i, h, total)), a.maxScrollRow(t, h))
}

// TextBarRows is the rows the scroll bar of the plain editor of t stands
// for: all the rows of the file, its lines and the rows that hang under them, and
// the row of them at the top of the view.
func (a *Core) TextBarRows(t *Tab) (total, top int) {
	under := a.under(t)
	n := len(t.Buf.Lines)
	return n + under.In(0, n), t.Buf.ScrollRow + under.In(0, t.Buf.ScrollRow)
}

// lineOfRow is the line of a file of n lines that row r of all its rows
// (the lines and the rows of under below them) belongs to.
func lineOfRow(under agent.Under, n, r int) int {
	row := 0
	for l := range n {
		row += 1 + under.At(l)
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
	two := dv.Split && !dv.Single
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
	block := paneBlock(b, colors, o)
	var leftBlock *guideBlock // of the cursor of the left side
	if lt := dv.Left; two && lt != nil {
		lo := a.EditorOpts(lt, false).PaneOpts
		lo.IndentGuides = o.IndentGuides
		leftBlock = paneBlock(lt.Buf, lt.Hl.Colors(lt.Buf), lo)
	}
	lastNew := -1 // the last line of the buffer before the row
	for i := min(start, len(dv.Rows)) - 1; i >= 0 && lastNew < 0; i-- {
		lastNew = dv.Rows[i].New // -1 on a row that has none
	}
	notes := a.marksOn(t)
	topOld := true
	for i := 0; i < g.H && start+i < len(dv.Rows); i++ {
		r := dv.Rows[start+i]
		if topOld && r.Old >= 0 {
			leftTop, topOld = r.Old, false
		}
		switch {
		case r.Note:
			right.Lines = append(right.Lines, noteLine(r.NoteOf, notes[r.NoteOf]))
		case r.New >= 0:
			ln := textLine(b, colors, r.New, o, unit)
			lastNew = r.New
			if block.has(r.New) {
				block.brighten(&ln)
			}
			if r.Changed {
				kind := gitdiff.HunkMark(r.Hunk)
				style := screen.StyleDiffAddSign
				if kind == screen.MarkModified {
					style = screen.StyleDiffModSign
				}
				m := screen.Mark{Kind: kind, Style: style}
				ln.Marks = append(ln.Marks, m)
				ln.Words = ColsOf(dv.NewSpans[r.New])
			}
			right.Lines = append(right.Lines, ln)
		case two || r.Bubble: // the bubble is drawn over its rows
			right.Lines = append(right.Lines, blankLine())
		default:
			ln := oldLine(dv, r, o, unit)
			// a deleted line does not cut the bright guide of the lines around it
			if block.has(lastNew) || block.has(lastNew+1) {
				block.brighten(&ln)
			}
			right.Lines = append(right.Lines, ln)
		}
		if two {
			if r.Old >= 0 {
				ln := oldLine(dv, r, o, unit)
				if leftBlock.has(r.Old) {
					leftBlock.brighten(&ln)
				}
				leftLines = append(leftLines, ln)
			} else {
				leftLines = append(leftLines, blankLine())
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
			Text:     dv.Path,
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
			Cols:  max(0, g.LeftW-GutterWidthFor(len(dv.Old))),
			Left:  b.ScrollCol,
			Total: len(dv.Old),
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
func oldLine(dv *DiffView, r gitdiff.Row, o PaneOpts, unit int) screen.Line {
	line := func(i int) []rune { return []rune(dv.Old[i]) }
	ln := sourceLine(len(dv.Old), line, lexLine(dv.Old[r.Old], dv.Lexer), r.Old, o, unit)
	ln.Words = ColsOf(dv.OldSpans[r.Old])
	if r.Changed {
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
