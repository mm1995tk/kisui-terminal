package draw

import (
	"strings"

	"charm.land/lipgloss/v2"
	"github.com/charmbracelet/x/ansi"

	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/core"
	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/tui/internal/theme"
)

// InputStyle is how an input is drawn: the text and the caret cell, and the hint
// of an empty one with the caret on its first character. It is built from the
// current theme each time an input is drawn, so a theme change needs no restyling.
type InputStyle struct {
	Text, Cursor, Placeholder, First lipgloss.Style
}

// InputStyleOn is the style of an input drawn on background bg.
func InputStyleOn(bg string) InputStyle {
	// The caret cell is reversed, so the cursor colour as the foreground
	// ends up as the cell background.
	cursor := lipgloss.NewStyle().Foreground(lipgloss.Color(core.CurTheme().Cursor)).Reverse(true)
	return InputStyle{
		Text:        theme.BgFg(bg, theme.CEditorFg),
		Cursor:      cursor,
		Placeholder: theme.BgFg(bg, core.CurTheme().Dim),
		First:       cursor,
	}
}

// fieldRows draws f as its rows, each as wide as the input and a cell more, for the
// caret at the end. The caret is shown only while f has the keys.
func fieldRows(f core.Field, st InputStyle) []string {
	text := []rune(f.Text)
	out := make([]string, f.Rows)
	caretRow := -1
	for i, s := range f.Shown {
		if f.Rows == 1 || f.Cursor >= s.Start && f.Cursor <= s.End { // the end of a full row is the start of the next one
			caretRow = i
		}
	}
	for i := range out {
		switch {
		case i == 0 && len(text) == 0 && f.Placeholder != "":
			hint := f.Placeholder
			if f.Cols > 0 {
				hint = ansi.Truncate(hint, f.Cols+1, "")
			}
			out[i] = fieldRow([]rune(hint), 0, f, st.Placeholder, st.First)
		case i < len(f.Shown):
			caret := -1
			if i == caretRow {
				caret = max(0, f.Cursor-f.Shown[i].Start)
			}
			out[i] = fieldRow(text[f.Shown[i].Start:f.Shown[i].End], caret, f, st.Text, st.Cursor)
		default:
			out[i] = fieldRow(nil, -1, f, st.Text, st.Cursor)
		}
	}
	return out
}

// fieldRow draws rs, a row of f, with the caret on its character caret, after its
// end, or nowhere (-1).
func fieldRow(rs []rune, caret int, f core.Field, text, cursor lipgloss.Style) string {
	text, cursor = text.Inline(true), cursor.Inline(true)
	if !f.Focused {
		cursor = text
	}
	s := text.Render(string(rs))
	switch {
	case caret >= len(rs):
		s += cursor.Render(" ")
	case caret >= 0:
		s = text.Render(string(rs[:caret])) + cursor.Render(string(rs[caret])) + text.Render(string(rs[caret+1:]))
	}
	return s + text.Render(strings.Repeat(" ", max(0, f.Cols+1-ansi.StringWidth(s))))
}
