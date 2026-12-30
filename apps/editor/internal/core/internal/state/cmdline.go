package state

import (
	"strconv"
	"strings"

	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/core/internal/desk"
	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/core/internal/feature/cmdline"
	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/core/internal/feature/regions"
	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/core/internal/keys"
)

// handleCmdlineKey handles a key of the open line, which acts on the text of t.
func (a *State) handleCmdlineKey(t *desk.Tab, key keys.Key) []Effect {
	entered, handled := a.cmd.Key(key.String())
	if !handled {
		a.cmd.Type(a.pasted(key))
	}
	switch entered.Kind {
	case cmdline.GoTo:
		return a.gotoLineInput(t, entered.Text)
	case cmdline.Select:
		if t.IsText() {
			return a.edited(t, a.editKeys.SelectMatches(t.Buf, entered.Text))
		}
	case cmdline.None:
		// the line is typed in, or closed
	}
	return nil
}

// gotoLineInput goes to the line number typed in the line that Go to line
// opens, in t, and moves the focus to the editor (Go to line may be chosen while
// the file tree has it). Anything but a number does nothing.
func (a *State) gotoLineInput(t *desk.Tab, v string) []Effect {
	n, err := strconv.Atoi(strings.TrimSpace(v))
	if err != nil || n < 1 || !t.IsText() {
		return nil
	}
	a.desk.MarkJump(t)
	t.Buf.GotoLine(n)
	a.desk.Follow()
	return a.SetFocus(regions.FocusEditor)
}

// CmdlineCaretCols is how far into the command line the cursor is, in cells.
func (a *State) CmdlineCaretCols() int { return a.cmd.CaretCols() }
