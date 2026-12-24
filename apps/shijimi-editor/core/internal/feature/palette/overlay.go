package palette

import (
	"github.com/mm1995tk/kisui-terminal/apps/shijimi-editor/core/internal/base/cells"
	"github.com/mm1995tk/kisui-terminal/apps/shijimi-editor/core/internal/base/msg"
	"github.com/mm1995tk/kisui-terminal/apps/shijimi-editor/core/internal/base/popup"
)

// MaxItems is the most rows the palette shows at once.
const MaxItems = 12

// head is the palette's heading and the mark after it: a question asks with
// ":", the rest search or pick with ">".
func (s *State) head() (title msg.Msg, prefix string) {
	switch {
	case !s.Prompt.IsZero():
		return s.Prompt, ":"
	case s.picking:
		return s.title, ">"
	}
	return msg.Msg{Key: "", Args: nil}, ">"
}

// Label is what precedes the input on the palette's first row.
func Label(title, prefix string) string {
	switch {
	case prefix == ":":
		return " " + title + ": "
	case title != "":
		return " " + title + " > "
	}
	return " > "
}

func (s *State) label() string {
	title, prefix := s.head()
	return Label(s.text(title), prefix)
}

// Overlay is the palette as a popup.Overlay: the input field and the rows in
// view (MaxItems at most, scrolled so that the selected one shows) with
// Active the selected one among them. It has no place in a pane, so it has no
// At (the TUI centres it). It changes nothing.
func (s *State) Overlay() popup.Overlay {
	title, prefix := s.head()
	field := popup.Field{
		Prefix:      prefix,
		Text:        s.Input.Value(),
		Cursor:      s.Input.Position(),
		Placeholder: s.Input.Placeholder,
	}
	var items []popup.Item
	start := 0
	if s.Sel >= MaxItems {
		start = s.Sel - MaxItems + 1
	}
	for i := start; i < len(s.items) && i < start+MaxItems; i++ {
		it := s.items[i]
		// Names of files and the like come from outside: draw their control
		// characters as text (Visible keeps one rune for one rune, so the
		// matched places stay).
		label := s.text(it.Label)
		items = append(items, popup.Item{
			Label:   msg.S(cells.Visible(label)),
			Detail:  msg.S(cells.Visible(s.text(it.Detail))),
			Matched: runeIndexes(label, it.matched),
			Kind:    msg.Msg{Key: "", Args: nil},
			Group:   false,
		})
	}
	hint := msg.Msg{Key: "", Args: nil}
	if s.Prompt.IsZero() && len(s.items) == 0 {
		hint = msg.T("palette.nomatch")
	}
	return popup.Overlay{
		Kind:   popup.OverlayPalette,
		Title:  title,
		Field:  &field,
		Pane:   "",
		At:     nil,
		Lines:  nil,
		Items:  items,
		Active: s.Sel - start,
		View:   nil,
		Hint:   hint,
	}
}

// runeIndexes turns byte offsets into s (small to large, each at the start of
// a rune) into the positions of those runes.
func runeIndexes(s string, byteOffsets []int) []int {
	var out []int
	n, j := 0, 0
	for b := range s {
		if j >= len(byteOffsets) {
			break
		}
		if b == byteOffsets[j] {
			out = append(out, n)
			j++
		}
		n++
	}
	return out
}
