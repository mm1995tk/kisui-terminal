package draw

import (
	"strings"
	"testing"

	"charm.land/lipgloss/v2"
	"github.com/charmbracelet/x/ansi"

	"github.com/mm1995tk/kisui-terminal/apps/editor/internal/core"
	"github.com/mm1995tk/kisui-terminal/apps/editor/ui/tui/internal/theme"
)

// inputField is an input of one row with text, all of it in view, and the caret at
// its end.
func inputField(label, text, placeholder string) core.Field {
	n := len([]rune(text))
	return core.Field{
		Label: label, Text: text, Cursor: n, Placeholder: placeholder, Focused: true, Rows: 1, Cols: 0, Shown: []core.Cols{{Start: 0, End: n}},
	}
}

// The caret cell is reversed, so the cursor colour must be the foreground of
// the cursor style for it to show up as the cell background.
func TestInputCursorVisible(t *testing.T) {
	want := lipgloss.NewStyle().Foreground(lipgloss.Color(core.CurTheme().Cursor)).Reverse(true).Render(" ")
	f := inputField("", "", "")
	if row := fieldRows(f, InputStyleOn(theme.CPaletteBg))[0]; !strings.Contains(row, want) {
		t.Fatalf("cursor cell should be %q, got %q", want, row)
	}
	f.Focused = false
	if row := fieldRows(f, InputStyleOn(theme.CPaletteBg))[0]; strings.Contains(row, want) {
		t.Fatalf("an input without the keys shows a cursor: %q", row)
	}
}

// Only what is in view is drawn, in the width of the input and a cell for the caret.
func TestFieldRows(t *testing.T) {
	f := inputField("", "あいうえおx", "")
	f.Cols, f.Shown = 5, []core.Cols{{Start: 4, End: 6}}
	if got := ansi.Strip(fieldRows(f, InputStyleOn(theme.CPaletteBg))[0]); got != "おx   " {
		t.Errorf("one row = %q", got)
	}
	f = inputField("", "abcd\nx", "")
	f.Rows, f.Cols, f.Cursor = 4, 4, 4 // after "abcd", which fills its row
	f.Shown = []core.Cols{{Start: 0, End: 4}, {Start: 4, End: 4}, {Start: 5, End: 6}}
	st := InputStyleOn(theme.CPaletteBg)
	caret := st.Cursor.Inline(true).Render(" ")
	rows := fieldRows(f, st)
	if len(rows) != 4 || ansi.Strip(rows[0]) != "abcd " || strings.Contains(rows[0], caret) || !strings.Contains(rows[1], caret) || ansi.Strip(rows[2]) != "x    " {
		t.Errorf("four rows = %q", rows)
	}
}

func TestFieldPlaceholder(t *testing.T) {
	f := inputField("", "", "何か")
	st := InputStyleOn(theme.CPaletteBg)
	row := fieldRows(f, st)[0]
	if ansi.Strip(row) != "何か" || !strings.Contains(row, st.First.Inline(true).Render("何")) {
		t.Errorf("the caret is not on the first character: %q", row)
	}
}
