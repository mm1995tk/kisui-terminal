package shape

import (
	"github.com/charmbracelet/x/ansi"
	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/core/internal/color/style"
	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/core/internal/feature/find"
	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/core/internal/msg"
	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/core/internal/screen/cells"
	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/core/internal/screen/textline"
	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/core/internal/screen/view"
	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/core/internal/text/buffer"
	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/dict"
)

// FindIn is what the find box is drawn from.
type FindIn struct {
	Box         *find.Box
	Text        *buffer.Buffer // the text searched
	Toggles     []ToggleKey    // the conditions
	Ends, Moves []KeyItem      // the keys that close the box, and those that go from match to match
}

// Find is the find box: what is typed, which match the text is at, and the keys.
func Find(in FindIn) view.Popup {
	moves := KeyList(in.Moves, view.FlowLine)
	for i := range moves.Items {
		moves.Items[i].Label = nil // the arrows say it
	}
	return view.Popup{
		Name: view.PopupFind, At: view.AtPlace{Place: view.PlaceHead}, Title: "", More: "",
		Fields: []view.Field{Field(in.Box.Input(), Say(findLabel()))},
		Body: []view.View{
			ReadText("", []textline.Line{textline.Plain(0, []style.Span{in.status()})}, 0, 1, 0, 1),
			Toggles(in.Toggles, false),
			KeyList(in.Ends, view.FlowLine),
			moves,
		},
		Hint: "", Keys: nil, From: NoHint, Sections: nil,
	}
}

func findLabel() msg.Msg { return msg.T(dict.Dict.FindLabel) }

// status is what the find box says about its search: "3 / 12".
func (in FindIn) status() style.Span {
	s := in.Box.Status(in.Text)
	switch {
	case s.Err != nil:
		return view.Say(cells.Visible(cells.FirstLine(s.Err.Error())), style.StyleError)
	case s.Empty:
		return view.Say("", "")
	case s.Of == 0:
		return view.Say(Say(msg.T(dict.Dict.FindNone)), style.StyleError)
	}
	return view.Say(Say(msg.T2(dict.Dict.FindCount, s.At, s.Of)), "")
}

// The least cells of the input of the find box when it is on a row of its own, and the
// cells beside it for what the box says and its keys.
const (
	findInputMin = 20
	findRoom     = 78
)

// FitFind sizes the input of the find box b, which has w cells, while it is open.
func FitFind(b *find.Box, w int) {
	if b.Open() {
		w -= ansi.StringWidth(Say(findLabel())) + 1
		b.Input().SetWidth(max(1, min(w, max(findInputMin, w-findRoom))))
	}
}

// FindCaretCols is how far into the find box b (its label, then what is typed) the
// cursor is, in cells.
func FindCaretCols(b *find.Box) int {
	return ansi.StringWidth(findLabel().String()) + b.Input().Caret()
}
