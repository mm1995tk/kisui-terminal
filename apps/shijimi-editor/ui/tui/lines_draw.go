package tui

import (
	"fmt"
	"strings"

	"charm.land/lipgloss/v2"
	"github.com/charmbracelet/x/ansi"

	"github.com/mm1995tk/shijimi-editor/core"
	"github.com/mm1995tk/shijimi-editor/core/cells"
	"github.com/mm1995tk/shijimi-editor/core/screen"
	"github.com/mm1995tk/shijimi-editor/ui/internal/i18n"
)

// titleCopyMin is the width the path keeps at least before the copy icon is
// dropped from a narrow pane.
const titleCopyMin = 8

// The copy icon at the start of a title row (Nerd Font): two squares, and the
// same with a check in the front one for a moment after the path is copied.
const (
	glyphTitleCopy   = "\U000F0137" // nf-md-checkbox_multiple_blank_outline
	glyphTitleCopied = "\U000F0139" // nf-md-checkbox_multiple_marked_outline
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
		return " " + glyphTitleCopied
	case icons:
		return " " + glyphTitleCopy
	case title.Copied:
		return i18n.T("title.copied")
	}
	return i18n.T("title.copy")
}

// titleCopyWidth is the width of the copy icon at the start of a title row of
// width w, or 0 when the title has none or the pane is too narrow. The width
// stays the same when the icon shows a copy, so the path does not move.
func titleCopyWidth(title *screen.Title, w int, icons bool) int {
	if titleCopyLabel(title, icons) == "" {
		return 0
	}
	bw := ansi.StringWidth(i18n.T("title.copy"))
	if icons {
		bw = ansi.StringWidth(" " + glyphTitleCopy)
	} else {
		bw = max(bw, ansi.StringWidth(i18n.T("title.copied")))
	}
	if w < bw+titleCopyMin {
		return 0
	}
	return bw
}

// copyButton is the copy icon of title, bw (from titleCopyWidth) wide, or ""
// when bw is 0.
func copyButton(title *screen.Title, bw int, icons bool) string {
	if bw == 0 {
		return ""
	}
	fg := core.CurTheme.Dim
	if title.Copied {
		fg = cAddSign
	}
	return bgfg(cTabBarBg, fg).Render(cells.Fit(titleCopyLabel(title, icons), bw))
}

// drawTitle draws title as a row of width w. current is whether the pane is
// the one with the focus.
func drawTitle(title *screen.Title, w int, current, icons bool) string {
	if title == nil {
		return stTabBar.Render(strings.Repeat(" ", w))
	}
	mark := "  "
	if title.Dirty {
		mark = " ●"
	}
	st := stTabActive
	if !current {
		st = stTabInactive // the pane without the focus
	}
	bw := titleCopyWidth(title, w, icons)
	s := copyButton(title, bw, icons) + fitStyled(st.Render(" "+cells.Visible(title.Text)+mark+" "), w-bw, stTabBar) // the path is cut first
	if n := ansi.StringWidth(s); n < w {
		s += stTabBar.Render(strings.Repeat(" ", w-n))
	}
	return s
}

// drawStatus draws s as a row of width w, with the confirmation ov (if any)
// in the place of the message.
func drawStatus(s screen.Status, ov *screen.Overlay, w int) string {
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
		label := " " + cells.Visible(tr(s.Tour)) + " "
		prefix += bgfg(cPoint, cEditorBg).Bold(true).Render(label)
		prefixW += ansi.StringWidth(label)
	}
	var leftParts []string
	if !s.Restricted.IsZero() {
		leftParts = append(leftParts, tr(s.Restricted))
	}
	if s.Branch != "" {
		leftParts = append(leftParts, "⎇ "+cells.Visible(s.Branch))
	}
	if !s.Pane.IsZero() {
		leftParts = append(leftParts, tr(s.Pane))
	}
	if s.Errors+s.Warnings > 0 {
		leftParts = append(leftParts, fmt.Sprintf("● %d  ▲ %d", s.Errors, s.Warnings))
	}
	left := " " + strings.Join(leftParts, "  ")
	right := ""
	if !s.Position.IsZero() {
		right = fmt.Sprintf("%s   %s   %s   ", tr(s.Position), tr(s.Indent), tr(s.Language))
	}
	if !s.Unsent.IsZero() {
		right = tr(s.Unsent) + right
	}
	right += s.Version + " "
	st := stStatus
	switch {
	case ov != nil && ov.Kind == screen.OverlayConfirm:
		st = stStatusError
		if len(ov.Items) > 0 {
			right = "" // the question must not be cut off
		}
		left += "   " + cells.Visible(tr(ov.Title))
	case !s.Msg.IsZero():
		if s.MsgErr {
			st = stStatusError
		}
		// a message can carry a file name or another program's text
		left += "   " + cells.Visible(tr(s.Msg))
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
		return modeStyles[core.ModeInsert]
	case screen.StyleModeSelect:
		return modeStyles[core.ModeSelect]
	}
	return modeStyles[core.ModeNormal]
}

// drawCmdline draws the ":" / "/" line of width w. input is the text field as
// the widget draws it (its scrolling and cursor), which stays until the
// widget is replaced by our own type (P4).
func drawCmdline(c screen.Cmdline, input string, w int) string {
	return stPanel.Render(tr(c.Prefix)) + fitStyled(input, w-1, stPanel)
}

// drawFind draws the find bar of width w, with the text field as the widget
// draws it (see drawCmdline).
func drawFind(c screen.Cmdline, input string, w int) string {
	label := stFindLabel.Render(tr(c.Prefix))
	hint := stFind.Render(tr(c.Hint))
	iw := findInputCells(w)
	return label + fitStyled(input, iw, stFind) + hint
}
