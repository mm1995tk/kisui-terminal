package state

import (
	"path/filepath"
	"strings"

	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/core/internal/color/style"
	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/core/internal/color/syntax"
	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/core/internal/desk"
	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/core/internal/external/prhost"
	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/core/internal/feature/gitdiff"
	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/core/internal/feature/palette"
	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/core/internal/feature/regions"
	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/core/internal/keys"
	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/core/internal/msg"
	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/core/internal/protocol/prdata"
	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/core/internal/screen/frame"
	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/core/internal/screen/guide"
	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/core/internal/screen/hang"
	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/core/internal/screen/textline"
	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/core/internal/screen/view"
	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/core/internal/shape"
	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/core/internal/system/extcmd"
	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/core/internal/text/buffer"
	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/core/internal/text/diff"
	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/dict"
)

// Diff mode: the whole editor switches to showing changes between two sides.
// The left (before) is HEAD or the base of a pull request, the right (after)
// is the working tree or HEAD; the pairs are in gitdiff.SideCycle, and Space g x (x in
// CHANGES) goes round them. Space g h opens HEAD <- working tree, Space g p the
// pull request's base <- working tree. A header line names the two sides, the
// sidebar gains a CHANGES tree below the file tree, a changed file opens as a
// full-file diff whose right side is the live (editable) buffer, or the file
// as HEAD has it (read-only) when the right side is HEAD, and a help
// line lists the keys. The mode itself (the sides, the list, the lookups of the
// pull request) is internal/core/internal/feature/gitdiff; here is what it needs of the
// tabs, the focus and git, and what it asks for in return is done.

// diffDid does what the outcomes of diff mode ask of the editor.
func (a *State) diffDid(outcomes []gitdiff.Outcome) []Effect {
	var effs []Effect
	for _, o := range outcomes {
		switch o := o.(type) {
		case gitdiff.Opened:
			a.review.Show(a.desk.Diff().Pr)
			a.SetSide(true)
			a.desk.Follow()
		case gitdiff.Closed:
			a.review.CloseCard()
			if a.regions.Focus() == regions.FocusChanges {
				a.SetFocus(regions.FocusExplorer)
			}
			a.desk.Follow()
		case gitdiff.Crossed:
			a.editKeys.BackToNormal()
			a.CloseCompletion()
			a.desk.Follow()
		case gitdiff.Follow:
			a.desk.Follow()
		case gitdiff.Read:
			root := a.root
			effs = append(effs, async(func() Event { return LoadSides(o.Gen, root, o.Base, o.Right, o.PR) })...)
		case gitdiff.ReadReview:
			effs = append(effs, a.loadReview()...)
		case gitdiff.FindBranchPR:
			root, branch := a.root, a.repo.Branch
			effs = append(effs, async(func() Event {
				prs, err := prhost.OfBranch(root, branch)
				return branchPRsMsg{Seq: o.Seq, PRs: prs, Right: o.Right, Quiet: o.Quiet, Err: err}
			})...)
		case gitdiff.FindPR:
			root := a.root
			effs = append(effs, async(func() Event { return PrFoundMsg(o.Found(prhost.View(root, o.Num))) })...)
		case gitdiff.ListPRs:
			effs = append(effs, listPRs(a.root, o.Right)...)
		case gitdiff.PickPR:
			a.status.Clear()
			items := make([]palette.Item, len(o.Rows))
			for i, r := range o.Rows {
				items[i] = palette.Item{Label: r.Label, Detail: r.Detail, About: nil}
			}
			effs = append(effs, a.pal.Pick(msg.T(dict.Dict.DiffPRs), items, func(i int) []Effect {
				return a.diffDid(a.desk.Diff().Picked(o.Rows[i]))
			})...)
		case gitdiff.Found:
			a.status.Clear()
			effs = append(effs, a.openFoundPR(o)...)
		case gitdiff.Switch:
			effs = append(effs, a.switchToPR(o)...)
		case gitdiff.Checkout:
			effs = append(effs, a.checkOut(o)...)
		case gitdiff.Pull:
			root := a.root
			effs = append(effs, async(func() Event {
				_, err := extcmd.Run(root, nil, "git", "pull", "--ff-only")
				return prPulledMsg{Seq: o.Seq, Err: err}
			})...)
		case gitdiff.Chosen:
			effs = append(effs, a.openChosen(o)...)
		case gitdiff.Notice:
			a.status.Say(o.Msg, o.Bad)
		}
	}
	return effs
}

// ChangesLoadedMsg carries the changed files LoadChanges found.
type ChangesLoadedMsg struct{ gitdiff.Loaded }

// PrFoundMsg reports the pull request looked up to compare with.
type PrFoundMsg gitdiff.PRFound

// branchPRsMsg reports the open pull requests of the current branch.
type branchPRsMsg gitdiff.BranchPRs

// ReloadChanges recomputes the CHANGES list for the current sides. The list
// on screen stays as it is until the result arrives; only ShowDiff marks it
// as loading.
func (a *State) ReloadChanges() []Effect { return a.diffDid(a.desk.Diff().Reload()) }

// LoadChanges lists the files of the working tree changed against base (or
// the pull request pr), for the diff mode of generation gen.
func LoadChanges(gen int, root, base string, pr *prdata.Info) Event {
	return LoadSides(gen, root, base, gitdiff.RightWork, pr)
}

// LoadSides lists the files changed from base (or the base of the pull
// request pr) to right (the working tree, or HEAD), for the diff mode of
// generation gen. Files git does not track are changes of the working tree
// only.
func LoadSides(gen int, root, base, right string, pr *prdata.Info) Event {
	return ChangesLoadedMsg{Loaded: gitdiff.Load(gen, root, base, right, pr)}
}

// ApplyChanges shows the changed files of m, unless the diff mode moved on
// since it was asked for.
func (a *State) ApplyChanges(m ChangesLoadedMsg) {
	a.diffDid(a.desk.Diff().Apply(m.Loaded, a.desk.Top()))
}

// ---- mode switch ----

// OpenDiff handles Space g h (base HEAD) and Space g p (base PR): it opens diff
// mode, HEAD <- working tree or the pull request's base <- working tree. It
// reloads the list when the left side already is base (Space g q closes the
// mode), and otherwise switches to that pair.
func (a *State) OpenDiff(base string) []Effect {
	if a.single {
		return nil
	}
	return a.diffDid(a.desk.Diff().Open(base))
}

// CycleSides is Space g x (x in CHANGES): diff mode moves on to the next pair
// of gitdiff.SideCycle. From HEAD <- working tree it looks up the branch's pull
// request first, and stays where it is when the branch has none.
func (a *State) CycleSides() []Effect {
	if a.single {
		return nil
	}
	return a.diffDid(a.desk.Diff().Cycle())
}

// diffWithHead opens diff mode against HEAD, or refreshes it when it is
// already showing HEAD.
func (a *State) diffWithHead() []Effect { return a.diffDid(a.desk.Diff().Open(gitdiff.BaseHead)) }

// ToggleGitDiff opens diff mode against HEAD, or closes it.
func (a *State) ToggleGitDiff() []Effect { return a.diffDid(a.desk.Diff().Toggle()) }

// ShowDiff opens the diff mode of the working tree against base (or the pull
// request pr).
func (a *State) ShowDiff(base string, pr *prdata.Info) []Effect {
	return a.diffDid(a.desk.Diff().Show(base, gitdiff.RightWork, pr))
}

func (a *State) closeDiff() []Effect { return a.diffDid(a.desk.Diff().Close()) }

// HandlePRFound takes the pull request that was looked up.
func (a *State) HandlePRFound(m PrFoundMsg) []Effect {
	return a.diffDid(a.desk.Diff().TakePR(gitdiff.PRFound(m)))
}

// openFoundPR opens the pull request that was looked up, once the person agrees
// to lose the comments written for another one and says whether the folder is
// trusted.
func (a *State) openFoundPR(o gitdiff.Found) []Effect {
	open := func() []Effect { return a.diffDid(a.desk.Diff().OpenFound(o, a.repo.Branch)) }
	// opening it fetches the pull request (or checks out its branch), and git
	// fetch runs as the folder's .git/config says: a folder that is not
	// trusted is asked about first. Not trusted, it opens without fetching.
	proceed := func() []Effect {
		if !a.trust.AsksForPR(a.root) {
			return open()
		}
		a.askTrustForPR(open)
		return nil
	}
	num := o.PR.Number
	return a.unlessUnsent(num, proceed, func() []Effect { a.status.Info(msg.T1(dict.Dict.DiffCancelOpen, num)); return nil })
}

// unlessUnsent goes on to open pull request num, once the person agrees to lose
// what they wrote for another one and did not send; stay follows when they do
// not. While something is being written the question waits: the comment editor
// has the keys until it closes.
func (a *State) unlessUnsent(num int, open, stay func() []Effect) []Effect {
	n, writing := a.review.Discards(num)
	prompt := msg.T3(dict.Dict.DiffDiscardComments, a.review.Num, n, num)
	switch {
	case writing:
		prompt = msg.T2(dict.Dict.DiffDiscardWriting, a.review.Num, num)
	case n == 0:
		return open()
	}
	a.ask.Open(Question{
		Prompt: prompt,
		Yes:    msg.T(dict.Dict.ConfirmOpen),
		No:     msg.T(dict.Dict.ConfirmKeep),
		OnYes:  open,
		OnNo:   stay,

		Discards: false,
	})
	return nil
}

// switchToPR checks out the branch of pr with `gh pr checkout`, first asking
// to stash uncommitted changes, then opens it.
func (a *State) switchToPR(o gitdiff.Switch) []Effect {
	pr := o.PR
	if a.gitRestricted() {
		a.status.Fail(msg.Err1(dict.Dict.DiffUntrustedSwitch, pr.Number))
		return nil
	}
	if n := a.dirtyCount(); n > 0 {
		a.status.Fail(msg.Err2(dict.Dict.DiffSaveSwitch, n, pr.Number))
		return nil
	}
	out, err := extcmd.Run(a.root, nil, "git", "status", "--porcelain")
	if err != nil {
		a.status.Fail(err)
		return nil
	}
	if strings.TrimSpace(string(out)) == "" {
		return a.CheckoutPR(pr, false, o.Right)
	}
	a.ask.Open(Question{
		Prompt: msg.T(dict.Dict.DiffAskStash),
		Yes:    msg.T(dict.Dict.ConfirmStash),
		No:     msg.T(dict.Dict.ConfirmStay),
		OnYes:  func() []Effect { return a.CheckoutPR(pr, true, o.Right) },
		OnNo:   func() []Effect { a.status.Info(msg.T1(dict.Dict.DiffCancelSwitch, pr.Number)); return nil },

		Discards: false,
	})
	return nil
}

// PrCheckedOutMsg reports the end of switching to a pull request's branch.
type PrCheckedOutMsg gitdiff.CheckedOut

// CheckoutPR checks out the branch of pr, stashing the changes first when stash
// is set, to open it with right as the right side.
func (a *State) CheckoutPR(pr *prdata.Info, stash bool, right string) []Effect {
	if a.gitRestricted() {
		// neither the stash nor the checkout would run
		a.status.Fail(msg.Err1(dict.Dict.DiffUntrustedSwitch, pr.Number))
		return nil
	}
	return a.diffDid(a.desk.Diff().Checkout(pr, stash, right))
}

// checkOut runs the checkout o: the changes stashed first when it asks for
// that, and put back when the checkout fails.
func (a *State) checkOut(o gitdiff.Checkout) []Effect {
	a.review.Leave()
	root, pr := a.root, o.PR
	ended := func(err error) Event {
		return PrCheckedOutMsg{Seq: o.Seq, PR: pr, Right: o.Right, Err: err}
	}
	return async(func() Event {
		head := func() string {
			out, _ := extcmd.Run(root, nil, "git", "rev-parse", "HEAD")
			return string(out)
		}
		before := head()
		if o.Stash {
			in := dict.Current().DiffStashMsg(pr.Number)
			if _, err := extcmd.Run(root, nil, "git", "stash", "push", "-u", "-m", in); err != nil {
				return ended(err)
			}
		}
		err := prhost.Checkout(root, pr)
		if err != nil && o.Stash {
			// put the changes back where they were, if still there
			popped := false
			if head() == before {
				_, perr := extcmd.Run(root, nil, "git", "stash", "pop")
				popped = perr == nil
			}
			if !popped {
				err = msg.Err2(dict.Dict.DiffStashed, err, pr.Number)
			}
		}
		return ended(err)
	})
}

// HandlePRCheckedOut takes the result of CheckoutPR. The folder is what the
// checkout has made of it, also when diff mode did not wait for it.
func (a *State) HandlePRCheckedOut(m PrCheckedOutMsg) []Effect {
	a.refreshBranch()
	end := gitdiff.CheckedOut(m)
	open := func() []Effect { return a.diffDid(a.desk.Diff().TakeCheckout(end, a.repo.Branch)) }
	if m.Seq == a.desk.Diff().PrSeq && m.Err == nil && a.review.WroteSinceLeaving() {
		// what was not sent by then was asked about before the switch
		return a.unlessUnsent(m.PR.Number, open, func() []Effect {
			return a.diffDid(a.desk.Diff().StayAfterCheckout(end, a.repo.Branch))
		})
	}
	return open()
}

// refreshBranch rereads the branch name and what depends on the checkout.
func (a *State) refreshBranch() {
	a.repo.ReadBranch(a.root)
	a.deskDid(a.desk.Reload()) // the checkout rewrote files, which counts also when watching files is off
	a.explorer.Refresh()
	a.explorer.LoadGitStatus()
}

// prPulledMsg reports the end of `git pull` for r.
type prPulledMsg gitdiff.Pulled

// ReloadPR handles r with a pull request shown: it pulls first when only
// the pull request has moved on. In a folder that is not trusted it does not
// pull (git pull runs as the repository's config says).
func (a *State) ReloadPR() []Effect {
	s := a.review.Sync
	return a.diffDid(a.desk.Diff().RefreshPR(s.Known && s.Behind > 0 && s.Ahead == 0 && !a.gitRestricted()))
}

func (a *State) handlePRPulled(m prPulledMsg) []Effect {
	if m.Err == nil {
		a.refreshBranch()
	}
	return a.diffDid(a.desk.Diff().TakePull(gitdiff.Pulled(m)))
}

// prPicker lists the repository's pull requests to compare with.
func (a *State) prPicker() []Effect { return a.diffDid(a.desk.Diff().AskPR()) }

// toggleSplit switches the diff view between side by side and unified.
func (a *State) toggleSplit() { a.diffDid(a.desk.Diff().ToggleSplit()) }

// PressDiffHeader is a press on the header of the current diff: it switches the two
// layouts, unless the file has only one side to show.
func (a *State) PressDiffHeader() {
	if !gitdiff.Single(a.desk.DiffFileOf(a.Cur())) {
		a.toggleSplit()
	}
}

// ---- opening files from the list ----

// OpenChange opens the changed file f in the diff view, at its first change.
func (a *State) OpenChange(f *diff.File) []Effect { return a.diffDid(a.desk.Diff().Choose(f)) }

func (a *State) openChosen(o gitdiff.Chosen) []Effect {
	a.desk.MarkJump(a.Cur()) // Ctrl+O goes back, also in a file that was open already
	if !a.OpenFile(filepath.Join(a.desk.Top(), o.Path)) {
		return nil
	}
	a.showFirstChange(a.CurText())
	return a.SetFocus(regions.FocusEditor)
}

// showFirstChange puts the cursor on the first change of t, with a few rows
// above it on screen. A change that only deletes lines puts the cursor on
// the line after it.
func (a *State) showFirstChange(t *desk.Tab) {
	dv := a.DiffFor(t)
	if dv == nil {
		return
	}
	line, row, ok := dv.FirstChange()
	if !ok {
		return
	}
	b := t.Buf
	b.GotoLine(line + 1)
	b.ScrollRow = min(dv.ScrollFor(row-3), a.maxScrollRow(t, a.regions.Sizes().EditRows))
	a.desk.Follow()
}

func (a *State) handleChangesKey(msg keys.Key) []Effect {
	key := msg.String()
	if a.editKeys.InSpaceTree() {
		return a.spaceKey(key)
	}
	effs, _ := a.areaKey(regions.AreaChanges, key)
	return effs
}

// SplitShown reports whether the current tab's diff has a base pane.
func (a *State) SplitShown() bool { return a.desk.Diff().SplitShown(a.desk.DiffFileOf(a.CurText())) }

// ---- the change bar ----

// TextBarClick scrolls the plain editor of t, h rows high, to the part of the
// file that the scroll bar cell i stands for. The bar counts the rows of the
// editor, those that hang under its lines among them (TextBarRows).
func (a *State) TextBarClick(t *desk.Tab, h, i int) {
	if i < 0 || i >= h {
		return
	}
	total, _ := a.TextBarRows(t)
	t.Buf.ScrollRow = min(lineOfRow(a.under(t), len(t.Buf.Lines), gitdiff.BarTarget(i, h, total)), a.maxScrollRow(t, h))
}

// TextBarRows is the rows the scroll bar of the plain editor of t stands
// for: all the rows of the file, its lines and the rows that hang under them, and
// the row of them at the top of the view.
func (a *State) TextBarRows(t *desk.Tab) (total, top int) {
	under := a.under(t)
	n := len(t.Buf.Lines)
	return n + under.In(0, n), t.Buf.ScrollRow + under.In(0, t.Buf.ScrollRow)
}

// lineOfRow is the line of a file of n lines that row r of all its rows
// (the lines and the rows of under below them) belongs to.
func lineOfRow(under hang.Rows, n, r int) int {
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
func (a *State) BuildDiffPanes(t *desk.Tab, dv *desk.DiffView, g frame.DiffGeom, o PaneOpts) []Pane {
	top := dv.Start(t.Buf.ScrollRow)
	return a.buildDiffPanes(t, dv, g, o, frame.RowRange{From: top, To: top + g.H})
}

// buildDiffPanes is BuildDiffPanes with the display rows in hold for the lines
// of its Panes.
func (a *State) buildDiffPanes(t *desk.Tab, dv *desk.DiffView, g frame.DiffGeom, o PaneOpts, hold frame.RowRange) []Pane {
	b := t.Buf
	two := dv.Split && !dv.Single
	start := hold.From
	info := func(side gitdiff.DiffSide) *gitdiff.DiffInfo {
		diffInfo := gitdiff.DiffInfo{Side: side, Top: dv.Start(b.ScrollRow), Rows: len(dv.Rows), Hunks: dv.Hunks}
		return &diffInfo
	}

	right := textPaneHead(t, g.RightW, g.H, o)
	right.Kind = KindDiff
	right.Title = shape.Title{
		Text:     a.Rel(b.Path),
		Dirty:    t.Dirty(),
		Copy:     b.Path != "",
		Copied:   a.copied.justCopied(b.Path),
		ReadOnly: b.ReadOnly,
		Peer:     "",
		Added:    0,
		Deleted:  0,
		Note:     msg.S(""),
		NoteWarn: false,
	}
	if f := a.desk.DiffFileOf(t); f != nil {
		right.Title.Added, right.Title.Deleted = f.Added, f.Deleted
	}
	right.Title.Note = a.reviewNote(t)
	right.Title.NoteWarn = a.desk.Diff().PrShown() && a.desk.Diff().IsStale(a.RepoPath(b.Path))
	side := gitdiff.SideUnified
	if two {
		side = gitdiff.SideNew
	}
	right.Diff = info(side)
	var leftLines []textline.Line
	leftTop := 0

	colors := t.Syntax().Colors(b)
	view := o.view(b)
	block := paneBlock(b, colors, o)
	var leftBlock *guide.Block // of the cursor of the left side
	if lt := dv.Left; two && lt != nil {
		lo := a.EditorOpts(lt, false).PaneOpts
		lo.IndentGuides = o.IndentGuides
		leftBlock = paneBlock(lt.Buf, lt.Syntax().Colors(lt.Buf), lo)
	}
	lastNew := -1 // the last line of the buffer before the row
	for i := min(start, len(dv.Rows)) - 1; i >= 0 && lastNew < 0; i-- {
		lastNew = dv.Rows[i].New // -1 on a row that has none
	}
	notes := a.marksOn(t)
	topOld := true
	for i := 0; start+i < min(hold.To, len(dv.Rows)); i++ {
		r := dv.Rows[start+i]
		if topOld && r.Old >= 0 {
			leftTop, topOld = r.Old, false
		}
		switch {
		case r.Note:
			right.Lines = append(right.Lines, textline.Note(r.NoteOf, notes[r.NoteOf]))
		case r.New >= 0:
			ln := view.Line(b, colors, r.New)
			lastNew = r.New
			if block.Has(r.New) {
				ln.Brighten(block)
			}
			if r.Changed {
				kind := gitdiff.HunkMark(r.Hunk)
				sign := style.StyleDiffAddSign
				if kind == style.MarkModified {
					sign = style.StyleDiffModSign
				}
				m := style.Mark{Kind: kind, Style: sign}
				ln.Marks = append(ln.Marks, m)
				ln.Words = ColsOf(dv.NewSpans[r.New])
			}
			right.Lines = append(right.Lines, ln)
		case two || r.Bubble: // the bubble is drawn over its rows
			right.Lines = append(right.Lines, textline.Blank())
		default:
			ln := oldLine(dv, r, view.Unit)
			// a deleted line does not cut the bright guide of the lines around it
			if block.Has(lastNew) || block.Has(lastNew+1) {
				ln.Brighten(block)
			}
			right.Lines = append(right.Lines, ln)
		}
		if two {
			if r.Old >= 0 {
				ln := oldLine(dv, r, view.Unit)
				if leftBlock.Has(r.Old) {
					ln.Brighten(leftBlock)
				}
				leftLines = append(leftLines, ln)
			} else {
				leftLines = append(leftLines, textline.Blank())
			}
		}
	}
	// HEAD has drifted from its remote: the lines that come from HEAD are drawn gray
	dl, dr, _ := a.desk.Diff().DriftSides()
	right.Dim = dr
	for i := range right.Lines {
		if ln := &right.Lines[i]; !ln.Blank {
			ln.Dim = dr || (dl && !two && ln.HasMark(style.MarkDeleted))
		}
	}
	if two {
		for i := range leftLines {
			leftLines[i].Dim = dl && !leftLines[i].Blank
		}
		return []Pane{a.diffLeftPane(t, dv, g, info(gitdiff.SideOld), leftLines, leftTop, dl), right}
	}
	return []Pane{right}
}

// diffLeftPane is the base side of the split diff view of t: lines from the
// row of the base at top, gray when dim.
func (a *State) diffLeftPane(t *desk.Tab, dv *desk.DiffView, g frame.DiffGeom, info *gitdiff.DiffInfo, lines []textline.Line, top int, dim bool) Pane {
	b := t.Buf
	var curLine int
	var cursors []buffer.Pos
	var selections []Range
	if lt := dv.Left; lt != nil { // the cursor and selection of the left side
		lp := textPaneHead(lt, g.LeftW, g.H, a.EditorOpts(lt, false).PaneOpts)
		curLine, cursors, selections = lp.CurLine, lp.Cursors, lp.Selections
	}
	return Pane{
		ID: basePaneID(b.Path), Kind: KindDiff,
		Title: shape.Title{
			Text:     dv.Path,
			ReadOnly: true,
			Dirty:    false,
			Peer:     "",
			Copy:     false,
			Copied:   false,
			Added:    0,
			Deleted:  0,
			Note:     msg.S(""),
			NoteWarn: false,
		},
		Viewport: style.Viewport{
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
		Caption:    msg.S(""),
		Preview:    nil,
		Dim:        dim,
	}
}

// oldLine is the line of the base that row r shows: textline.Source, as a line
// of the buffer's side is made, with the changed parts of the line and
// marked deleted when it is part of a change.
func oldLine(dv *desk.DiffView, r gitdiff.Row, unit int) textline.Line {
	line := func(i int) []rune { return []rune(dv.Old[i]) }
	ln := textline.Source(len(dv.Old), line, syntax.Line(dv.Old[r.Old], dv.Lexer), r.Old, unit)
	ln.Words = ColsOf(dv.OldSpans[r.Old])
	if r.Changed {
		ln.Marks = []style.Mark{{Kind: style.MarkDeleted, Style: style.StyleDiffDelSign}}
	}
	return ln
}

// ColsOf is spans as the column ranges of a PaneLine.
func ColsOf(spans []diff.Span) []textline.Cols {
	var out []textline.Cols
	for _, s := range spans {
		out = append(out, textline.Cols{Start: s.Start, End: s.End})
	}
	return out
}

// ---- rendering ----

// afterSave refreshes what depends on the files on disk.
func (a *State) afterSave() []Effect {
	if a.desk.Diff().On {
		return a.ReloadChanges()
	}
	return nil
}

func (a *State) focusChangesList() []Effect {
	if !a.desk.Diff().On {
		return a.ToggleGitDiff()
	}
	a.SetSide(true)
	return a.SetFocus(regions.FocusChanges)
}

// prListMsg reports the open pull requests of the repository.
type prListMsg gitdiff.PRList

func listPRs(root, right string) []Effect {
	return async(func() Event {
		prs, err := prhost.List(root)
		return prListMsg{PRs: prs, Right: right, Err: err}
	})
}

// diffRows is the rows of text the diff view shows in an editor editH rows
// high. Its heading is in the place of the title row, so it takes none of them.
func diffRows(editH int) int { return max(0, editH) }

// diffKeys is what the keys of diff mode are listed from.
func (a *State) diffKeys() shape.DiffKeys {
	f := a.desk.DiffFileOf(a.Cur())
	return shape.DiffKeys{
		Diff: a.desk.Diff(), Mark: a.MarkHint(), OnList: a.regions.Focus() == regions.FocusChanges,
		Layouts: f != nil && !gitdiff.Single(f), // with no diff, or one pane, there is no button to switch the layouts
	}
}

// DiffKeys is the keys of diff mode for a UI that has buttons for the rest.
func (a *State) DiffKeys() []view.Hint { return a.diffKeys().Hints() }
