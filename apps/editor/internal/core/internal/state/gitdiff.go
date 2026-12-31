package state

import (
	"path/filepath"

	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/core/internal/feature/gitdiff"
	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/core/internal/feature/regions"
	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/core/internal/keys"
	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/core/internal/protocol/prdata"
	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/core/internal/screen/view"
	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/core/internal/shape"
	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/core/internal/text/diff"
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
// tabs and the focus, and what follows from it in them is done.

// ReloadChanges recomputes the CHANGES list for the current sides. The list
// on screen stays as it is until the result arrives; only ShowDiff marks it
// as loading.
func (a *State) ReloadChanges() []Effect { return a.diffDid(a.desk.Diff().Reload()) }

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

// prPicker lists the repository's pull requests to compare with.
func (a *State) prPicker() []Effect { return a.diffDid(a.desk.Diff().AskPR()) }

// toggleSplit switches the diff view between side by side and unified.
func (a *State) toggleSplit() { a.diffDid(a.desk.Diff().ToggleSplit()) }

// PressDiffHeader is a press on the header of the current diff: it switches the two
// layouts, unless the file has only one side to show.
func (a *State) PressDiffHeader() {
	if !gitdiff.Single(a.desk.DiffFileOf(a.desk.Cur())) {
		a.toggleSplit()
	}
}

// ---- opening files from the list ----

// OpenChange opens the changed file f in the diff view, at its first change.
func (a *State) OpenChange(f *diff.File) []Effect { return a.diffDid(a.desk.Diff().Choose(f)) }

func (a *State) openChosen(o gitdiff.Chosen) []Effect {
	a.desk.MarkJump(a.desk.Cur()) // Ctrl+O goes back, also in a file that was open already
	if !a.OpenFile(filepath.Join(a.desk.Top(), o.Path)) {
		return nil
	}
	if t := a.desk.CurText(); t != nil {
		a.desk.ShowFirstChange(t, a.texts().Sight(t))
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

// splitShown reports whether the current tab's diff has a base pane.
func (a *State) splitShown() bool {
	return a.desk.Diff().SplitShown(a.desk.DiffFileOf(a.desk.CurText()))
}

func (a *State) focusChangesList() []Effect {
	if !a.desk.Diff().On() {
		return a.ToggleGitDiff()
	}
	a.SetSide(true)
	return a.SetFocus(regions.FocusChanges)
}

// diffKeys is what the keys of diff mode are listed from.
func (a *State) diffKeys() shape.DiffKeys {
	f := a.desk.DiffFileOf(a.desk.Cur())
	return shape.DiffKeys{
		Diff: a.desk.Diff(), Mark: a.markHint(), OnList: a.regions.Focus() == regions.FocusChanges,
		Layouts: f != nil && !gitdiff.Single(f), // with no diff, or one pane, there is no button to switch the layouts
	}
}

// DiffKeys is the keys of diff mode for a UI that has buttons for the rest.
func (a *State) DiffKeys() []view.Hint { return a.diffKeys().Hints() }

// diffOperations is the operations on diff mode.
var diffOperations = operations{
	"toggle_diff_pr":    func(a *State) []Effect { return a.OpenDiff(gitdiff.BasePR) },
	"toggle_diff_split": quiet((*State).toggleSplit),
	"focus_changes":     (*State).focusChangesList,
}
