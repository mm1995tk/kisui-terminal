package state

import (
	"strconv"
	"strings"

	"github.com/charmbracelet/x/ansi"
	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/core/internal/feature/regions"
	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/core/internal/keys"
	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/core/internal/msg"
	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/core/internal/screen/widget"
	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/dict"
)

// CmdLine is the bottom command line: whether it is open, which line it is
// ("#" go to line, "s" select) and what is typed.
type CmdLine struct {
	Open  bool
	kind  string
	input widget.InputField
}

// openCmdLine opens the line of kind (see CmdLine.open).
func (a *State) openCmdLine(kind string) []Effect {
	a.cmd.open(kind)
	return nil
}

// open opens the line of kind (its first character; the rest is typed in it).
func (cl *CmdLine) open(kind string) {
	cl.Open = true
	cl.kind = kind[:1]
	cl.input.SetValue(kind[1:])
	cl.input.CursorEnd()
	cl.input.Focus()
}

func (cl *CmdLine) close() {
	cl.Open = false
	cl.input.Blur()
}

// prefix is what the command line shows before the text: the key that
// opened it ("s"), or the name of Go to line.
func (cl *CmdLine) prefix() msg.Msg {
	if cl.kind == "#" {
		return msg.T(dict.Dict.PromptGoTo)
	}
	return msg.S(cl.kind)
}

// handleCmdlineKey handles a key of the open line, which acts on the text of t.
func (a *State) handleCmdlineKey(t *Tab, msg keys.Key) []Effect {
	switch msg.String() {
	case "esc", "ctrl+c":
		a.cmd.close()
		return nil
	case "enter":
		v := a.cmd.input.Value()
		kind := a.cmd.kind
		a.cmd.close()
		if kind == "#" {
			return a.gotoLineInput(t, v)
		}
		if kind == "s" {
			if t.IsText() {
				return a.edited(t, a.editKeys.SelectMatches(t.Buf, v))
			}
			return nil
		}
		return nil
	case "backspace":
		if a.cmd.input.Value() == "" {
			a.cmd.close()
			return nil
		}
	}
	return a.cmdlineInput(msg)
}

// cmdlineInput passes a key or a paste to the command line.
func (a *State) cmdlineInput(msg keys.Event) []Effect {
	a.cmd.input.Update(a.pasted(msg))
	return nil
}

// gotoLineInput goes to the line number typed in the line that Go to line
// opens, in t, and moves the focus to the editor (Go to line may be chosen while
// the file tree has it). Anything but a number does nothing.
func (a *State) gotoLineInput(t *Tab, v string) []Effect {
	n, err := strconv.Atoi(strings.TrimSpace(v))
	if err != nil || n < 1 || !t.IsText() {
		return nil
	}
	a.pushJumpIn(t)
	t.Buf.GotoLine(n)
	a.follow = true
	return a.SetFocus(regions.FocusEditor)
}

// Fit sizes the input of the command line, which has w cells, while it is open.
func (cl *CmdLine) Fit(w int) {
	if cl.Open {
		cl.input.SetWidth(max(1, w-3))
	}
}

// CmdlineCaretCols is how far into the command line (its prefix and the text
// before the cursor) the cursor is, in cells.
func (a *State) CmdlineCaretCols() int {
	v := []rune(a.cmd.input.Value())
	pos := Clamp(a.cmd.input.Position(), 0, len(v))
	return ansi.StringWidth(a.cmd.prefix().String()) + ansi.StringWidth(string(v[:pos]))
}
