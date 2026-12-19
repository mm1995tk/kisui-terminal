package draw

import (
	"fmt"
	"strings"

	"charm.land/lipgloss/v2"
	"github.com/charmbracelet/x/ansi"

	"github.com/mm1995tk/shijimi-editor/core"
	"github.com/mm1995tk/shijimi-editor/core/cells"
	"github.com/mm1995tk/shijimi-editor/core/screen"
	"github.com/mm1995tk/shijimi-editor/ui/internal/i18n"
	"github.com/mm1995tk/shijimi-editor/ui/tui/internal/theme"
)

// TitleCopyMin is the width the path keeps at least before the copy icon is
// dropped from a narrow pane.
const TitleCopyMin = 8

// The copy icon at the start of a title row (Nerd Font): two squares, and the
// same with a check in the front one for a moment after the path is copied.
const (
	GlyphTitleCopy   = "\U000F0137" // nf-md-checkbox_multiple_blank_outline
	GlyphTitleCopied = "\U000F0139" // nf-md-checkbox_multiple_marked_outline
)

// titleCopyLabel is the copy icon of title: a Nerd Font glyph when icons is
// on (the file-icons setting), otherwise a word. It is "" when the title has
// no icon.
func titleCopyLabel(title *screen.Title, icons bool) string {
	if title == nil || !title.Copy {
		return ""
	}
	switch {
	case icons && title.Copied:
		return " " + GlyphTitleCopied
	case icons:
		return " " + GlyphTitleCopy
	case title.Copied:
		return i18n.T("title.copied")
	}
	return i18n.T("title.copy")
}

// TitleCopyWidth is the width of the copy icon at the start of a title row of
// width w, or 0 when the title has none or the pane is too narrow. The width
// stays the same when the icon shows a copy, so the path does not move.
func TitleCopyWidth(title *screen.Title, w int, icons bool) int {
	if titleCopyLabel(title, icons) == "" {
		return 0
	}
	bw := ansi.StringWidth(i18n.T("title.copy"))
	if icons {
		bw = ansi.StringWidth(" " + GlyphTitleCopy)
	} else {
		bw = max(bw, ansi.StringWidth(i18n.T("title.copied")))
	}
	if w < bw+TitleCopyMin {
		return 0
	}
	return bw
}

// copyButton is the copy icon of title, bw (from TitleCopyWidth) wide, or ""
// when bw is 0.
func copyButton(title *screen.Title, bw int, icons bool) string {
	if bw == 0 {
		return ""
	}
	fg := core.CurTheme.Dim
	if title.Copied {
		fg = theme.CAddSign
	}
	return theme.BgFg(theme.CTabBarBg, fg).Render(cells.Fit(titleCopyLabel(title, icons), bw))
}

// Title draws title as a row of width w. current is whether the pane is
// the one with the focus.
func Title(title *screen.Title, w int, current, icons bool) string {
	if title == nil {
		return theme.StTabBar.Render(strings.Repeat(" ", w))
	}
	mark := "  "
	if title.Dirty {
		mark = " ●"
	}
	st := theme.StTabActive
	if !current {
		st = theme.StTabInactive // the pane without the focus
	}
	bw := TitleCopyWidth(title, w, icons)
	s := copyButton(title, bw, icons) + theme.FitStyled(st.Render(" "+cells.Visible(title.Text)+mark+" "), w-bw, theme.StTabBar) // the path is cut first
	if n := ansi.StringWidth(s); n < w {
		s += theme.StTabBar.Render(strings.Repeat(" ", w-n))
	}
	return s
}

// Status draws s as a row of width w, with the confirmation ov (if any)
// in the place of the message.
func Status(s screen.Status, ov *screen.Overlay, w int) string {
	var prefix string
	prefixW := 0
	if s.Mode != "" {
		label := " " + s.Mode + " "
		if s.Pending != "" {
			label = " " + s.Mode + " " + s.Pending + " "
		}
		prefix = modeStyleOf(s.Style).Render(label)
		prefixW = ansi.StringWidth(label)
	}
	if !s.Tour.IsZero() {
		// the tour and its stop, also when the bubble is closed (#698)
		label := " " + cells.Visible(i18n.Text(s.Tour)) + " "
		prefix += theme.BgFg(theme.CPoint, theme.CEditorBg).Bold(true).Render(label)
		prefixW += ansi.StringWidth(label)
	}
	var leftParts []string
	if !s.Restricted.IsZero() {
		leftParts = append(leftParts, i18n.Text(s.Restricted))
	}
	if s.Branch != "" {
		leftParts = append(leftParts, "⎇ "+cells.Visible(s.Branch))
	}
	if !s.Pane.IsZero() {
		leftParts = append(leftParts, i18n.Text(s.Pane))
	}
	if s.Errors+s.Warnings > 0 {
		leftParts = append(leftParts, fmt.Sprintf("● %d  ▲ %d", s.Errors, s.Warnings))
	}
	left := " " + strings.Join(leftParts, "  ")
	right := ""
	if !s.Position.IsZero() {
		right = fmt.Sprintf("%s   %s   %s   ", i18n.Text(s.Position), i18n.Text(s.Indent), i18n.Text(s.Language))
	}
	if !s.Unsent.IsZero() {
		right = i18n.Text(s.Unsent) + right
	}
	right += s.Version + " "
	st := theme.StStatus
	switch {
	case ov != nil && ov.Kind == screen.OverlayConfirm:
		st = theme.StStatusError
		if len(ov.Items) > 0 {
			right = "" // the question must not be cut off
		}
		left += "   " + cells.Visible(i18n.Text(ov.Title))
	case !s.Msg.IsZero():
		if s.MsgErr {
			st = theme.StStatusError
		}
		// a message can carry a file name or another program's text
		left += "   " + cells.Visible(i18n.Text(s.Msg))
	}
	lw := w - prefixW - ansi.StringWidth(right)
	return prefix + st.Render(cells.Fit(left, lw)+right)
}

// modeStyleOf is the lipgloss style of the mode color st.
func modeStyleOf(st screen.Style) lipgloss.Style {
	// screen.Style lists every color of the screen; only the mode colors come here.
	//exhaustive:ignore
	switch st {
	case screen.StyleModeInsert:
		return theme.ModeStyles[core.ModeInsert]
	case screen.StyleModeSelect:
		return theme.ModeStyles[core.ModeSelect]
	}
	return theme.ModeStyles[core.ModeNormal]
}

// Cmdline draws the ":" / "/" line of width w. input is the text field as
// the widget draws it (its scrolling and cursor), which stays until the
// widget is replaced by our own type (P4).
func Cmdline(c screen.Cmdline, input string, w int) string {
	return theme.StPanel.Render(i18n.Text(c.Prefix)) + theme.FitStyled(input, w-1, theme.StPanel)
}

// Find draws the find bar of width w, with the text field as the widget
// draws it (see Cmdline).
func Find(c screen.Cmdline, input string, w int) string {
	label := theme.StFindLabel.Render(i18n.Text(c.Prefix))
	hint := theme.StFind.Render(i18n.Text(c.Hint))
	iw := FindInputCells(w)
	return label + theme.FitStyled(input, iw, theme.StFind) + hint
}

// FindInputCells is the width of the find bar between its label and hint.
func FindInputCells(w int) int {
	return w - lipgloss.Width(theme.StFindLabel.Render(i18n.Text(core.FindLabel()))) - lipgloss.Width(theme.StFind.Render(i18n.T("app.findhint")))
}
