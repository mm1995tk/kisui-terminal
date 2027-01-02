package shape

import (
	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/core/internal/feature/gitdiff"
	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/core/internal/msg"
	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/core/internal/screen/view"
	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/dict"
)

// DiffKeys is what the keys usable in diff mode right now are listed from.
type DiffKeys struct {
	Diff    *gitdiff.State
	Mark    msg.Msg // the keys of the marks, while the cursor is on a line with one
	OnList  bool    // CHANGES has the keys
	Layouts bool    // the diff shown has two layouts to switch
}

// Help lists the keys, those of the marks while there are any.
func (k DiffKeys) Help() msg.Msg {
	if !k.Mark.IsZero() {
		return k.Mark
	}
	bases := k.bases()
	if k.Diff.Base() == gitdiff.BasePR {
		bases = bases.Add(msg.T(dict.Dict.DiffBarReview))
	}
	if k.OnList {
		return bases.Add(msg.T(dict.Dict.DiffBarList))
	}
	side := msg.T(dict.Dict.DiffSideEditable)
	if k.Diff.RightSide() == gitdiff.RightHead {
		side = msg.T(dict.Dict.DiffSideReadOnly)
	}
	if !k.Layouts {
		return bases.Add(side, msg.T(dict.Dict.DiffBarClick))
	}
	return bases.Add(side, msg.T(dict.Dict.DiffBarSplit), msg.T(dict.Dict.DiffBarClick))
}

// bases is the keys that work everywhere in diff mode.
func (k DiffKeys) bases() msg.Msg {
	if k.Diff.Base() == gitdiff.BasePR {
		return msg.T(dict.Dict.DiffBarPRReview)
	}
	return msg.T(dict.Dict.DiffBarPR)
}

// Hints is the keys of Help alone, those of CHANGES first while it has the keys, for a
// UI that has buttons for the rest; nothing outside diff mode.
func (k DiffKeys) Hints() []view.Hint {
	switch {
	case !k.Diff.On():
		return nil
	case !k.Mark.IsZero():
		return HintsIn(k.Mark)
	case k.OnList:
		return HintsIn(msg.T(dict.Dict.DiffBarList).Add(k.bases()))
	}
	return HintsIn(k.bases())
}
