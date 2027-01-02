package draw_test

import (
	"strings"
	"testing"

	"charm.land/lipgloss/v2"
	"github.com/charmbracelet/x/ansi"

	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/core"
	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/tui/internal/draw"
	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/tui/internal/theme"
)

// inputField is an input of one row with text, all of it in view, and the caret at
// its end.
func inputField(label, text, placeholder string) core.Field {
	n := len([]rune(text))
	return core.Field{
		Label: label, Text: text, Cursor: n, Placeholder: placeholder, Focused: true, Rows: 1, Cols: 0, Shown: []core.Cols{{Start: 0, End: n}},
	}
}

// commandLine draws f as the command line, w cells wide.
func commandLine(f core.Field, w int) string {
	p := popupOf(core.PopupCmdline, "", "")
	p.Fields = []core.Field{f}
	return draw.InputRow(p, w)
}

// composer draws f as the input of the comment editor, without its borders.
func composer(f core.Field) []string {
	p := popupOf(core.PopupComposer, "", "")
	p.Fields = []core.Field{f}
	rows := draw.Popup(p, room)[1 : 1+f.Rows]
	for i, r := range rows {
		rows[i] = ansi.Cut(r, 2, ansi.StringWidth(r)-2)
	}
	return rows
}

// The caret cell is reversed, so the cursor colour must be the foreground of
// the cursor style for it to show up as the cell background.
func TestInputCursorVisible(t *testing.T) {
	want := lipgloss.NewStyle().Foreground(lipgloss.Color(core.CurTheme().Cursor)).Reverse(true).Render(" ")
	f := inputField("", "", "")
	if row := commandLine(f, 10); !strings.Contains(row, want) {
		t.Fatalf("cursor cell should be %q, got %q", want, row)
	}
	f.Focused = false
	if row := commandLine(f, 10); strings.Contains(row, want) {
		t.Fatalf("an input without the keys shows a cursor: %q", row)
	}
}

// Only what is in view is drawn, in the width of the input and a cell for the caret.
func TestFieldRows(t *testing.T) {
	f := inputField("s", "あいうえおx", "")
	f.Cols, f.Shown = 5, []core.Cols{{Start: 4, End: 6}}
	if got := ansi.Strip(commandLine(f, 7)); got != "sおx   " {
		t.Errorf("one row = %q", got)
	}
	f = inputField("", "abcd\nx", "")
	f.Rows, f.Cols, f.Cursor = 4, 4, 4 // after "abcd", which fills its row
	f.Shown = []core.Cols{{Start: 0, End: 4}, {Start: 4, End: 4}, {Start: 5, End: 6}}
	caret := draw.InputStyleOn(theme.CPaletteBg).Cursor.Inline(true).Render(" ")
	rows := composer(f)
	if ansi.Strip(rows[0]) != "abcd" || strings.Contains(rows[0], caret) || !strings.Contains(rows[1], caret) || ansi.Strip(rows[2]) != "x   " || ansi.Strip(rows[3]) != "    " {
		t.Errorf("four rows = %q", rows)
	}
}

func TestFieldPlaceholder(t *testing.T) {
	row := commandLine(inputField("", "", "何か"), 4)
	if ansi.Strip(row) != "何か" || !strings.Contains(row, draw.InputStyleOn(theme.CEditorBg).First.Inline(true).Render("何")) {
		t.Errorf("the caret is not on the first character: %q", row)
	}
}
