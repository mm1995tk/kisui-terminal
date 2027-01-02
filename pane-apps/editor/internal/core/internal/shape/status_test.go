package shape_test

import (
	"testing"

	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/core/internal/color/style"
	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/core/internal/feature/ask"
	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/core/internal/msg"
	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/core/internal/shape"
	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/core/internal/text/buffer"
)

// status is a status line that says m.
func status(m string, bad bool) shape.Status {
	return shape.Status{
		Mode: "NOR", Pending: "", Style: style.StyleModeNormal, Tour: msg.S(""), Pane: msg.S(""), Restricted: msg.S(""), Branch: "main",
		Errors: 0, Warnings: 0, Msg: msg.S(m), MsgErr: bad, Keys: false, Cursor: buffer.Pos{Row: 0, Col: 0},
		Position: msg.S("1:1"), Indent: msg.S("Tab"), Language: msg.S("Go"), Unsent: msg.S(""), Version: "1",
	}
}

// A question takes the place of the message, and what is at the right end, which would
// cut it off.
func TestStatusBarAsks(t *testing.T) {
	q := ask.Question[int]{Prompt: msg.S("Discard?"), Yes: msg.S("Discard"), No: msg.S("Keep"), OnYes: 0, OnNo: 0, Discards: true}
	for _, c := range []struct {
		name        string
		s           shape.Status
		q           *ask.Question[int]
		said, right string
		bg          style.Style
	}{
		{name: "a message", s: status("saved", false), q: nil, said: " ⎇ main   saved", right: "1:1   Tab   Go   1 ", bg: style.StyleAccent},
		{name: "an error", s: status("no", true), q: nil, said: " ⎇ main   no", right: "1:1   Tab   Go   1 ", bg: style.StyleStatusErrBg},
		{name: "a question", s: status("saved", false), q: &q, said: " ⎇ main   Discard? (y/n)", right: "", bg: style.StyleStatusErrBg},
	} {
		bar := shape.StatusBar(c.s, c.q)
		if said, right := spansText(bar.Left[1:]), spansText(bar.Right); said != c.said || right != c.right || bar.Bg != c.bg {
			t.Errorf("%s: %q, at the right %q, on %s", c.name, said, right, bar.Bg)
		}
	}
}
