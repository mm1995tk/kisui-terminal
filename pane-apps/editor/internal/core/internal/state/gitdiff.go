package state

import (
	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/core/internal/event"
	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/core/internal/feature/gitdiff"
	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/core/internal/feature/regions"
	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/core/internal/keys"
	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/core/internal/ops/comparing"
	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/core/internal/screen/view"
)

// Diffs is the operations on diff mode.
func (a *State) Diffs() comparing.Diffs {
	return comparing.NewDiffs(a.stage(), &a.desk, a.comparing())
}

// DiffKeys is the keys of diff mode for a UI that has buttons for the rest.
func (a *State) DiffKeys() []view.Hint { return a.Diffs().Keys(a.Agents().MarkHint()).Hints() }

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
	"toggle_diff_split": quiet(func(a *State) { a.Diffs().ToggleSplit() }),
	"focus_changes":     func(a *State) []event.Effect { return a.Diffs().FocusList() },
}
