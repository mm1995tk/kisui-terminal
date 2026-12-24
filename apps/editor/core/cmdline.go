package core

import (
	"strconv"
	"strings"

	"github.com/charmbracelet/x/ansi"

	"github.com/mm1995tk/kisui-terminal/apps/shijimi-editor/core/internal/base/buffer"
	"github.com/mm1995tk/kisui-terminal/apps/shijimi-editor/core/internal/base/keys"
	"github.com/mm1995tk/kisui-terminal/apps/shijimi-editor/core/internal/base/msg"
	"github.com/mm1995tk/kisui-terminal/apps/shijimi-editor/core/internal/base/widget"
)

// CmdLine is the bottom command line: whether it is open, which line it is
// ("/" or "?" search, "#" go to line, "s" select), what is typed, and where the
// cursor was when it opened.
type CmdLine struct {
	Open  bool
	kind  string
	input widget.InputField
	from  buffer.Pos
}

// openCmdLine opens the line of kind (see CmdLine.open) for the text the cursor
// is in: in a diff, that of the side it is on.
func (a *Core) openCmdLine(kind string) []Effect {
	t := a.sideTab()
	if t != nil && t.Kind() != TabText {
		t = nil
	}
	return a.Cmd.open(kind, t)
}

// open opens the line of kind (its first character; the rest is typed in
// it). t is the file the cursor is in, nil when none.
func (cl *CmdLine) open(kind string, t *Tab) []Effect {
	cl.Open = true
	cl.kind = kind[:1]
	cl.input.SetValue(kind[1:])
	cl.input.CursorEnd()
	if t != nil {
		cl.from = t.Buf.Cur
	}
	cl.input.Focus()
	return nil
}

func (cl *CmdLine) close() {
	cl.Open = false
	cl.input.Blur()
}

// prefix is what the command line shows before the text: the key that
// opened it ("/", "?", "s"), or the name of Go to line.
func (cl *CmdLine) prefix() msg.Msg {
	if cl.kind == "#" {
		return msg.T("cmdline.goto")
	}
	return msg.S(cl.kind)
}

// handleCmdlineKey handles a key of the open line, which acts on the text of t.
func (a *Core) handleCmdlineKey(t *Tab, msg keys.Key) []Effect {
	switch msg.String() {
	case "esc", "ctrl+c":
		a.Cmd.close()
		return nil
	case "enter":
		v := a.Cmd.input.Value()
		kind := a.Cmd.kind
		a.Cmd.close()
		if kind == "#" {
			return a.gotoLineInput(t, v)
		}
		if kind == "s" {
			if t.IsText() {
				return a.edited(t, a.Helix.SelectMatches(t.Buf, v))
			}
			return nil
		}
		if v != "" {
			a.Helix.SearchFor(v, kind == "?")
			if t.IsText() {
				t.Buf.Cur = t.Buf.ClampPos(a.Cmd.from) // the text may have changed since the line opened
				t.Buf.Anchor = nil
				a.pushJumpIn(t)
				return a.edited(t, a.Helix.Next(t.Buf, false))
			}
		}
		return nil
	case "backspace":
		if a.Cmd.input.Value() == "" {
			a.Cmd.close()
			return nil
		}
	}
	return a.cmdlineInput(msg)
}

// cmdlineInput passes a key or a paste to the command line.
func (a *Core) cmdlineInput(msg keys.Event) []Effect {
	a.Cmd.input.Update(a.pasted(msg))
	return nil
}

// gotoLineInput goes to the line number typed in the line that Go to line
// opens, in t, and moves the focus to the editor (Go to line may be chosen while
// the file tree has it). Anything but a number does nothing.
func (a *Core) gotoLineInput(t *Tab, v string) []Effect {
	n, err := strconv.Atoi(strings.TrimSpace(v))
	if err != nil || n < 1 || !t.IsText() {
		return nil
	}
	a.pushJumpIn(t)
	t.Buf.GotoLine(n)
	a.Follow = true
	return a.SetFocus(FocusEditor)
}

// InputLine は ":" と "/" の入力行。検索バー（Ctrl+F）も同じ形で、ラベルと案内が付く。
type InputLine struct {
	Prefix msg.Msg // ":" か "/" か "?"（検索バーはラベル）
	Text   string
	Cursor int     // rune の位置
	Hint   msg.Msg // 検索バーの右の案内
}

// State is the line of a find ("/", "?"), a select ("s") or Go to
// line when it is open.
func (cl *CmdLine) State() *InputLine {
	if !cl.Open {
		return nil
	}
	cmdline := InputLine{
		Prefix: cl.prefix(),
		Text:   cl.input.Value(),
		Cursor: cl.input.Position(),
		Hint:   msg.Msg{Key: "", Args: nil},
	}
	return &cmdline
}

// Fit sizes the input of the command line, which has w cells, while it is open.
func (cl *CmdLine) Fit(w int) {
	if cl.Open {
		cl.input.SetWidth(max(1, w-3))
	}
}

// Field is the input of the command line.
func (cl *CmdLine) Field() *widget.InputField { return &cl.input }

// CmdlineCaretCols is how far into the command line (its prefix and the text
// before the cursor) the cursor is, in cells.
func (a *Core) CmdlineCaretCols() int {
	v := []rune(a.Cmd.input.Value())
	pos := Clamp(a.Cmd.input.Position(), 0, len(v))
	return ansi.StringWidth(a.text(a.Cmd.prefix())) + ansi.StringWidth(string(v[:pos]))
}
