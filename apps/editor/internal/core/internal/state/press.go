package state

import (
	"strconv"
	"strings"

	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/core/internal/shape"
)

// Press does the operation action of a button (view.Button).
func (a *State) Press(action string) []Effect {
	switch action {
	case shape.PressCopyPath:
		return a.CurPath().CopyRel()
	case shape.PressCopyOther:
		a.TwoPanes().FocusOther()
		return a.CurPath().CopyRel()
	case shape.PressSplit:
		a.Diffs().toggleSplit()
		return nil
	}
	if s, ok := strings.CutPrefix(action, shape.PressHoverSection); ok {
		if i, err := strconv.Atoi(s); err == nil {
			a.lang.Popups().Hover().FocusSection(i)
		}
	}
	if s, ok := strings.CutPrefix(action, shape.PressHoverCopy); ok {
		if i, err := strconv.Atoi(s); err == nil {
			return a.copyHoverSection(i)
		}
	}
	return nil
}
