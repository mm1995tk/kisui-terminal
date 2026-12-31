package state

import (
	"path/filepath"

	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/core/internal/desk"
	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/core/internal/event"
	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/core/internal/feature/gitdiff"
	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/core/internal/feature/regions"
	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/core/internal/feature/statusline"
	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/core/internal/flow/agentlink"
	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/core/internal/keys"
	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/core/internal/msg"
	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/core/internal/protocol/prdata"
	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/core/internal/scene"
	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/core/internal/screen/view"
	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/core/internal/shape"
	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/core/internal/stage"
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

// Diffs is the operations on diff mode, and what a UI shows of its keys.
type Diffs struct {
	stage     stage.Stage
	desk      *desk.State
	comparing comparing
}

// Diffs is the operations on diff mode.
func (a *State) Diffs() Diffs {
	return Diffs{stage: a.stage(), desk: &a.desk, comparing: a.comparing()}
}

// Reload recomputes the CHANGES list for the current sides. The list
// on screen stays as it is until the result arrives; only Show marks it
// as loading.
func (d Diffs) Reload() []event.Effect { return d.comparing.diffDid(d.desk.Diff().Reload()) }

// ---- mode switch ----

// Open handles Space g h (base HEAD) and Space g p (base PR): it opens diff
// mode, HEAD <- working tree or the pull request's base <- working tree. It
// reloads the list when the left side already is base (Space g q closes the
// mode), and otherwise switches to that pair.
func (d Diffs) Open(base string) []event.Effect {
	if d.stage.Single {
		return nil
	}
	return d.comparing.diffDid(d.desk.Diff().Open(base))
}

// CycleSides is Space g x (x in CHANGES): diff mode moves on to the next pair
// of gitdiff.SideCycle. From HEAD <- working tree it looks up the branch's pull
// request first, and stays where it is when the branch has none.
func (d Diffs) CycleSides() []event.Effect {
	if d.stage.Single {
		return nil
	}
	return d.comparing.diffDid(d.desk.Diff().Cycle())
}

// Toggle opens diff mode against HEAD, or closes it.
func (d Diffs) Toggle() []event.Effect { return d.comparing.diffDid(d.desk.Diff().Toggle()) }

// Show opens the diff mode of the working tree against base (or the pull
// request pr).
func (d Diffs) Show(base string, pr *prdata.Info) []event.Effect {
	return d.comparing.diffDid(d.desk.Diff().Show(base, gitdiff.RightWork, pr))
}

// toggleSplit switches the diff view between side by side and unified.
func (d Diffs) toggleSplit() { d.comparing.diffDid(d.desk.Diff().ToggleSplit()) }

// PressHeader is a press on the header of the current diff: it switches the two
// layouts, unless the file has only one side to show.
func (d Diffs) PressHeader() {
	if !gitdiff.Single(d.desk.DiffFileOf(d.desk.Cur())) {
		d.toggleSplit()
	}
}

// focusList moves the keys to CHANGES, which opens diff mode while it is off.
func (d Diffs) focusList() []event.Effect {
	if !d.desk.Diff().On() {
		return d.Toggle()
	}
	d.stage.ToSide(regions.FocusChanges)
	return nil
}

// OpenChange opens the changed file f in the diff view, at its first change.
func (d Diffs) OpenChange(f *diff.File) []event.Effect {
	return d.comparing.diffDid(d.desk.Diff().Choose(f))
}

// keys is what the keys of diff mode are listed from. mark is the keys of the marks.
func (d Diffs) keys(mark msg.Msg) shape.DiffKeys {
	f := d.desk.DiffFileOf(d.desk.Cur())
	return shape.DiffKeys{
		Diff: d.desk.Diff(), Mark: mark, OnList: d.stage.Regions.Focus() == regions.FocusChanges,
		Layouts: f != nil && !gitdiff.Single(f), // with no diff, or one pane, there is no button to switch the layouts
	}
}

// DiffKeys is the keys of diff mode for a UI that has buttons for the rest.
func (a *State) DiffKeys() []view.Hint { return a.Diffs().keys(a.Agents().markHint()).Hints() }

func (a *State) handleChangesKey(msg keys.Key) []event.Effect {
	key := msg.String()
	if a.editKeys.InSpaceTree() {
		return a.spaceKey(key)
	}
	effs, _ := a.areaKey(regions.AreaChanges, key)
	return effs
}

// diffOperations is the operations on diff mode.
var diffOperations = operations{
	"toggle_diff_pr":    func(a *State) []event.Effect { return a.Diffs().Open(gitdiff.BasePR) },
	"toggle_diff_split": quiet(func(a *State) { a.Diffs().toggleSplit() }),
	"focus_changes":     func(a *State) []event.Effect { return a.Diffs().focusList() },
}

// ---- what follows from diff mode ----

// diffFollowup is what follows from diff mode in the files, the focus and the status line.
type diffFollowup struct {
	files  stage.Files
	stage  stage.Stage
	desk   *desk.State
	link   *agentlink.State // what hangs under the lines of a file
	status *statusline.State
}

// changed does what an outcome of diff mode asks of the editor.
func (f diffFollowup) changed(o gitdiff.Outcome) {
	switch o := o.(type) {
	case gitdiff.Opened:
		f.stage.ShowSide(true)
		f.desk.Follow()
	case gitdiff.Closed:
		if f.stage.Regions.Focus() == regions.FocusChanges {
			f.stage.Focus(regions.FocusExplorer)
		}
		f.desk.Follow()
	case gitdiff.Follow:
		f.desk.Follow()
	case gitdiff.Chosen:
		f.openChosen(o)
	case gitdiff.ToTree:
		f.stage.Focus(regions.FocusExplorer)
	case gitdiff.Leave:
		if len(f.desk.All()) > 0 {
			f.stage.Focus(regions.FocusEditor)
		} else {
			f.stage.Focus(regions.FocusExplorer)
		}
	case gitdiff.Notice:
		f.status.Say(o.Msg, o.Bad)
	case gitdiff.Read, gitdiff.ReadReview, gitdiff.FindBranchPR, gitdiff.FindPR, gitdiff.ListPRs, gitdiff.PickPR, gitdiff.Found, gitdiff.Switch, gitdiff.Checkout, gitdiff.Pull, gitdiff.Again:
		// done by pullreq.State.DiffDid
	}
}

// openChosen opens the file chosen in CHANGES, at its first change.
func (f diffFollowup) openChosen(o gitdiff.Chosen) {
	d := f.desk
	f.files.GoTo(filepath.Join(d.Top(), o.Path), func(t *desk.Tab) {
		texts := scene.NewTexts(d, f.link, f.stage.Regions.Sizes())
		d.ShowFirstChange(t, texts.Sight(t))
	})
}
