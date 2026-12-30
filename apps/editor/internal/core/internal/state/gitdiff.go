package state

import (
	"path/filepath"
	"strings"

	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/core/internal/external/prhost"
	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/core/internal/feature/gitdiff"
	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/core/internal/feature/palette"
	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/core/internal/feature/regions"
	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/core/internal/keys"
	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/core/internal/msg"
	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/core/internal/protocol/prdata"
	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/core/internal/screen/view"
	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/core/internal/shape"
	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/core/internal/system/extcmd"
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
			a.review.Show(a.desk.Diff().Pr())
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
	prompt := msg.T3(dict.Dict.DiffDiscardComments, a.review.Num(), n, num)
	switch {
	case writing:
		prompt = msg.T2(dict.Dict.DiffDiscardWriting, a.review.Num(), num)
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
	if m.Seq == a.desk.Diff().PrSeq() && m.Err == nil && a.review.WroteSinceLeaving() {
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
	s := a.review.Sync()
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
	if t := a.CurText(); t != nil {
		a.desk.ShowFirstChange(t, a.sight(t))
	}
	return a.SetFocus(regions.FocusEditor)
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

// afterSave refreshes what depends on the files on disk.
func (a *State) afterSave() []Effect {
	if a.desk.Diff().On() {
		return a.ReloadChanges()
	}
	return nil
}

func (a *State) focusChangesList() []Effect {
	if !a.desk.Diff().On() {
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
